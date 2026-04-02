package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// PauseStatistics represents aggregated pause statistics
// Aligned with Jifa PauseStatistics
type PauseStatistics struct {
	TotalPauseTime  float64 `bson:"total_pause_time" json:"total_pause_time"` // in ms
	PauseCount      int     `bson:"pause_count" json:"pause_count"`
	AveragePause    float64 `bson:"average_pause" json:"average_pause"`       // in ms
	MedianPause     float64 `bson:"median_pause" json:"median_pause"`         // in ms
	P99Pause        float64 `bson:"p99_pause" json:"p99_pause"`               // in ms
	P999Pause       float64 `bson:"p999_pause" json:"p999_pause"`             // in ms
	MaxPause        float64 `bson:"max_pause" json:"max_pause"`               // in ms
}

// PhaseStatisticItem represents statistics for a specific GC phase
// Aligned with Jifa PhaseStatisticItem
type PhaseStatisticItem struct {
	Name           string  `bson:"name" json:"name"`
	Count          int     `bson:"count" json:"count"`
	IntervalAvg    float64 `bson:"interval_avg" json:"interval_avg"`    // in ms
	IntervalMin    float64 `bson:"interval_min" json:"interval_min"`    // in ms
	DurationAvg    float64 `bson:"duration_avg" json:"duration_avg"`    // in ms
	DurationMax    float64 `bson:"duration_max" json:"duration_max"`    // in ms
	TotalDuration  float64 `bson:"total_duration" json:"total_duration"` // in ms
}

// ParentStatisticsInfo represents statistics for a parent event type with its phases
// Aligned with Jifa ParentStatisticsInfo
type ParentStatisticsInfo struct {
	Parent    PhaseStatisticItem   `bson:"parent" json:"parent"`
	Phases    []PhaseStatisticItem `bson:"phases" json:"phases"`
	Causes    []PhaseStatisticItem `bson:"causes" json:"causes"`
}

// PhaseStatistics represents all phase statistics
// Aligned with Jifa PhaseStatistics
type PhaseStatistics struct {
	Parents []ParentStatisticsInfo `bson:"parents" json:"parents"`
}

// MemoryStatisticsItem represents memory statistics for a specific area
// Aligned with Jifa MemoryStatisticsItem
type MemoryStatisticsItem struct {
	CapacityAvg      int64 `bson:"capacity_avg" json:"capacity_avg"`                       // in KB
	UsedMax          int64 `bson:"used_max" json:"used_max"`                               // in KB
	UsedAvgAfterFull int64 `bson:"used_avg_after_full_gc" json:"used_avg_after_full_gc"`   // in KB
	UsedAvgAfterOld  int64 `bson:"used_avg_after_old_gc" json:"used_avg_after_old_gc"`     // in KB
}

// MemoryStatistics represents memory statistics for all areas
// Aligned with Jifa MemoryStatistics
type MemoryStatistics struct {
	Young     MemoryStatisticsItem `bson:"young" json:"young"`
	Old       MemoryStatisticsItem `bson:"old" json:"old"`
	Humongous MemoryStatisticsItem `bson:"humongous,omitempty" json:"humongous,omitempty"`
	Heap      MemoryStatisticsItem `bson:"heap" json:"heap"`
	Metaspace MemoryStatisticsItem `bson:"metaspace" json:"metaspace"`
}

// ObjectStatistics represents object allocation and promotion statistics
// Aligned with Jifa ObjectStatistics
type ObjectStatistics struct {
	AllocationRate float64 `bson:"allocation_rate" json:"allocation_rate"` // KB/ms
	PromotionRate  float64 `bson:"promotion_rate" json:"promotion_rate"`   // KB/ms
	AvgPromotion   int64   `bson:"avg_promotion" json:"avg_promotion"`     // in KB
	MaxPromotion   int64   `bson:"max_promotion" json:"max_promotion"`     // in KB
}

// TimeRange represents a time range for queries
// Aligned with Jifa TimeRange
type TimeRange struct {
	Start float64 `bson:"start" json:"start"` // in ms
	End   float64 `bson:"end" json:"end"`     // in ms
}

// GCModel represents aggregated GC analysis results for a file
// Aligned with Jifa GCModel - stores aggregated statistics
type GCModel struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FileID        primitive.ObjectID `bson:"file_id" json:"file_id"`
	CollectorType string             `bson:"collector_type" json:"collector_type"`
	JDKVersion    string             `bson:"jdk_version" json:"jdk_version"`

	// Statistics
	PauseStats    PauseStatistics    `bson:"pause_statistics" json:"pause_statistics"`
	PhaseStats    PhaseStatistics    `bson:"phase_statistics" json:"phase_statistics"`
	MemoryStats   MemoryStatistics   `bson:"memory_statistics" json:"memory_statistics"`
	ObjectStats   ObjectStatistics   `bson:"object_statistics" json:"object_statistics"`

	// Derived metrics
	Throughput    float64   `bson:"throughput" json:"throughput"` // percentage (0-100)
	TimeRange     TimeRange `bson:"time_range" json:"time_range"`

	// Metadata
	ParallelThreads   int    `bson:"parallel_threads" json:"parallel_threads"`
	ConcurrentThreads int    `bson:"concurrent_threads" json:"concurrent_threads"`
	ReferenceTimestamp int64 `bson:"reference_timestamp" json:"reference_timestamp"` // Unix timestamp in ms

	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// NewGCModel creates a new GCModel instance
func NewGCModel(fileID primitive.ObjectID) *GCModel {
	return &GCModel{
		ID:        primitive.NewObjectID(),
		FileID:    fileID,
		UpdatedAt: time.Now(),
	}
}
