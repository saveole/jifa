package parser

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"gc-analyzer/internal/model"
)

// G1Parser parses G1 GC unified logging format (JDK 17+)
type G1Parser struct {
	state       *ParserState
	lineNumber  int
	regionSize  int64 // G1 region size in KB
}

// NewG1Parser creates a new G1 GC parser
func NewG1Parser(fileID primitive.ObjectID) *G1Parser {
	return &G1Parser{
		state:      NewParserState(fileID),
		lineNumber: 0,
		regionSize: 2048, // Default 2MB regions
	}
}

// ParseResult contains the result of parsing
type ParseResult struct {
	Events         []*model.GCEvent
	Errors         []*ParseError
	RegionSize     int64
	CompletedCount int
}

// ParseStream parses GC log from a reader in streaming mode
// callback is called for each completed event
func (p *G1Parser) ParseStream(reader io.Reader, callback func(*model.GCEvent)) error {
	scanner := bufio.NewScanner(reader)
	// Increase buffer size for long lines
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024) // Max 1MB per line

	for scanner.Scan() {
		p.lineNumber++
		line := scanner.Text()

		events := p.ParseLine(line)
		for _, event := range events {
			if callback != nil {
				callback(event)
			}
		}
	}

	// Flush any remaining pending events
	p.FlushPendingEvents()

	return scanner.Err()
}

// ParseAll parses all GC log content and returns the result
func (p *G1Parser) ParseAll(reader io.Reader) (*ParseResult, error) {
	result := &ParseResult{
		Events: make([]*model.GCEvent, 0),
		Errors: make([]*ParseError, 0),
	}

	err := p.ParseStream(reader, func(event *model.GCEvent) {
		result.Events = append(result.Events, event)
	})

	result.Errors = p.state.GetErrors()
	result.CompletedCount = len(result.Events)
	result.RegionSize = p.regionSize

	return result, err
}

// ParseLine parses a single line and returns any completed events
func (p *G1Parser) ParseLine(line string) []*model.GCEvent {
	logLine, err := p.parseLogLine(line)
	if err != nil {
		p.state.AddError(&ParseError{
			LineNumber:  p.lineNumber,
			Line:        line,
			Message:     err.Error(),
			Recoverable: true,
		})
		return nil
	}

	if logLine == nil || !logLine.IsGCEvent() {
		return nil
	}

	return p.processLogLine(logLine)
}

// parseLogLine parses a raw log line into a LogLine struct
func (p *G1Parser) parseLogLine(line string) (*LogLine, error) {
	if strings.TrimSpace(line) == "" {
		return nil, nil
	}

	logLine := &LogLine{
		RawLine:    line,
		LineNumber: p.lineNumber,
		GCID:       -1,
	}

	// Extract decorations in brackets
	leftBracket := strings.Index(line, "[")
	for leftBracket != -1 {
		rightBracket := strings.Index(line[leftBracket+1:], "]")
		if rightBracket == -1 {
			break
		}
		rightBracket += leftBracket + 1

		decoration := strings.TrimSpace(line[leftBracket+1 : rightBracket])
		p.parseDecoration(logLine, decoration)

		leftBracket = strings.Index(line[rightBracket+1:], "[")
		if leftBracket != -1 {
			leftBracket += rightBracket + 1
		}
	}

	// Find the end of decorations (last ])
	lastRightBracket := strings.LastIndex(line, "]")
	if lastRightBracket == -1 {
		return nil, fmt.Errorf("invalid log line format: no closing bracket")
	}

	// Extract detail after decorations
	detail := strings.TrimSpace(line[lastRightBracket+1:])

	// Parse GC ID if present
	if strings.HasPrefix(detail, "GC(") {
		rightParen := strings.Index(detail, ")")
		if rightParen != -1 {
			gcidStr := detail[3:rightParen]
			gcid, err := strconv.Atoi(gcidStr)
			if err != nil {
				return nil, fmt.Errorf("invalid GC ID: %s", gcidStr)
			}
			logLine.GCID = gcid
			detail = strings.TrimSpace(detail[rightParen+1:])
		}
	}

	logLine.Detail = detail
	logLine.LineType = IdentifyLineType(logLine.Tags, detail)

	return logLine, nil
}

