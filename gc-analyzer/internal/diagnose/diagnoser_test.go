package diagnose

import (
	"gc-analyzer/internal/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TestLongYoungGCPause tests LONG_YOUNG_GC_PAUSE detection
func TestLongYoungGCPause(t *testing.T) {
	fileID := primitive.NewObjectID()

	tests := []struct {
		name              string
		events            []*model.GCEvent
		config            DiagnoserConfig
		expectIssue       bool
		expectedType      model.AbnormalType
		expectedSeverity  model.Severity
		expectedGCIDCount int
	}{
		{
			name: "no long pause",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 50.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
				createDiagnosisEvent(fileID, 2, 2000.0, 60.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
			},
			config:            DefaultDiagnoserConfig(),
			expectIssue:       false,
			expectedGCIDCount: 0,
		},
		{
			name: "single long pause",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 50.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
				createDiagnosisEvent(fileID, 2, 2000.0, 150.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause), // > 100ms threshold
			},
			config:            DefaultDiagnoserConfig(),
			expectIssue:       true,
			expectedType:      model.AbnormalTypeLongYoungGCPause,
			expectedSeverity:  model.SeverityWarning,
			expectedGCIDCount: 1,
		},
		{
			name: "multiple long pauses",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 120.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
				createDiagnosisEvent(fileID, 2, 2000.0, 150.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
				createDiagnosisEvent(fileID, 3, 3000.0, 180.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
			},
			config:            DefaultDiagnoserConfig(),
			expectIssue:       true,
			expectedType:      model.AbnormalTypeLongYoungGCPause,
			expectedSeverity:  model.SeverityWarning,
			expectedGCIDCount: 3,
		},
		{
			name: "custom threshold",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 50.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
			},
			config: DiagnoserConfig{
				LongPauseThreshold:           40.0,
				YoungGCFrequentIntervalThreshold: 500.0,
			},
			expectIssue:       true,
			expectedType:      model.AbnormalTypeLongYoungGCPause,
			expectedSeverity:  model.SeverityWarning,
			expectedGCIDCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagnoser := NewGlobalDiagnoser(tt.config)
			for _, event := range tt.events {
				diagnoser.AddEvent(event)
			}
			diagnosis := diagnoser.Diagnose()

			if !tt.expectIssue {
				// Check that no LONG_YOUNG_GC_PAUSE issue exists
				for _, issue := range diagnosis.Issues {
					assert.NotEqual(t, model.AbnormalTypeLongYoungGCPause, issue.Type)
				}
			} else {
				// Find the expected issue
				var found *model.Issue
				for i := range diagnosis.Issues {
					if diagnosis.Issues[i].Type == tt.expectedType {
						found = &diagnosis.Issues[i]
						break
					}
				}
				assert.NotNil(t, found, "Expected issue type %s not found", tt.expectedType)
				if found != nil {
					assert.Equal(t, tt.expectedSeverity, found.Severity)
					assert.Equal(t, tt.expectedGCIDCount, len(found.EventGCIDs))
				}
			}
		})
	}
}

// TestLongG1Remark tests LONG_G1_REMARK detection
func TestLongG1Remark(t *testing.T) {
	fileID := primitive.NewObjectID()

	tests := []struct {
		name              string
		events            []*model.GCEvent
		expectIssue       bool
		expectedGCIDCount int
	}{
		{
			name: "short remark - no issue",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 50.0, model.EventTypeG1Remark, model.CauseG1EvacuationPause),
			},
			expectIssue: false,
		},
		{
			name: "long remark - issue detected",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 150.0, model.EventTypeG1Remark, model.CauseG1EvacuationPause),
			},
			expectIssue:       true,
			expectedGCIDCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagnoser := NewGlobalDiagnoser(DefaultDiagnoserConfig())
			for _, event := range tt.events {
				diagnoser.AddEvent(event)
			}
			diagnosis := diagnoser.Diagnose()

			var found *model.Issue
			for i := range diagnosis.Issues {
				if diagnosis.Issues[i].Type == model.AbnormalTypeLongG1Remark {
					found = &diagnosis.Issues[i]
					break
				}
			}

			if !tt.expectIssue {
				assert.Nil(t, found)
			} else {
				assert.NotNil(t, found)
				if found != nil {
					assert.Equal(t, tt.expectedGCIDCount, len(found.EventGCIDs))
				}
			}
		})
	}
}

