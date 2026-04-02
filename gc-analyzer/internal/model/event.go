package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// GCEventType represents the type of GC event
// Aligned with Jifa GCEventType
type GCEventType string

const (
	// G1 GC Event Types
	EventTypeG1YoungGC            GCEventType = "G1YoungGC"
	EventTypeG1MixedGC            GCEventType = "G1MixedGC"
	EventTypeG1ConcurrentCycle    GCEventType = "G1ConcurrentCycle"
	EventTypeG1Remark             GCEventType = "G1Remark"
	EventTypeG1Cleanup            GCEventType = "G1Cleanup"
	EventTypeG1FullGC             GCEventType = "G1FullGC"
	EventTypeG1EvacuationPause    GCEventType = "G1EvacuationPause"
	EventTypeG1ConcurrentStart    GCEventType = "G1ConcurrentStart"

	// Generic event types
	EventTypeYoungGC  GCEventType = "YoungGC"
	EventTypeFullGC   GCEventType = "FullGC"
	EventTypeSafepoint GCEventType = "Safepoint"
	EventTypeUndefined GCEventType = "Undefined"
)

// GCCause represents the cause of a GC event
// Aligned with Jifa GCCause
type GCCause string

const (
	CauseG1EvacuationPause    GCCause = "G1 Evacuation Pause"
	CauseG1PreventiveCleanup  GCCause = "G1 Preventive Cleanup"
	CauseMetadataGCThreshold  GCCause = "Metadata GC Threshold"
	CauseAllocationFailure    GCCause = "Allocation Failure"
	CauseSystemGC             GCCause = "System"
	CauseHeapDump             GCCause = "Heap Dump"
	CauseHeapInspection       GCCause = "Heap Inspection"
	CauseErgonomics           GCCause = "Ergonomics"
	CauseGCTimeLimitExceeded  GCCause = "GC Time Limit Exceeded"
	CauseUnknown              GCCause = "Unknown"
)

// MemoryArea represents different memory areas in the JVM
// Aligned with Jifa MemoryArea
type MemoryArea string

const (
	MemoryAreaEden      MemoryArea = "eden"
	MemoryAreaSurvivor  MemoryArea = "survivor"
	MemoryAreaYoung     MemoryArea = "young"
	MemoryAreaOld       MemoryArea = "old"
	MemoryAreaHumongous MemoryArea = "humongous"
	MemoryAreaHeap      MemoryArea = "heap"
	MemoryAreaMetaspace MemoryArea = "metaspace"
	MemoryAreaArchive   MemoryArea = "archive"
)

// GCMemoryItem represents memory usage for a specific area
// Aligned with Jifa GCMemoryItem
type GCMemoryItem struct {
	Area         MemoryArea `bson:"area" json:"area"`
	PreUsed      int64      `bson:"used_before" json:"used_before"`       // in KB
	PreCapacity  int64      `bson:"capacity_before" json:"capacity_before"` // in KB
	PostUsed     int64      `bson:"used_after" json:"used_after"`         // in KB
	PostCapacity int64      `bson:"capacity" json:"capacity"`             // in KB
}

// CpuTime represents CPU time information
// Aligned with Jifa CpuTime
type CpuTime struct {
	User float64 `bson:"user" json:"user"` // in seconds
	Sys  float64 `bson:"sys" json:"sys"`   // in seconds
	Real float64 `bson:"real" json:"real"` // in seconds
}

// ReferenceGC represents reference processing information
// Aligned with Jifa ReferenceGC
type ReferenceGC struct {
	SoftRefs   int `bson:"soft_refs" json:"soft_refs"`
	WeakRefs   int `bson:"weak_refs" json:"weak_refs"`
	FinalRefs  int `bson:"final_refs" json:"final_refs"`
	PhantomRefs int `bson:"phantom_refs" json:"phantom_refs"`
}

// GCEventFlags represents boolean flags for special GC situations
// Aligned with Jifa GCEventBooleanType
type GCEventFlags struct {
	InitialMark      bool `bson:"initial_mark" json:"initial_mark"`
	PrepareMixed     bool `bson:"prepare_mixed" json:"prepare_mixed"`
	ToSpaceExhausted bool `bson:"to_space_exhausted" json:"to_space_exhausted"`
}