// parseDecoration parses a single decoration from the log line
func (p *G1Parser) parseDecoration(logLine *LogLine, decoration string) {
	// Check for timestamp (ISO format)
	if isDatestamp(decoration) {
		logLine.Timestamp = decoration
		return
	}

	// Check for uptime (e.g., "0.040s", "10.234s")
	if strings.HasSuffix(decoration, "s") {
		if uptime, err := parseUptime(decoration); err == nil {
			logLine.Uptime = uptime
			return
		}
	}

	// Check for log level
	if isLogLevel(decoration) {
		logLine.LogLevel = decoration
		return
	}

	// Check for tags (contains "gc")
	if strings.Contains(decoration, "gc") {
		logLine.Tags = strings.Split(decoration, ",")
		return
	}
}

// processLogLine processes a parsed log line and updates parser state
func (p *G1Parser) processLogLine(logLine *LogLine) []*model.GCEvent {
	switch logLine.LineType {
	case LineTypeGCStart:
		return p.handleGCStart(logLine)
	case LineTypeGCEnd:
		return p.handleGCEnd(logLine)
	case LineTypeHeap:
		p.handleHeap(logLine)
	case LineTypeMetaspace:
		p.handleMetaspace(logLine)
	case LineTypeCPU:
		p.handleCPU(logLine)
	case LineTypePhases:
		p.handlePhases(logLine)
	case LineTypeMarking:
		p.handleMarking(logLine)
	case LineTypeInit:
		p.handleInit(logLine)
	}

	return nil
}

// handleGCStart handles [gc,start] lines
func (p *G1Parser) handleGCStart(logLine *LogLine) []*model.GCEvent {
	event := p.state.StartEvent(logLine.GCID, logLine.Uptime)
	if event == nil {
		return nil
	}

	// Parse event type and cause from detail
	// Format: "Pause Young (Normal) (G1 Evacuation Pause)"
	// Format: "Pause Young (Concurrent Start) (Metadata GC Threshold)"
	// Format: "Pause Remark"
	// Format: "Pause Cleanup"
	// Format: "Pause Full (System.gc())"
	p.parseEventTypeAndCause(event, logLine.Detail)

	return nil
}

// handleGCEnd handles [gc] end lines with duration
func (p *G1Parser) handleGCEnd(logLine *LogLine) []*model.GCEvent {
	event := p.state.GetCurrentEvent(logLine.GCID)
	if event == nil {
		// May be a concurrent cycle end or incomplete log
		event = p.state.StartEvent(logLine.GCID, logLine.Uptime)
		if event == nil {
			return nil
		}
		p.parseEventTypeAndCause(event, logLine.Detail)
	}

	// Parse duration and memory summary from end line
	// Format: "Pause Young (Normal) (G1 Evacuation Pause) 147M->11M(2868M) 19.138ms"
	// Format: "Pause Remark 18M->18M(80M) 2.552ms"
	// Format: "Concurrent Mark Cycle 48.441ms"
	p.parseEndLine(event, logLine.Detail)

	// Complete the event
	completed := p.state.CompleteEvent(logLine.GCID)
	if completed != nil {
		completed.RawLine = logLine.RawLine
		return []*model.GCEvent{completed}
	}

	return nil
}

// parseEventTypeAndCause parses the event type and cause from detail
func (p *G1Parser) parseEventTypeAndCause(event *model.GCEvent, detail string) {
	// Parse content in parentheses
	parts := splitByParentheses(detail)

	// Determine event type
	if strings.Contains(detail, "Pause Young") {
		event.EventType = model.EventTypeG1YoungGC

		// Check for special young GC types
		for _, part := range parts {
			switch strings.TrimSpace(part) {
			case "Concurrent Start":
				event.Flags.InitialMark = true
			case "Prepare Mixed":
				event.Flags.PrepareMixed = true
			case "Mixed":
				event.EventType = model.EventTypeG1MixedGC
			}
		}

		// Parse cause (last parenthesized content)
		if len(parts) > 0 {
			cause := strings.TrimSpace(parts[len(parts)-1])
			event.Cause = p.parseCause(cause)
		}
	} else if strings.Contains(detail, "Pause Full") {
		event.EventType = model.EventTypeG1FullGC
		if len(parts) > 0 {
			cause := strings.TrimSpace(parts[len(parts)-1])
			event.Cause = p.parseCause(cause)
		}
	} else if strings.Contains(detail, "Pause Remark") {
		event.EventType = model.EventTypeG1Remark
		event.Cause = model.CauseG1EvacuationPause
	} else if strings.Contains(detail, "Pause Cleanup") {
		event.EventType = model.EventTypeG1Cleanup
		event.Cause = model.CauseG1EvacuationPause
	} else if strings.Contains(detail, "Concurrent Mark Cycle") {
		event.EventType = model.EventTypeG1ConcurrentCycle
		event.Cause = model.CauseG1EvacuationPause
	} else if strings.Contains(detail, "Concurrent Undo Cycle") {
		event.EventType = model.EventTypeG1ConcurrentCycle
		event.Cause = model.CauseG1EvacuationPause
	}
}

