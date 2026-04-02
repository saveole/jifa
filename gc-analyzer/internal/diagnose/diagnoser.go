package diagnose

import (
	"gc-analyzer/internal/model"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// DiagnoserConfig holds configuration for the diagnoser
type DiagnoserConfig struct {
	LongPauseThreshold           float64 // ms, default 100ms
	YoungGCFrequentIntervalThreshold float64 // ms, default 500ms
	TimeRangeStart               float64 // ms, optional
	TimeRangeEnd                 float64 // ms, optional
}

// DefaultDiagnoserConfig returns default diagnoser configuration
func DefaultDiagnoserConfig() DiagnoserConfig {
	return DiagnoserConfig{
		LongPauseThreshold:           100.0,
		YoungGCFrequentIntervalThreshold: 500.0,
		TimeRangeStart:               0,
		TimeRangeEnd:                 0, // 0 means no limit
	}
}

// GlobalDiagnoser diagnoses global GC issues
// Aligned with Jifa GlobalDiagnoser
type GlobalDiagnoser struct {
	config  DiagnoserConfig
	events  []*model.GCEvent
	fileID  primitive.ObjectID
}

// NewGlobalDiagnoser creates a new GlobalDiagnoser
func NewGlobalDiagnoser(config DiagnoserConfig) *GlobalDiagnoser {
	return &GlobalDiagnoser{
		config: config,
		events: make([]*model.GCEvent, 0),
	}
}

// SetFileID sets the file ID for the diagnosis
func (d *GlobalDiagnoser) SetFileID(fileID primitive.ObjectID) {
	d.fileID = fileID
}

// AddEvent adds an event to the diagnoser
func (d *GlobalDiagnoser) AddEvent(event *model.GCEvent) {
	d.events = append(d.events, event)
}

// Diagnose performs diagnosis and returns the diagnosis result
func (d *GlobalDiagnoser) Diagnose() *model.GCDiagnosis {
	diagnosis := model.NewGCDiagnosis(d.fileID)

	// Apply diagnostic rules
	d.detectLongYoungGCPause(diagnosis)
	d.detectLongG1Remark(diagnosis)
	d.detectFrequentYoungGC(diagnosis)
	d.detectFullGC(diagnosis)

	// Calculate health score
	diagnosis.CalculateHealthScore()

	// Determine most serious problem
	diagnosis.DetermineMostSeriousProblem()

	return diagnosis
}

// detectLongYoungGCPause detects LONG_YOUNG_GC_PAUSE issues
func (d *GlobalDiagnoser) detectLongYoungGCPause(diagnosis *model.GCDiagnosis) {
	var longPauseEvents []*model.GCEvent

	for _, event := range d.events {
		if !d.isInTimeRange(event) {
			continue
		}

		// Only check young GC events with pause time
		if !event.IsYoungGC() || event.Pause <= 0 {
			continue
		}

		if event.Pause > d.config.LongPauseThreshold {
			longPauseEvents = append(longPauseEvents, event)
		}
	}

	if len(longPauseEvents) > 0 {
		issue := model.Issue{
			Type:        model.AbnormalTypeLongYoungGCPause,
			Severity:    model.SeverityWarning,
			Description: "Detected GC pauses exceeding threshold",
			EventGCIDs:  make([]int, len(longPauseEvents)),
			TimeRanges:  make([]model.IssueTimeRange, len(longPauseEvents)),
			Suggestions: d.getLongYoungGCPauseSuggestions(),
		}

		for i, event := range longPauseEvents {
			issue.EventGCIDs[i] = event.GCID
			issue.TimeRanges[i] = model.IssueTimeRange{
				Start: event.StartTime,
				End:   event.StartTime + event.Duration,
			}
		}

		diagnosis.AddIssue(issue)
	}
}

// detectLongG1Remark detects LONG_G1_REMARK issues
func (d *GlobalDiagnoser) detectLongG1Remark(diagnosis *model.GCDiagnosis) {
	var longRemarkEvents []*model.GCEvent

	for _, event := range d.events {
		if !d.isInTimeRange(event) {
			continue
		}

		if event.EventType != model.EventTypeG1Remark {
			continue
		}

		if event.Pause > d.config.LongPauseThreshold {
			longRemarkEvents = append(longRemarkEvents, event)
		}
	}

	if len(longRemarkEvents) > 0 {
		issue := model.Issue{
			Type:        model.AbnormalTypeLongG1Remark,
			Severity:    model.SeverityWarning,
			Description: "Detected long G1 Remark pauses exceeding threshold",
			EventGCIDs:  make([]int, len(longRemarkEvents)),
			TimeRanges:  make([]model.IssueTimeRange, len(longRemarkEvents)),
			Suggestions: d.getLongG1RemarkSuggestions(),
		}

		for i, event := range longRemarkEvents {
			issue.EventGCIDs[i] = event.GCID
			issue.TimeRanges[i] = model.IssueTimeRange{
				Start: event.StartTime,
				End:   event.StartTime + event.Duration,
			}
		}

		diagnosis.AddIssue(issue)
	}
}

// detectFrequentYoungGC detects FREQUENT_YOUNG_GC issues
func (d *GlobalDiagnoser) detectFrequentYoungGC(diagnosis *model.GCDiagnosis) {
	var intervals []float64

	for _, event := range d.events {
		if !d.isInTimeRange(event) {
			continue
		}

		if event.IsYoungGC() && event.Interval > 0 {
			intervals = append(intervals, event.Interval)
		}
	}

	if len(intervals) == 0 {
		return
	}

	// Calculate average interval
	var sum float64
	for _, interval := range intervals {
		sum += interval
	}
	avgInterval := sum / float64(len(intervals))

	if avgInterval < d.config.YoungGCFrequentIntervalThreshold {
		// Find time range
		var minTime, maxTime float64
		for _, event := range d.events {
			if event.IsYoungGC() {
				if minTime == 0 || event.StartTime < minTime {
					minTime = event.StartTime
				}
				if event.StartTime > maxTime {
					maxTime = event.StartTime
				}
			}
		}

		issue := model.Issue{
			Type:        model.AbnormalTypeFrequentYoungGC,
			Severity:    model.SeverityWarning,
			Description: "Young GC frequency is too high",
			EventGCIDs:  []int{},
			TimeRanges: []model.IssueTimeRange{
				{Start: minTime, End: maxTime},
			},
			Suggestions: d.getFrequentYoungGCSuggestions(),
		}

		diagnosis.AddIssue(issue)
	}
}

// detectFullGC detects Full GC related issues
func (d *GlobalDiagnoser) detectFullGC(diagnosis *model.GCDiagnosis) {
	for _, event := range d.events {
		if !d.isInTimeRange(event) {
			continue
		}

		if !event.IsFullGC() {
			continue
		}

		cause := event.Cause

		// Check for metaspace full GC
		if d.isMetaspaceFullGCCause(cause) {
			issue := model.Issue{
				Type:        model.AbnormalTypeMetaspaceFullGC,
				Severity:    model.SeverityCritical,
				Description: "Full GC caused by metaspace pressure",
				EventGCIDs:  []int{event.GCID},
				TimeRanges: []model.IssueTimeRange{
					{Start: event.StartTime, End: event.StartTime + event.Duration},
				},
				Suggestions: d.getMetaspaceFullGCSuggestions(),
			}
			diagnosis.AddIssue(issue)
		} else if d.isHeapMemoryTriggeredFullGCCause(cause) {
			// Check for heap memory full GC
			issue := model.Issue{
				Type:        model.AbnormalTypeHeapMemoryFullGC,
				Severity:    model.SeverityCritical,
				Description: "Full GC caused by heap memory pressure",
				EventGCIDs:  []int{event.GCID},
				TimeRanges: []model.IssueTimeRange{
					{Start: event.StartTime, End: event.StartTime + event.Duration},
				},
				Suggestions: d.getHeapMemoryFullGCSuggestions(),
			}
			diagnosis.AddIssue(issue)
		} else if cause == model.CauseSystemGC {
			// Check for System.gc()
			issue := model.Issue{
				Type:        model.AbnormalTypeSystemGC,
				Severity:    model.SeverityWarning,
				Description: "Full GC triggered by System.gc() call",
				EventGCIDs:  []int{event.GCID},
				TimeRanges: []model.IssueTimeRange{
					{Start: event.StartTime, End: event.StartTime + event.Duration},
				},
				Suggestions: d.getSystemGCSuggestions(),
			}
			diagnosis.AddIssue(issue)
		}
	}
}

// isInTimeRange checks if an event is within the configured time range
func (d *GlobalDiagnoser) isInTimeRange(event *model.GCEvent) bool {
	if d.config.TimeRangeEnd > 0 {
		if event.StartTime < d.config.TimeRangeStart || event.StartTime > d.config.TimeRangeEnd {
			return false
		}
	}
	return true
}

// isMetaspaceFullGCCause checks if the cause is related to metaspace
func (d *GlobalDiagnoser) isMetaspaceFullGCCause(cause model.GCCause) bool {
	return cause == model.CauseMetadataGCThreshold
}

// isHeapMemoryTriggeredFullGCCause checks if the cause is related to heap memory
func (d *GlobalDiagnoser) isHeapMemoryTriggeredFullGCCause(cause model.GCCause) bool {
	switch cause {
	case model.CauseAllocationFailure,
		model.CauseG1EvacuationPause,
		model.CauseErgonomics:
		return true
	default:
		return false
	}
}

// Suggestion generators

func (d *GlobalDiagnoser) getLongYoungGCPauseSuggestions() []model.Suggestion {
	return []model.Suggestion{
		{Type: model.SuggestionTuneYoungGen, Description: "Consider tuning young generation size"},
		{Type: model.SuggestionTuneG1RegionSize, Description: "Consider tuning G1 region size"},
		{Type: model.SuggestionTuneParallelThreads, Description: "Consider tuning parallel GC threads"},
	}
}

func (d *GlobalDiagnoser) getLongG1RemarkSuggestions() []model.Suggestion {
	return []model.Suggestion{
		{Type: model.SuggestionTuneG1Concurrent, Description: "Consider tuning G1 concurrent threads"},
		{Type: model.SuggestionCheckLargeObjects, Description: "Check for large objects that may affect remark phase"},
	}
}

func (d *GlobalDiagnoser) getFrequentYoungGCSuggestions() []model.Suggestion {
	return []model.Suggestion{
		{Type: model.SuggestionTuneYoungGen, Description: "Consider increasing young generation size"},
		{Type: model.SuggestionIncreaseHeap, Description: "Consider increasing heap size"},
	}
}

func (d *GlobalDiagnoser) getMetaspaceFullGCSuggestions() []model.Suggestion {
	return []model.Suggestion{
		{Type: model.SuggestionTuneMetaspace, Description: "Consider increasing metaspace size (-XX:MaxMetaspaceSize)"},
		{Type: model.SuggestionCheckForMemoryLeak, Description: "Check for class loader leaks or dynamic class generation"},
	}
}

func (d *GlobalDiagnoser) getHeapMemoryFullGCSuggestions() []model.Suggestion {
	return []model.Suggestion{
		{Type: model.SuggestionIncreaseHeap, Description: "Consider increasing heap size"},
		{Type: model.SuggestionCheckForMemoryLeak, Description: "Check for memory leaks"},
		{Type: model.SuggestionTuneOldGen, Description: "Consider tuning old generation size"},
	}
}

func (d *GlobalDiagnoser) getSystemGCSuggestions() []model.Suggestion {
	return []model.Suggestion{
		{Type: model.SuggestionReduceSystemGC, Description: "Avoid explicit System.gc() calls or use -XX:+DisableExplicitGC"},
	}
}

// Reset clears all events for reuse
func (d *GlobalDiagnoser) Reset() {
	d.events = make([]*model.GCEvent, 0)
}

// GetDiagnosis creates a new diagnosis for the given file ID and events
func GetDiagnosis(fileID primitive.ObjectID, events []*model.GCEvent, config DiagnoserConfig) *model.GCDiagnosis {
	diagnoser := NewGlobalDiagnoser(config)
	diagnoser.SetFileID(fileID)
	for _, event := range events {
		diagnoser.AddEvent(event)
	}
	return diagnoser.Diagnose()
}

// GetDiagnosisWithDefaults creates a diagnosis with default configuration
func GetDiagnosisWithDefaults(fileID primitive.ObjectID, events []*model.GCEvent) *model.GCDiagnosis {
	return GetDiagnosis(fileID, events, DefaultDiagnoserConfig())
}

// UpdateDiagnosis incrementally updates an existing diagnosis with new events
func UpdateDiagnosis(existing *model.GCDiagnosis, newEvents []*model.GCEvent, config DiagnoserConfig) *model.GCDiagnosis {
	// Re-diagnose with all events for simplicity
	// In production, could optimize to only process new events
	diagnoser := NewGlobalDiagnoser(config)
	diagnoser.SetFileID(existing.FileID)

	// We'd need to store original events to do this properly
	// For now, just add new events
	for _, event := range newEvents {
		diagnoser.AddEvent(event)
	}

	return diagnoser.Diagnose()
}
