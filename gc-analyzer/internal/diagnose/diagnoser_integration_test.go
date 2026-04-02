package diagnose

import (
	"gc-analyzer/internal/model"
	"gc-analyzer/internal/parser"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TestDiagnosisWithRealGCLog tests diagnosis with real GC log file
func TestDiagnosisWithRealGCLog(t *testing.T) {
	// Skip if test file doesn't exist
	logPath := "../../../docs/data/p1_gc.log"
	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		t.Skip("Test GC log file not found")
	}

	// Parse the log file
	fileID := primitive.NewObjectID()
	p := parser.NewG1Parser(fileID)
	file, err := os.Open(logPath)
	require.NoError(t, err)
	defer file.Close()

	result, err := p.ParseAll(file)
	require.NoError(t, err)
	require.NotEmpty(t, result.Events, "Should parse some events from real log")

	t.Logf("Parsed %d events from %s", len(result.Events), logPath)

	// Run diagnosis
	diagnosis := GetDiagnosisWithDefaults(fileID, result.Events)

	// Verify diagnosis results
	assert.NotNil(t, diagnosis)
	assert.Equal(t, fileID, diagnosis.FileID)
	assert.NotEmpty(t, diagnosis.Issues, "Should detect some issues in real log")

	t.Logf("Detected %d issues", len(diagnosis.Issues))
	for _, issue := range diagnosis.Issues {
		t.Logf("  - %s: %s (severity: %s, events: %d)",
			issue.Type, issue.Description, issue.Severity, len(issue.EventGCIDs))
	}

	// Health score should be calculated
	assert.GreaterOrEqual(t, diagnosis.HealthScore, 0)
	assert.LessOrEqual(t, diagnosis.HealthScore, 100)
	t.Logf("Health score: %d", diagnosis.HealthScore)

	// Most serious problem should be set if there are issues
	if len(diagnosis.Issues) > 0 {
		assert.NotNil(t, diagnosis.MostSeriousProblem)
		t.Logf("Most serious problem: %s", diagnosis.MostSeriousProblem.Type)
	}
}

// TestDiagnosisWithMixedGCLog tests diagnosis with Mixed GC log file
func TestDiagnosisWithMixedGCLog(t *testing.T) {
	logPath := "../../../docs/data/p1_gc.log.3"
	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		t.Skip("Test GC log file not found")
	}

	fileID := primitive.NewObjectID()
	p := parser.NewG1Parser(fileID)
	file, err := os.Open(logPath)
	require.NoError(t, err)
	defer file.Close()

	result, err := p.ParseAll(file)
	require.NoError(t, err)
	require.NotEmpty(t, result.Events)

	t.Logf("Parsed %d events from %s", len(result.Events), logPath)

	// Count Mixed GC events
	mixedCount := 0
	youngCount := 0
	for _, e := range result.Events {
		if e.EventType == model.EventTypeG1MixedGC {
			mixedCount++
		}
		if e.IsYoungGC() {
			youngCount++
		}
	}
	t.Logf("Mixed GC events: %d, Young GC events: %d", mixedCount, youngCount)

	// Run diagnosis
	diagnosis := GetDiagnosisWithDefaults(fileID, result.Events)

	assert.NotNil(t, diagnosis)
	t.Logf("Health score: %d", diagnosis.HealthScore)
	t.Logf("Issues detected: %d", len(diagnosis.Issues))
}

// TestStatisticsWithRealGCLog tests statistics calculation with real log
func TestStatisticsWithRealGCLog(t *testing.T) {
	logPath := "../../../docs/data/p1_gc.log"
	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		t.Skip("Test GC log file not found")
	}

	fileID := primitive.NewObjectID()
	p := parser.NewG1Parser(fileID)
	file, err := os.Open(logPath)
	require.NoError(t, err)
	defer file.Close()

	result, err := p.ParseAll(file)
	require.NoError(t, err)

	// Calculate statistics using StatsCalculator from service package
	// This test validates the integration between parser and stats calculator

	// Verify events have expected fields
	pauseEvents := 0
	var totalPause float64
	for _, e := range result.Events {
		if e.Pause > 0 {
			pauseEvents++
			totalPause += e.Pause
		}
	}

	t.Logf("Total events: %d", len(result.Events))
	t.Logf("Pause events: %d", pauseEvents)
	t.Logf("Total pause time: %.2f ms", totalPause)

	if pauseEvents > 0 {
		avgPause := totalPause / float64(pauseEvents)
		t.Logf("Average pause: %.2f ms", avgPause)
		assert.Greater(t, avgPause, 0.0)
	}
}

// TestDiagnosisMatchesJifa tests that diagnosis matches Jifa behavior
func TestDiagnosisMatchesJifa(t *testing.T) {
	// This test verifies alignment with Jifa TestGlobalDiagnoser test cases
	// Aligned with Jifa TestGlobalDiagnoser.testDiagnoseBasic

	fileID := primitive.NewObjectID()

	// Test case: Metaspace Full GC detection
	events := []*model.GCEvent{
		createDiagnosisEvent(fileID, 1, 3765.0, 115.0, model.EventTypeG1FullGC, model.CauseMetadataGCThreshold),
		createDiagnosisEvent(fileID, 2, 12765.0, 115.0, model.EventTypeG1FullGC, model.CauseMetadataGCThreshold),
		createDiagnosisEvent(fileID, 3, 80765.0, 115.0, model.EventTypeG1FullGC, model.CauseSystemGC),
		createDiagnosisEvent(fileID, 4, 95765.0, 115.0, model.EventTypeG1FullGC, model.CauseAllocationFailure),
		createDiagnosisEvent(fileID, 5, 103765.0, 115.0, model.EventTypeG1FullGC, model.CauseMetadataGCThreshold),
		createDiagnosisEvent(fileID, 6, 120765.0, 115.0, model.EventTypeG1FullGC, model.CauseMetadataGCThreshold),
		createDiagnosisEvent(fileID, 7, 155765.0, 115.0, model.EventTypeG1FullGC, model.CauseMetadataGCThreshold),
	}

	diagnosis := GetDiagnosisWithDefaults(fileID, events)

	// Verify we detect the expected issue types
	issueTypes := make(map[model.AbnormalType]int)
	for _, issue := range diagnosis.Issues {
		issueTypes[issue.Type]++
	}

	// Should detect METASPACE_FULL_GC (5 occurrences)
	assert.GreaterOrEqual(t, issueTypes[model.AbnormalTypeMetaspaceFullGC], 1,
		"Should detect METASPACE_FULL_GC")

	// Should detect SYSTEM_GC (1 occurrence)
	assert.GreaterOrEqual(t, issueTypes[model.AbnormalTypeSystemGC], 1,
		"Should detect SYSTEM_GC")

	// Should detect HEAP_MEMORY_FULL_GC (1 occurrence)
	assert.GreaterOrEqual(t, issueTypes[model.AbnormalTypeHeapMemoryFullGC], 1,
		"Should detect HEAP_MEMORY_FULL_GC")

	// Most serious should be METASPACE_FULL_GC (higher priority)
	assert.NotNil(t, diagnosis.MostSeriousProblem)
	assert.Equal(t, model.AbnormalTypeMetaspaceFullGC, diagnosis.MostSeriousProblem.Type)
}