// parseCause converts a cause string to GCCause
func (p *G1Parser) parseCause(cause string) model.GCCause {
	switch cause {
	case "G1 Evacuation Pause":
		return model.CauseG1EvacuationPause
	case "Metadata GC Threshold":
		return model.CauseMetadataGCThreshold
	case "GCLocker Initiated GC":
		return model.CauseAllocationFailure
	case "System.gc()":
		return model.CauseSystemGC
	case "Heap Dump Initiated GC":
		return model.CauseHeapDump
	case "Allocation Failure":
		return model.CauseAllocationFailure
	case "G1 Preventive Cleanup":
		return model.CauseG1PreventiveCleanup
	default:
		return model.CauseUnknown
	}
}

// parseEndLine parses the end line with duration and memory
func (p *G1Parser) parseEndLine(event *model.GCEvent, detail string) {
	// Extract duration (ends with "ms")
	if idx := strings.LastIndex(detail, " "); idx != -1 {
		durationStr := detail[idx+1:]
		if strings.HasSuffix(durationStr, "ms") {
			if duration, err := parseMillis(durationStr); err == nil {
				event.Duration = duration
				event.Pause = duration
			}
		}
	}

	// Extract memory summary (format: "147M->11M(2868M)")
	re := regexp.MustCompile(`(\d+(?:\.\d+)?)([KMG]?)->(\d+(?:\.\d+)?)([KMG]?)\((\d+(?:\.\d+)?)([KMG]?)\)`)
	if matches := re.FindStringSubmatch(detail); matches != nil {
		preUsed := parseMemorySize(matches[1], matches[2])
		postUsed := parseMemorySize(matches[3], matches[4])
		capacity := parseMemorySize(matches[5], matches[6])

		heapItem := &model.GCMemoryItem{
			Area:         model.MemoryAreaHeap,
			PreUsed:      preUsed,
			PostUsed:     postUsed,
			PostCapacity: capacity,
		}
		event.Memory[string(model.MemoryAreaHeap)] = heapItem

		// Calculate reclamation
		if preUsed > postUsed {
			event.Reclamation = preUsed - postUsed
		}
	}
}

// handleHeap handles [gc,heap] lines
func (p *G1Parser) handleHeap(logLine *LogLine) {
	event := p.state.GetCurrentEvent(logLine.GCID)
	if event == nil {
		return
	}

	// Format: "Eden regions: 71->0(66)"
	// Format: "Survivor regions: 0->5(9)"
	// Format: "Old regions: 0->0"
	// Format: "Humongous regions: 2->0"
	// Format: "Archive regions: 2->2"
	detail := logLine.Detail

	var area model.MemoryArea
	if strings.HasPrefix(detail, "Eden") {
		area = model.MemoryAreaEden
	} else if strings.HasPrefix(detail, "Survivor") {
		area = model.MemoryAreaSurvivor
	} else if strings.HasPrefix(detail, "Old") {
		area = model.MemoryAreaOld
	} else if strings.HasPrefix(detail, "Humongous") {
		area = model.MemoryAreaHumongous
	} else if strings.HasPrefix(detail, "Archive") {
		area = model.MemoryAreaArchive
	} else {
		return
	}

	// Parse region counts
	re := regexp.MustCompile(`(\d+)->(\d+)(?:\((\d+)\))?`)
	if matches := re.FindStringSubmatch(detail); matches != nil {
		preRegions, _ := strconv.ParseInt(matches[1], 10, 64)
		postRegions, _ := strconv.ParseInt(matches[2], 10, 64)

		// Convert regions to KB (using region size)
		preUsed := preRegions * p.regionSize
		postUsed := postRegions * p.regionSize

		item := &model.GCMemoryItem{
			Area:     area,
			PreUsed:  preUsed,
			PostUsed: postUsed,
		}

		if matches[3] != "" {
			capacity, _ := strconv.ParseInt(matches[3], 10, 64)
			item.PostCapacity = capacity * p.regionSize
		}

		event.Memory[string(area)] = item

		// Calculate promotion (Eden + Survivor -> Old)
		if area == model.MemoryAreaOld && event.EventType == model.EventTypeG1YoungGC {
			// Promotion is the increase in old gen
			if postRegions > preRegions {
				event.Promotion = (postRegions - preRegions) * p.regionSize
			}
		}
	}
}

