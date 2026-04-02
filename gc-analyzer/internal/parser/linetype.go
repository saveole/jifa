package parser

import (
	"strings"
)

// LineType represents the type of a GC log line
type LineType int

const (
	LineTypeUnknown LineType = iota
	LineTypeGCStart     // [gc,start] - Start of a GC event
	LineTypeGCEnd       // [gc] with duration - End of a GC event
	LineTypeHeap        // [gc,heap] - Heap region info
	LineTypeMetaspace   // [gc,metaspace] - Metaspace info
	LineTypeCPU         // [gc,cpu] - CPU time info
	LineTypePhases      // [gc,phases] - GC phases info
	LineTypeTask        // [gc,task] - Task/worker info
	LineTypeMarking     // [gc,marking] - Concurrent marking info
	LineTypeInit        // [gc,init] - Initialization info
	LineTypeReference   // [gc,ref] - Reference processing info
	LineTypeStringDedup // [stringdedup] - String deduplication info
	LineTypeOther       // Other GC-related lines
)

// String returns the string representation of LineType
func (lt LineType) String() string {
	switch lt {
	case LineTypeGCStart:
		return "GCStart"
	case LineTypeGCEnd:
		return "GCEnd"
	case LineTypeHeap:
		return "Heap"
	case LineTypeMetaspace:
		return "Metaspace"
	case LineTypeCPU:
		return "CPU"
	case LineTypePhases:
		return "Phases"
	case LineTypeTask:
		return "Task"
	case LineTypeMarking:
		return "Marking"
	case LineTypeInit:
		return "Init"
	case LineTypeReference:
		return "Reference"
	case LineTypeStringDedup:
		return "StringDedup"
	case LineTypeOther:
		return "Other"
	default:
		return "Unknown"
	}
}

// IdentifyLineType identifies the type of a GC log line based on tags
func IdentifyLineType(tags []string, detail string) LineType {
	hasTag := func(tag string) bool {
		for _, t := range tags {
			if t == tag {
				return true
			}
		}
		return false
	}

	// Check for gc tag first
	if !hasTag("gc") {
		if hasTag("stringdedup") {
			return LineTypeStringDedup
		}
		return LineTypeUnknown
	}

	// Check specific tags
	if hasTag("start") {
		return LineTypeGCStart
	}
	if hasTag("heap") {
		return LineTypeHeap
	}
	if hasTag("metaspace") {
		return LineTypeMetaspace
	}
	if hasTag("cpu") {
		return LineTypeCPU
	}
	if hasTag("phases") {
		return LineTypePhases
	}
	if hasTag("task") {
		return LineTypeTask
	}
	if hasTag("marking") {
		return LineTypeMarking
	}
	if hasTag("init") {
		return LineTypeInit
	}
	if hasTag("ref") {
		return LineTypeReference
	}

	// Check detail content for end markers
	if strings.HasSuffix(detail, "ms") {
		return LineTypeGCEnd
	}

	return LineTypeOther
}

// LogLine represents a parsed GC log line
type LogLine struct {
	Timestamp   string   // Original timestamp string
	Uptime      float64  // Uptime in milliseconds
	LogLevel    string   // Log level (info, debug, etc.)
	Tags        []string // Tags (gc, heap, etc.)
	GCID        int      // GC ID (-1 if not present)
	Detail      string   // Detail content after GC ID
	LineType    LineType // Identified line type
	RawLine     string   // Original raw line
	LineNumber  int      // Line number in file
}

// IsGCEvent returns true if this line is part of a GC event
func (l *LogLine) IsGCEvent() bool {
	return l.GCID >= 0
}

// ParseError represents a parsing error with context
type ParseError struct {
	LineNumber  int
	Line        string
	Message     string
	Recoverable bool // If true, parsing can continue
}

// Error implements the error interface
func (e *ParseError) Error() string {
	return e.Message
}