// GCEventPhase represents a phase within a GC event
type GCEventPhase struct {
	EventType GCEventType       `bson:"event_type" json:"event_type"`
	Duration  float64           `bson:"duration" json:"duration"` // in ms
	Memory    map[string]*GCMemoryItem `bson:"memory,omitempty" json:"memory,omitempty"`
}

// GCEvent represents a single GC event
// Aligned with Jifa GCEvent - all key fields preserved
type GCEvent struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FileID      primitive.ObjectID `bson:"file_id" json:"file_id"`
	GCID        int                `bson:"gcid" json:"gcid"`                 // GC ID from log
	EventType   GCEventType        `bson:"event_type" json:"event_type"`
	Cause       GCCause            `bson:"cause" json:"cause"`

	// Timing information (in ms)
	StartTime     float64 `bson:"start_time" json:"start_time"`         // milliseconds from JVM start
	Duration      float64 `bson:"duration" json:"duration"`             // in ms
	Pause         float64 `bson:"pause" json:"pause"`                   // actual pause time in ms
	Interval      float64 `bson:"interval" json:"interval"`             // interval from last same-type event
	CauseInterval float64 `bson:"cause_interval" json:"cause_interval"` // interval from last same-type+cause event

	// Memory information by area
	Memory map[string]*GCMemoryItem `bson:"memory" json:"memory"`

	// Object statistics (in KB)
	Promotion   int64 `bson:"promotion" json:"promotion"`     // objects promoted to old gen
	Allocation  int64 `bson:"allocation" json:"allocation"`   // allocated during interval
	Reclamation int64 `bson:"reclamation" json:"reclamation"` // memory reclaimed

	// Phases (for events with sub-phases)
	Phases []*GCEventPhase `bson:"phases,omitempty" json:"phases,omitempty"`

	// Additional info
	CpuTime     *CpuTime     `bson:"cpu_time,omitempty" json:"cpu_time,omitempty"`
	ReferenceGC *ReferenceGC `bson:"reference_gc,omitempty" json:"reference_gc,omitempty"`
	Flags       GCEventFlags `bson:"flags" json:"flags"`

	// Raw log line for debugging
	RawLine   string    `bson:"raw_line" json:"raw_line"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`

	// Internal parsing state
	startTimeSet bool // Track if start time was explicitly set
}

// GCEventFilter represents filter options for querying events
type GCEventFilter struct {
	FileID      primitive.ObjectID `json:"file_id"`
	StartTime   *float64           `json:"start_time,omitempty"`
	EndTime     *float64           `json:"end_time,omitempty"`
	EventType   GCEventType        `json:"event_type,omitempty"`
	Cause       GCCause            `json:"cause,omitempty"`
	PauseMin    *float64           `json:"pause_min,omitempty"`
	Page        int                `json:"page"`
	PageSize    int                `json:"page_size"`
}

// NewGCEvent creates a new GCEvent instance
func NewGCEvent(fileID primitive.ObjectID, gcid int) *GCEvent {
	return &GCEvent{
		ID:        primitive.NewObjectID(),
		FileID:    fileID,
		GCID:      gcid,
		Memory:    make(map[string]*GCMemoryItem),
		CreatedAt: time.Now(),
		EventType: EventTypeUndefined,
		Cause:     CauseUnknown,
	}
}

// SetStartTime sets the start time of the event
func (e *GCEvent) SetStartTime(startTime float64) {
	e.StartTime = startTime
	e.startTimeSet = true
}

// IsYoungGC returns true if this is a young GC event
func (e *GCEvent) IsYoungGC() bool {
	return e.EventType == EventTypeG1YoungGC ||
		e.EventType == EventTypeG1EvacuationPause ||
		e.EventType == EventTypeYoungGC
}

// IsFullGC returns true if this is a full GC event
func (e *GCEvent) IsFullGC() bool {
	return e.EventType == EventTypeG1FullGC || e.EventType == EventTypeFullGC
}