// handleMetaspace handles [gc,metaspace] lines
func (p *G1Parser) handleMetaspace(logLine *LogLine) {
	event := p.state.GetCurrentEvent(logLine.GCID)
	if event == nil {
		return
	}

	// Format: "Metaspace: 7464K(7680K)->7464K(7680K)"
	// Format: "Metaspace: 137K(384K)->138K(384K) NonClass: 133K(256K)->133K(256K) Class: 4K(128K)->4K(128K)"
	detail := logLine.Detail

	// Parse metaspace (first part)
	re := regexp.MustCompile(`Metaspace:\s*(\d+)([KMG]?)\((\d+)([KMG])?\)->(\d+)([KMG]?)\((\d+)([KMG]?)`)
	if matches := re.FindStringSubmatch(detail); matches != nil {
		preUsed := parseMemorySize(matches[1], matches[2])
		preCapacity := parseMemorySize(matches[3], matches[4])
		postUsed := parseMemorySize(matches[5], matches[6])
		postCapacity := parseMemorySize(matches[7], matches[8])

		item := &model.GCMemoryItem{
			Area:         model.MemoryAreaMetaspace,
			PreUsed:      preUsed,
			PreCapacity:  preCapacity,
			PostUsed:     postUsed,
			PostCapacity: postCapacity,
		}
		event.Memory[string(model.MemoryAreaMetaspace)] = item
	}
}

// handleCPU handles [gc,cpu] lines
func (p *G1Parser) handleCPU(logLine *LogLine) {
	// CPU line may come after the event is completed, so we need to find it in both pending and completed events
	event := p.state.GetCurrentEvent(logLine.GCID)
	if event == nil {
		// Try to find in recently completed events
		event = p.state.GetCompletedEvent(logLine.GCID)
	}
	if event == nil {
		return
	}

	// Format: "User=0.04s Sys=0.00s Real=0.02s"
	detail := logLine.Detail

	re := regexp.MustCompile(`User=(\d+\.?\d*)s\s+Sys=(\d+\.?\d*)s\s+Real=(\d+\.?\d*)s`)
	if matches := re.FindStringSubmatch(detail); matches != nil {
		user, _ := strconv.ParseFloat(matches[1], 64)
		sys, _ := strconv.ParseFloat(matches[2], 64)
		real, _ := strconv.ParseFloat(matches[3], 64)

		event.CpuTime = &model.CpuTime{
			User: user,
			Sys:  sys,
			Real: real,
		}
	}
}

// handlePhases handles [gc,phases] lines
func (p *G1Parser) handlePhases(logLine *LogLine) {
	event := p.state.GetCurrentEvent(logLine.GCID)
	if event == nil {
		return
	}

	// Format: "  Pre Evacuate Collection Set: 0.1ms"
	// Format: "  Merge Heap Roots: 0.1ms"
	// Format: "  Evacuate Collection Set: 17.1ms"
	// Format: "  Post Evacuate Collection Set: 1.4ms"
	// Format: "  Other: 0.2ms"
	detail := strings.TrimSpace(logLine.Detail)

	re := regexp.MustCompile(`^(.+?):\s*(\d+\.?\d*)ms$`)
	if matches := re.FindStringSubmatch(detail); matches != nil {
		phaseName := strings.TrimSpace(matches[1])
		duration, _ := strconv.ParseFloat(matches[2], 64)

		phase := &model.GCEventPhase{
			EventType: p.getPhaseType(phaseName),
			Duration:  duration,
		}

		event.Phases = append(event.Phases, phase)
	}
}

// handleMarking handles [gc,marking] lines
func (p *G1Parser) handleMarking(logLine *LogLine) {
	event := p.state.GetCurrentEvent(logLine.GCID)
	if event == nil {
		return
	}

	// Format: "Concurrent Clear Claimed Marks 0.014ms"
	// Format: "Concurrent Scan Root Regions 4.317ms"
	// Format: "Concurrent Mark From Roots 20.777ms"
	detail := strings.TrimSpace(logLine.Detail)

	re := regexp.MustCompile(`^(.+?)\s+(\d+\.?\d*)ms$`)
	if matches := re.FindStringSubmatch(detail); matches != nil {
		phaseName := strings.TrimSpace(matches[1])
		duration, _ := strconv.ParseFloat(matches[2], 64)

		phase := &model.GCEventPhase{
			EventType: p.getPhaseType(phaseName),
			Duration:  duration,
		}

		event.Phases = append(event.Phases, phase)
	}
}