// TestFrequentYoungGC tests FREQUENT_YOUNG_GC detection
func TestFrequentYoungGC(t *testing.T) {
	fileID := primitive.NewObjectID()

	tests := []struct {
		name        string
		events      []*model.GCEvent
		expectIssue bool
	}{
		{
			name: "infrequent GC - no issue",
			events: []*model.GCEvent{
				createDiagnosisEventWithInterval(fileID, 1, 0.0, 50.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause, 1000.0),
				createDiagnosisEventWithInterval(fileID, 2, 1000.0, 50.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause, 1000.0),
				createDiagnosisEventWithInterval(fileID, 3, 2000.0, 50.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause, 1000.0),
			},
			expectIssue: false, // 1000ms interval > 500ms threshold
		},
		{
			name: "frequent GC - issue detected",
			events: []*model.GCEvent{
				createDiagnosisEventWithInterval(fileID, 1, 0.0, 50.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause, 100.0),
				createDiagnosisEventWithInterval(fileID, 2, 100.0, 50.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause, 100.0),
				createDiagnosisEventWithInterval(fileID, 3, 200.0, 50.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause, 100.0),
				createDiagnosisEventWithInterval(fileID, 4, 300.0, 50.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause, 100.0),
				createDiagnosisEventWithInterval(fileID, 5, 400.0, 50.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause, 100.0),
			},
			expectIssue: true, // 100ms interval < 500ms threshold
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagnoser := NewGlobalDiagnoser(DefaultDiagnoserConfig())
			for _, event := range tt.events {
				diagnoser.AddEvent(event)
			}
			diagnosis := diagnoser.Diagnose()

			var found *model.Issue
			for i := range diagnosis.Issues {
				if diagnosis.Issues[i].Type == model.AbnormalTypeFrequentYoungGC {
					found = &diagnosis.Issues[i]
					break
				}
			}

			if !tt.expectIssue {
				assert.Nil(t, found)
			} else {
				assert.NotNil(t, found)
			}
		})
	}
}

// TestFullGCCauses tests HEAP_MEMORY_FULL_GC, METASPACE_FULL_GC, SYSTEM_GC detection
func TestFullGCCauses(t *testing.T) {
	fileID := primitive.NewObjectID()

	tests := []struct {
		name         string
		events       []*model.GCEvent
		expectedType model.AbnormalType
		expectIssue  bool
	}{
		{
			name: "metaspace full GC",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 500.0, model.EventTypeG1FullGC, model.CauseMetadataGCThreshold),
			},
			expectedType: model.AbnormalTypeMetaspaceFullGC,
			expectIssue:  true,
		},
		{
			name: "heap memory full GC",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 500.0, model.EventTypeG1FullGC, model.CauseAllocationFailure),
			},
			expectedType: model.AbnormalTypeHeapMemoryFullGC,
			expectIssue:  true,
		},
		{
			name: "system GC",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 500.0, model.EventTypeG1FullGC, model.CauseSystemGC),
			},
			expectedType: model.AbnormalTypeSystemGC,
			expectIssue:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagnoser := NewGlobalDiagnoser(DefaultDiagnoserConfig())
			for _, event := range tt.events {
				diagnoser.AddEvent(event)
			}
			diagnosis := diagnoser.Diagnose()

			var found *model.Issue
			for i := range diagnosis.Issues {
				if diagnosis.Issues[i].Type == tt.expectedType {
					found = &diagnosis.Issues[i]
					break
				}
			}

			if !tt.expectIssue {
				assert.Nil(t, found)
			} else {
				assert.NotNil(t, found, "Expected issue type %s not found", tt.expectedType)
			}
		})
	}
}

// TestHealthScore tests health score calculation
func TestHealthScore(t *testing.T) {
	fileID := primitive.NewObjectID()

	tests := []struct {
		name              string
		events            []*model.GCEvent
		expectedMin       int
		expectedMax       int
	}{
		{
			name:        "healthy - no issues",
			events:      []*model.GCEvent{
				createDiagnosisEventWithInterval(fileID, 1, 0.0, 30.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause, 1000.0),
				createDiagnosisEventWithInterval(fileID, 2, 1000.0, 35.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause, 1000.0),
			},
			expectedMin: 95,
			expectedMax: 100,
		},
		{
			name:        "warning - long pauses",
			events:      []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 150.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
				createDiagnosisEvent(fileID, 2, 2000.0, 180.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
			},
			expectedMin: 70,
			expectedMax: 90,
		},
		{
			name:        "critical - full GC",
			events:      []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 500.0, model.EventTypeG1FullGC, model.CauseAllocationFailure),
			},
			expectedMin: 50,
			expectedMax: 85,
		},
		{
			name:        "multiple critical issues",
			events:      []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 500.0, model.EventTypeG1FullGC, model.CauseMetadataGCThreshold),
				createDiagnosisEvent(fileID, 2, 2000.0, 500.0, model.EventTypeG1FullGC, model.CauseAllocationFailure),
				createDiagnosisEvent(fileID, 3, 3000.0, 500.0, model.EventTypeG1FullGC, model.CauseSystemGC),
			},
			expectedMin: 0,
			expectedMax: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagnoser := NewGlobalDiagnoser(DefaultDiagnoserConfig())
			for _, event := range tt.events {
				diagnoser.AddEvent(event)
			}
			diagnosis := diagnoser.Diagnose()

			assert.GreaterOrEqual(t, diagnosis.HealthScore, tt.expectedMin, "Health score too low")
			assert.LessOrEqual(t, diagnosis.HealthScore, tt.expectedMax, "Health score too high")
		})
	}
}

