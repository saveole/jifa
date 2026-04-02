package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AbnormalType represents the type of GC abnormality
// Aligned with Jifa AbnormalType enum
type AbnormalType string

const (
	// Critical issues - ordered by general importance
	AbnormalTypeOutOfMemory        AbnormalType = "OUT_OF_MEMORY"
	AbnormalTypeAllocationStall    AbnormalType = "ALLOCATION_STALL"
	AbnormalTypeMetaspaceFullGC    AbnormalType = "METASPACE_FULL_GC"
	AbnormalTypeHeapMemoryFullGC   AbnormalType = "HEAP_MEMORY_FULL_GC"
	AbnormalTypeFrequentYoungGC    AbnormalType = "FREQUENT_YOUNG_GC"
	AbnormalTypeLongYoungGCPause   AbnormalType = "LONG_YOUNG_GC_PAUSE"
	AbnormalTypeSystemGC           AbnormalType = "SYSTEM_GC"
	AbnormalTypeLongG1Remark       AbnormalType = "LONG_G1_REMARK"
	AbnormalTypeLongCMSRemark      AbnormalType = "LONG_CMS_REMARK"

	// Detail-level issues
	AbnormalTypeBadDuration        AbnormalType = "BAD_DURATION"
	AbnormalTypeBadEventType       AbnormalType = "BAD_EVENT_TYPE"
	AbnormalTypeBadCauseFullGC     AbnormalType = "BAD_CAUSE_FULL_GC"
	AbnormalTypeBadInterval        AbnormalType = "BAD_INTERVAL"
	AbnormalTypeBadPromotion       AbnormalType = "BAD_PROMOTION"
	AbnormalTypeBadYoungGenCapacity AbnormalType = "BAD_YOUNG_GEN_CAPACITY"
	AbnormalTypeBadOldGenCapacity  AbnormalType = "BAD_OLD_GEN_CAPACITY"
	AbnormalTypeBadHumongousUsed   AbnormalType = "BAD_HUMONGOUS_USED"
	AbnormalTypeBadHeapUsed        AbnormalType = "BAD_HEAP_USED"
	AbnormalTypeBadOldUsed         AbnormalType = "BAD_OLD_USED"
	AbnormalTypeBadMetaspaceUsed   AbnormalType = "BAD_METASPACE_USED"
	AbnormalTypeBadSys             AbnormalType = "BAD_SYS"
	AbnormalTypeBadUsr             AbnormalType = "BAD_USR"
	AbnormalTypeToSpaceExhausted   AbnormalType = "TO_SPACE_EXHAUSTED"
)

// Severity represents the severity level of an issue
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityWarning  Severity = "warning"
	SeverityInfo     Severity = "info"
)

// SuggestionType represents the type of tuning suggestion
type SuggestionType string

const (
	SuggestionIncreaseHeap          SuggestionType = "INCREASE_HEAP"
	SuggestionDecreaseHeap          SuggestionType = "DECREASE_HEAP"
	SuggestionTuneYoungGen          SuggestionType = "TUNE_YOUNG_GEN"
	SuggestionTuneOldGen            SuggestionType = "TUNE_OLD_GEN"
	SuggestionTuneMetaspace         SuggestionType = "TUNE_METASPACE"
	SuggestionTuneG1RegionSize      SuggestionType = "TUNE_G1_REGION_SIZE"
	SuggestionTuneG1MixedGC         SuggestionType = "TUNE_G1_MIXED_GC"
	SuggestionTuneG1Concurrent      SuggestionType = "TUNE_G1_CONCURRENT"
	SuggestionReduceSystemGC        SuggestionType = "REDUCE_SYSTEM_GC"
	SuggestionCheckForMemoryLeak    SuggestionType = "CHECK_MEMORY_LEAK"
	SuggestionTuneParallelThreads   SuggestionType = "TUNE_PARALLEL_THREADS"
	SuggestionCheckLargeObjects     SuggestionType = "CHECK_LARGE_OBJECTS"
)

// Suggestion represents a tuning suggestion for a GC issue
type Suggestion struct {
	Type        SuggestionType `bson:"type" json:"type"`
	Description string         `bson:"description" json:"description"`
}

// IssueTimeRange represents a time range where an issue occurred
type IssueTimeRange struct {
	Start float64 `bson:"start" json:"start"` // in ms
	End   float64 `bson:"end" json:"end"`     // in ms
}

// Issue represents a diagnosed GC issue
type Issue struct {
	Type        AbnormalType      `bson:"type" json:"type"`
	Severity    Severity          `bson:"severity" json:"severity"`
	Description string            `bson:"description" json:"description"`
	EventGCIDs  []int             `bson:"event_gcids" json:"event_gcids"`
	TimeRanges  []IssueTimeRange  `bson:"time_ranges" json:"time_ranges"`
	Suggestions []Suggestion      `bson:"suggestions" json:"suggestions"`
}

// GCDiagnosis represents diagnosis results for a file
// Aligned with Jifa GlobalAbnormalInfo
type GCDiagnosis struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FileID    primitive.ObjectID `bson:"file_id" json:"file_id"`

	// List of detected issues
	Issues []Issue `bson:"issues" json:"issues"`

	// Most serious problem summary (aligned with Jifa)
	MostSeriousProblem *Issue `bson:"most_serious_problem,omitempty" json:"most_serious_problem,omitempty"`

	// Overall health score (0-100)
	HealthScore int `bson:"health_score" json:"health_score"`

	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// NewGCDiagnosis creates a new GCDiagnosis instance
func NewGCDiagnosis(fileID primitive.ObjectID) *GCDiagnosis {
	now := time.Now()
	return &GCDiagnosis{
		ID:        primitive.NewObjectID(),
		FileID:    fileID,
		Issues:    make([]Issue, 0),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// AddIssue adds a new issue to the diagnosis
func (d *GCDiagnosis) AddIssue(issue Issue) {
	d.Issues = append(d.Issues, issue)
	d.UpdatedAt = time.Now()
}

// CalculateHealthScore calculates the overall health score based on issues
func (d *GCDiagnosis) CalculateHealthScore() {
	score := 100
	for _, issue := range d.Issues {
		switch issue.Severity {
		case SeverityCritical:
			score -= 25
		case SeverityWarning:
			score -= 10
		case SeverityInfo:
			score -= 2
		}
	}
	if score < 0 {
		score = 0
	}
	d.HealthScore = score
	d.UpdatedAt = time.Now()
}

// DetermineMostSeriousProblem identifies the most critical issue
func (d *GCDiagnosis) DetermineMostSeriousProblem() {
	if len(d.Issues) == 0 {
		d.MostSeriousProblem = nil
		return
	}

	// Priority order based on Jifa AbnormalType ordering
	priority := map[AbnormalType]int{
		AbnormalTypeOutOfMemory:        1,
		AbnormalTypeAllocationStall:    2,
		AbnormalTypeMetaspaceFullGC:    3,
		AbnormalTypeHeapMemoryFullGC:   4,
		AbnormalTypeFrequentYoungGC:    5,
		AbnormalTypeLongYoungGCPause:   6,
		AbnormalTypeSystemGC:           7,
		AbnormalTypeLongG1Remark:       8,
		AbnormalTypeLongCMSRemark:      9,
	}

	var mostSerious *Issue
	lowestPriority := 1000

	for i := range d.Issues {
		if p, ok := priority[d.Issues[i].Type]; ok && p < lowestPriority {
			lowestPriority = p
			mostSerious = &d.Issues[i]
		}
	}

	d.MostSeriousProblem = mostSerious
}