// handleInit handles [gc,init] lines
func (p *G1Parser) handleInit(logLine *LogLine) {
	// Format: "Heap Region Size: 2M"
	detail := logLine.Detail

	if strings.HasPrefix(detail, "Heap Region Size:") {
		parts := strings.Fields(detail)
		if len(parts) >= 3 {
			size := parseMemorySize(parts[2], "")
			p.regionSize = size
		}
	}
}

// getPhaseType converts a phase name to GCEventType
func (p *G1Parser) getPhaseType(phaseName string) model.GCEventType {
	switch phaseName {
	case "Pre Evacuate Collection Set":
		return "PreEvacuateCollectionSet"
	case "Merge Heap Roots":
		return "MergeHeapRoots"
	case "Evacuate Collection Set":
		return "EvacuateCollectionSet"
	case "Post Evacuate Collection Set":
		return "PostEvacuateCollectionSet"
	case "Other":
		return "Other"
	case "Concurrent Clear Claimed Marks":
		return "ConcurrentClearClaimedMarks"
	case "Concurrent Scan Root Regions":
		return "ConcurrentScanRootRegions"
	case "Concurrent Mark From Roots":
		return "ConcurrentMarkFromRoots"
	case "Concurrent Mark":
		return "ConcurrentMark"
	case "Concurrent Preclean":
		return "ConcurrentPreclean"
	case "Concurrent Rebuild Remembered Sets":
		return "ConcurrentRebuildRememberedSets"
	case "Concurrent Cleanup for Next Mark":
		return "ConcurrentCleanupForNextMark"
	case "Pause Remark":
		return model.EventTypeG1Remark
	case "Pause Cleanup":
		return model.EventTypeG1Cleanup
	default:
		return model.EventTypeUndefined
	}
}

// FlushPendingEvents flushes any pending events
func (p *G1Parser) FlushPendingEvents() []*model.GCEvent {
	return p.state.FlushPendingEvents()
}

// GetState returns the parser state
func (p *G1Parser) GetState() *ParserState {
	return p.state
}

// Helper functions

// isDatestamp checks if a string is an ISO datestamp
func isDatestamp(s string) bool {
	// Format: 2025-03-12T17:42:48.602+0800
	return strings.Contains(s, "T") && strings.Contains(s, "-") && strings.Contains(s, ":")
}

// isLogLevel checks if a string is a log level
func isLogLevel(s string) bool {
	switch s {
	case "error", "warning", "info", "debug", "trace":
		return true
	default:
		return false
	}
}

// parseUptime parses an uptime string (e.g., "0.040s") to milliseconds
func parseUptime(s string) (float64, error) {
	s = strings.TrimSuffix(s, "s")
	// Convert seconds to milliseconds
	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return val * 1000, nil
}

// parseMillis parses a duration string (e.g., "19.138ms") to milliseconds
func parseMillis(s string) (float64, error) {
	s = strings.TrimSuffix(s, "ms")
	return strconv.ParseFloat(s, 64)
}

// parseMemorySize parses a memory size string to KB
func parseMemorySize(value string, unit string) int64 {
	val, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}

	// If unit is provided separately
	if unit != "" {
		switch unit {
		case "K":
			return int64(val)
		case "M":
			return int64(val * 1024)
		case "G":
			return int64(val * 1024 * 1024)
		}
		return int64(val)
	}

	// If unit is part of the value string
	if strings.HasSuffix(value, "K") {
		v, _ := strconv.ParseFloat(strings.TrimSuffix(value, "K"), 64)
		return int64(v)
	} else if strings.HasSuffix(value, "M") {
		v, _ := strconv.ParseFloat(strings.TrimSuffix(value, "M"), 64)
		return int64(v * 1024)
	} else if strings.HasSuffix(value, "G") {
		v, _ := strconv.ParseFloat(strings.TrimSuffix(value, "G"), 64)
		return int64(v * 1024 * 1024)
	}

	return int64(val)
}

// splitByParentheses splits a string by content in parentheses
func splitByParentheses(s string) []string {
	var result []string
	depth := 0
	start := -1

	for i, c := range s {
		if c == '(' {
			if depth == 0 {
				start = i + 1
			}
			depth++
		} else if c == ')' {
			depth--
			if depth == 0 && start != -1 {
				result = append(result, s[start:i])
				start = -1
			}
		}
	}

	return result
}