// TestMostSeriousProblem tests most serious problem identification
func TestMostSeriousProblem(t *testing.T) {
	fileID := primitive.NewObjectID()

	tests := []struct {
		name                   string
		events                 []*model.GCEvent
		expectedProblemType    model.AbnormalType
	}{
		{
			name: "long pause is more serious than system GC",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 150.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
				createDiagnosisEvent(fileID, 2, 2000.0, 500.0, model.EventTypeG1FullGC, model.CauseSystemGC),
			},
			expectedProblemType: model.AbnormalTypeLongYoungGCPause, // LONG_YOUNG_GC_PAUSE (6) < SYSTEM_GC (7) in priority
		},
		{
			name: "full GC is more serious than long pause",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 150.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
				createDiagnosisEvent(fileID, 2, 2000.0, 500.0, model.EventTypeG1FullGC, model.CauseAllocationFailure),
			},
			expectedProblemType: model.AbnormalTypeHeapMemoryFullGC, // Heap Full GC is higher priority
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagnoser := NewGlobalDiagnoser(DefaultDiagnoserConfig())
			for _, event := range tt.events {
				diagnoser.AddEvent(event)
			}
			diagnosis := diagnoser.Diagnose()

			if tt.expectedProblemType != "" {
				assert.NotNil(t, diagnosis.MostSeriousProblem)
				if diagnosis.MostSeriousProblem != nil {
					assert.Equal(t, tt.expectedProblemType, diagnosis.MostSeriousProblem.Type)
				}
			}
		})
	}
}

// TestSuggestions tests suggestion generation
func TestSuggestions(t *testing.T) {
	fileID := primitive.NewObjectID()

	tests := []struct {
		name                string
		events              []*model.GCEvent
		expectedSuggestions []model.SuggestionType
	}{
		{
			name: "metaspace full GC suggestions",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 500.0, model.EventTypeG1FullGC, model.CauseMetadataGCThreshold),
			},
			expectedSuggestions: []model.SuggestionType{
				model.SuggestionTuneMetaspace,
			},
		},
		{
			name: "long young GC pause suggestions",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 200.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause),
			},
			expectedSuggestions: []model.SuggestionType{
				model.SuggestionTuneYoungGen,
			},
		},
		{
			name: "system GC suggestions",
			events: []*model.GCEvent{
				createDiagnosisEvent(fileID, 1, 1000.0, 500.0, model.EventTypeG1FullGC, model.CauseSystemGC),
			},
			expectedSuggestions: []model.SuggestionType{
				model.SuggestionReduceSystemGC,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diagnoser := NewGlobalDiagnoser(DefaultDiagnoserConfig())
			for _, event := range tt.events {
				diagnoser.AddEvent(event)
			}
			diagnosis := diagnoser.Diagnose()

			// Find the issue with expected type
			for _, expectedSuggestion := range tt.expectedSuggestions {
				found := false
				for _, issue := range diagnosis.Issues {
					for _, suggestion := range issue.Suggestions {
						if suggestion.Type == expectedSuggestion {
							found = true
							break
						}
					}
				}
				assert.True(t, found, "Expected suggestion %s not found", expectedSuggestion)
			}
		})
	}
}

// TestIncrementalDiagnosis tests incremental diagnosis updates
func TestIncrementalDiagnosis(t *testing.T) {
	fileID := primitive.NewObjectID()

	diagnoser := NewGlobalDiagnoser(DefaultDiagnoserConfig())

	// Add first event - should trigger long pause
	diagnoser.AddEvent(createDiagnosisEvent(fileID, 1, 1000.0, 150.0, model.EventTypeG1YoungGC, model.CauseG1EvacuationPause))
	diagnosis1 := diagnoser.Diagnose()
	assert.GreaterOrEqual(t, len(diagnosis1.Issues), 1)

	// Add second event - should add another issue
	diagnoser.AddEvent(createDiagnosisEvent(fileID, 2, 2000.0, 500.0, model.EventTypeG1FullGC, model.CauseSystemGC))
	diagnosis2 := diagnoser.Diagnose()
	assert.Greater(t, len(diagnosis2.Issues), len(diagnosis1.Issues))
}

// Helper functions

func createDiagnosisEvent(fileID primitive.ObjectID, gcid int, startTime, pause float64, eventType model.GCEventType, cause model.GCCause) *model.GCEvent {
	event := model.NewGCEvent(fileID, gcid)
	event.SetStartTime(startTime)
	event.Duration = pause
	event.Pause = pause
	event.EventType = eventType
	event.Cause = cause
	return event
}

func createDiagnosisEventWithInterval(fileID primitive.ObjectID, gcid int, startTime, pause float64, eventType model.GCEventType, cause model.GCCause, interval float64) *model.GCEvent {
	event := createDiagnosisEvent(fileID, gcid, startTime, pause, eventType, cause)
	event.Interval = interval
	return event
}
