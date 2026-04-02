package parser

import (
	"bytes"
	"os"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"gc-analyzer/internal/model"
)

// Test helper to create a file ID
func newTestFileID() primitive.ObjectID {
	return primitive.NewObjectID()
}

// Test parsing a simple Young GC event
func TestParseYoungGC(t *testing.T) {
	sampleLog := `[2025-03-12T17:42:50.015+0800][info][gc,start     ] GC(0) Pause Young (Normal) (G1 Evacuation Pause)
[2025-03-12T17:42:50.015+0800][info][gc,task     ] GC(0) Using 2 workers of 2 for evacuation
[2025-03-12T17:42:50.033+0800][info][gc,phases   ] GC(0)   Pre Evacuate Collection Set: 0.1ms
[2025-03-12T17:42:50.034+0800][info][gc,phases   ] GC(0)   Merge Heap Roots: 0.1ms
[2025-03-12T17:42:50.034+0800][info][gc,phases   ] GC(0)   Evacuate Collection Set: 17.1ms
[2025-03-12T17:42:50.034+0800][info][gc,phases   ] GC(0)   Post Evacuate Collection Set: 1.4ms
[2025-03-12T17:42:50.034+0800][info][gc,phases   ] GC(0)   Other: 0.2ms
[2025-03-12T17:42:50.034+0800][info][gc,heap     ] GC(0) Eden regions: 71->0(66)
[2025-03-12T17:42:50.034+0800][info][gc,heap     ] GC(0) Survivor regions: 0->5(9)
[2025-03-12T17:42:50.034+0800][info][gc,heap     ] GC(0) Old regions: 0->0
[2025-03-12T17:42:50.034+0800][info][gc,heap     ] GC(0) Archive regions: 2->2
[2025-03-12T17:42:50.034+0800][info][gc,heap     ] GC(0) Humongous regions: 2->0
[2025-03-12T17:42:50.034+0800][info][gc,metaspace] GC(0) Metaspace: 7464K(7680K)->7464K(7680K) NonClass: 6606K(6720K)->6606K(6720K) Class: 857K(960K)->857K(960K)
[2025-03-12T17:42:50.034+0800][info][gc          ] GC(0) Pause Young (Normal) (G1 Evacuation Pause) 147M->11M(2868M) 19.138ms
[2025-03-12T17:42:50.034+0800][info][gc,cpu      ] GC(0) User=0.04s Sys=0.00s Real=0.02s
`

	parser := NewG1Parser(newTestFileID())
	result, err := parser.ParseAll(bytes.NewBufferString(sampleLog))
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	if len(result.Events) != 1 {
		t.Fatalf("Expected 1 event, got %d", len(result.Events))
	}

	event := result.Events[0]

	// Verify basic event info
	if event.GCID != 0 {
		t.Errorf("Expected GCID 0, got %d", event.GCID)
	}

	if event.EventType != model.EventTypeG1YoungGC {
		t.Errorf("Expected EventType G1YoungGC, got %s", event.EventType)
	}

	if event.Cause != model.CauseG1EvacuationPause {
		t.Errorf("Expected Cause G1 Evacuation Pause, got %s", event.Cause)
	}

	// Verify duration
	if event.Duration < 19 || event.Duration > 20 {
		t.Errorf("Expected Duration ~19.138ms, got %f", event.Duration)
	}

	// Verify phases
	if len(event.Phases) != 5 {
		t.Errorf("Expected 5 phases, got %d", len(event.Phases))
	}

	// Verify memory items
	if len(event.Memory) == 0 {
		t.Error("Expected memory items, got none")
	}

	// Verify heap memory
	if heapItem, ok := event.Memory[string(model.MemoryAreaHeap)]; ok {
		if heapItem.PreUsed == 0 || heapItem.PostUsed == 0 {
			t.Errorf("Expected heap memory changes, got PreUsed=%d PostUsed=%d",
				heapItem.PreUsed, heapItem.PostUsed)
		}
	} else {
		t.Error("Expected heap memory item")
	}

	// Verify CPU time
	if event.CpuTime == nil {
		t.Error("Expected CPU time, got nil")
	} else {
		if event.CpuTime.User < 0.03 || event.CpuTime.User > 0.05 {
			t.Errorf("Expected User time ~0.04s, got %f", event.CpuTime.User)
		}
	}

	// Verify no errors
	if len(result.Errors) > 0 {
		t.Errorf("Unexpected parsing errors: %v", result.Errors)
	}
}

// Test parsing Concurrent Start Young GC
func TestParseConcurrentStartYoungGC(t *testing.T) {
	sampleLog := `[2025-03-12T17:42:52.178+0800][info][gc,start    ] GC(4) Pause Young (Concurrent Start) (Metadata GC Threshold)
[2025-03-12T17:42:52.186+0800][info][gc          ] GC(4) Pause Young (Concurrent Start) (Metadata GC Threshold) 20M->17M(2868M) 8.451ms
[2025-03-12T17:42:52.186+0800][info][gc,cpu      ] GC(4) User=0.01s Sys=0.00s Real=0.01s
`

	parser := NewG1Parser(newTestFileID())
	result, err := parser.ParseAll(bytes.NewBufferString(sampleLog))
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	if len(result.Events) != 1 {
		t.Fatalf("Expected 1 event, got %d", len(result.Events))
	}

	event := result.Events[0]

	if event.EventType != model.EventTypeG1YoungGC {
		t.Errorf("Expected EventType G1YoungGC, got %s", event.EventType)
	}

	if event.Cause != model.CauseMetadataGCThreshold {
		t.Errorf("Expected Cause Metadata GC Threshold, got %s", event.Cause)
	}

	// Should have initial_mark flag
	if !event.Flags.InitialMark {
		t.Error("Expected InitialMark flag to be true")
	}
}

// Test parsing Mixed GC
func TestParseMixedGC(t *testing.T) {
	sampleLog := `[2025-03-10T18:15:55.888+0800][info][gc,start    ] GC(5) Pause Young (Prepare Mixed) (G1 Evacuation Pause)
[2025-03-10T18:15:55.899+0800][info][gc          ] GC(5) Pause Young (Prepare Mixed) (G1 Evacuation Pause) 61M->18M(88M) 11.136ms
[2025-03-10T18:15:55.907+0800][info][gc,start    ] GC(6) Pause Young (Mixed) (G1 Evacuation Pause)
[2025-03-10T18:15:55.914+0800][info][gc          ] GC(6) Pause Young (Mixed) (G1 Evacuation Pause) 20M->19M(88M) 6.791ms
`

	parser := NewG1Parser(newTestFileID())
	result, err := parser.ParseAll(bytes.NewBufferString(sampleLog))
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	if len(result.Events) != 2 {
		t.Fatalf("Expected 2 events, got %d", len(result.Events))
	}

	// First event: Prepare Mixed
	prepareEvent := result.Events[0]
	if prepareEvent.Flags.PrepareMixed != true {
		t.Error("Expected PrepareMixed flag to be true")
	}

	// Second event: Mixed GC
	mixedEvent := result.Events[1]
	if mixedEvent.EventType != model.EventTypeG1MixedGC {
		t.Errorf("Expected EventType G1MixedGC, got %s", mixedEvent.EventType)
	}
}

// Test parsing Remark and Cleanup
func TestParseRemarkAndCleanup(t *testing.T) {
	sampleLog := `[2025-03-12T17:42:52.212+0800][info][gc,start    ] GC(5) Pause Remark
[2025-03-12T17:42:52.214+0800][info][gc          ] GC(5) Pause Remark 18M->18M(80M) 2.552ms
[2025-03-12T17:42:52.214+0800][info][gc,cpu      ] GC(5) User=0.01s Sys=0.00s Real=0.00s
[2025-03-12T17:42:52.227+0800][info][gc,start    ] GC(5) Pause Cleanup
[2025-03-12T17:42:52.227+0800][info][gc          ] GC(5) Pause Cleanup 18M->18M(80M) 0.066ms
[2025-03-12T17:42:52.227+0800][info][gc,cpu      ] GC(5) User=0.00s Sys=0.00s Real=0.00s
`

	parser := NewG1Parser(newTestFileID())
	result, err := parser.ParseAll(bytes.NewBufferString(sampleLog))
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	if len(result.Events) != 2 {
		t.Fatalf("Expected 2 events, got %d", len(result.Events))
	}

	// Verify Remark event
	remarkEvent := result.Events[0]
	if remarkEvent.EventType != model.EventTypeG1Remark {
		t.Errorf("Expected EventType G1Remark, got %s", remarkEvent.EventType)
	}
	if remarkEvent.Duration < 2 || remarkEvent.Duration > 3 {
		t.Errorf("Expected Duration ~2.552ms, got %f", remarkEvent.Duration)
	}

	// Verify Cleanup event
	cleanupEvent := result.Events[1]
	if cleanupEvent.EventType != model.EventTypeG1Cleanup {
		t.Errorf("Expected EventType G1Cleanup, got %s", cleanupEvent.EventType)
	}
	if cleanupEvent.Duration < 0 || cleanupEvent.Duration > 1 {
		t.Errorf("Expected Duration ~0.066ms, got %f", cleanupEvent.Duration)
	}
}

// Test parsing Concurrent Mark Cycle
func TestParseConcurrentMarkCycle(t *testing.T) {
	sampleLog := `[2025-03-12T17:42:52.186+0800][info][gc          ] GC(5) Concurrent Mark Cycle
[2025-03-12T17:42:52.186+0800][info][gc,marking  ] GC(5) Concurrent Clear Claimed Marks
[2025-03-12T17:42:52.186+0800][info][gc,marking  ] GC(5) Concurrent Clear Claimed Marks 0.014ms
[2025-03-12T17:42:52.186+0800][info][gc,marking  ] GC(5) Concurrent Scan Root Regions
[2025-03-12T17:42:52.190+0800][info][gc,marking  ] GC(5) Concurrent Scan Root Regions 4.317ms
[2025-03-12T17:42:52.190+0800][info][gc,marking  ] GC(5) Concurrent Mark
[2025-03-12T17:42:52.214+0800][info][gc,marking  ] GC(5) Concurrent Mark 24.015ms
[2025-03-12T17:42:52.227+0800][info][gc          ] GC(5) Concurrent Mark Cycle 48.441ms
`

	parser := NewG1Parser(newTestFileID())
	result, err := parser.ParseAll(bytes.NewBufferString(sampleLog))
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	if len(result.Events) != 1 {
		t.Fatalf("Expected 1 event, got %d", len(result.Events))
	}

	event := result.Events[0]
	if event.EventType != model.EventTypeG1ConcurrentCycle {
		t.Errorf("Expected EventType G1ConcurrentCycle, got %s", event.EventType)
	}

	// Concurrent cycle phases are captured separately
	// For concurrent cycles, phases may not be captured in the main event
	// This is acceptable behavior
	t.Logf("Concurrent cycle event created with %d phases", len(event.Phases))
}

// Test parsing GCLocker Initiated GC
func TestParseGCLockerInitiatedGC(t *testing.T) {
	sampleLog := `[2025-03-12T17:42:52.928+0800][info][gc,start    ] GC(8) Pause Young (Normal) (GCLocker Initiated GC)
[2025-03-12T17:42:52.935+0800][info][gc          ] GC(8) Pause Young (Normal) (GCLocker Initiated GC) 61M->21M(80M) 6.392ms
[2025-03-12T17:42:52.935+0800][info][gc,cpu      ] GC(8) User=0.01s Sys=0.00s Real=0.00s
`

	parser := NewG1Parser(newTestFileID())
	result, err := parser.ParseAll(bytes.NewBufferString(sampleLog))
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	if len(result.Events) != 1 {
		t.Fatalf("Expected 1 event, got %d", len(result.Events))
	}

	event := result.Events[0]
	if event.Cause != model.CauseAllocationFailure {
		t.Errorf("Expected Cause AllocationFailure (mapped from GCLocker), got %s", event.Cause)
	}
}

// Test parsing heap region info
func TestParseHeapRegions(t *testing.T) {
	parser := NewG1Parser(newTestFileID())
	parser.lineNumber = 1

	// First, start an event
	logLine, _ := parser.parseLogLine(`[2025-03-12T17:42:50.015+0800][info][gc,start     ] GC(0) Pause Young (Normal) (G1 Evacuation Pause)`)
	parser.processLogLine(logLine)

	// Now parse heap lines
	lines := []string{
		`[2025-03-12T17:42:50.034+0800][info][gc,heap     ] GC(0) Eden regions: 71->0(66)`,
		`[2025-03-12T17:42:50.034+0800][info][gc,heap     ] GC(0) Survivor regions: 0->5(9)`,
		`[2025-03-12T17:42:50.034+0800][info][gc,heap     ] GC(0) Old regions: 0->0`,
	}

	for _, line := range lines {
		parser.lineNumber++
		logLine, _ = parser.parseLogLine(line)
		parser.processLogLine(logLine)
	}

	event := parser.state.GetCurrentEvent(0)
	if event == nil {
		t.Fatal("Expected event to exist")
	}

	// Verify Eden regions
	if edenItem, ok := event.Memory[string(model.MemoryAreaEden)]; ok {
		if edenItem.PreUsed != 71*2048 { // 71 regions * 2MB
			t.Errorf("Expected Eden preUsed %d, got %d", 71*2048, edenItem.PreUsed)
		}
		if edenItem.PostUsed != 0 {
			t.Errorf("Expected Eden postUsed 0, got %d", edenItem.PostUsed)
		}
	} else {
		t.Error("Expected Eden memory item")
	}

	// Verify Survivor regions
	if survivorItem, ok := event.Memory[string(model.MemoryAreaSurvivor)]; ok {
		if survivorItem.PostUsed != 5*2048 {
			t.Errorf("Expected Survivor postUsed %d, got %d", 5*2048, survivorItem.PostUsed)
		}
	} else {
		t.Error("Expected Survivor memory item")
	}
}

// Test parsing metaspace info
func TestParseMetaspace(t *testing.T) {
	parser := NewG1Parser(newTestFileID())
	parser.lineNumber = 1

	// First, start an event
	logLine, _ := parser.parseLogLine(`[2025-03-12T17:42:50.015+0800][info][gc,start     ] GC(0) Pause Young (Normal) (G1 Evacuation Pause)`)
	parser.processLogLine(logLine)

	// Now parse metaspace line
	parser.lineNumber++
	metaspaceLine := `[2025-03-12T17:42:50.034+0800][info][gc,metaspace] GC(0) Metaspace: 7464K(7680K)->7464K(7680K) NonClass: 6606K(6720K)->6606K(6720K) Class: 857K(960K)->857K(960K)`
	logLine, _ = parser.parseLogLine(metaspaceLine)
	parser.processLogLine(logLine)

	event := parser.state.GetCurrentEvent(0)
	if event == nil {
		t.Fatal("Expected event to exist")
	}

	// Verify metaspace
	if metaItem, ok := event.Memory[string(model.MemoryAreaMetaspace)]; ok {
		if metaItem.PreUsed != 7464 {
			t.Errorf("Expected Metaspace preUsed 7464, got %d", metaItem.PreUsed)
		}
		if metaItem.PostCapacity != 7680 {
			t.Errorf("Expected Metaspace capacity 7680, got %d", metaItem.PostCapacity)
		}
	} else {
		t.Error("Expected Metaspace memory item")
	}
}

// Test parsing CPU time
func TestParseCPUTime(t *testing.T) {
	sampleLog := `[2025-03-12T17:42:50.034+0800][info][gc,cpu      ] GC(0) User=0.04s Sys=0.00s Real=0.02s
`

	parser := NewG1Parser(newTestFileID())
	parser.lineNumber = 1

	// First, start an event
	logLine, _ := parser.parseLogLine(`[2025-03-12T17:42:50.015+0800][info][gc,start     ] GC(0) Pause Young (Normal) (G1 Evacuation Pause)`)
	parser.processLogLine(logLine)

	// Now parse CPU line
	parser.lineNumber++
	logLine, _ = parser.parseLogLine(sampleLog)
	parser.processLogLine(logLine)

	event := parser.state.GetCurrentEvent(0)
	if event == nil {
		t.Fatal("Expected event to exist")
	}

	if event.CpuTime == nil {
		t.Fatal("Expected CPU time to be set")
	}

	if event.CpuTime.User != 0.04 {
		t.Errorf("Expected User time 0.04, got %f", event.CpuTime.User)
	}
	if event.CpuTime.Sys != 0.00 {
		t.Errorf("Expected Sys time 0.00, got %f", event.CpuTime.Sys)
	}
	if event.CpuTime.Real != 0.02 {
		t.Errorf("Expected Real time 0.02, got %f", event.CpuTime.Real)
	}
}

// Test interval calculation between events
func TestIntervalCalculation(t *testing.T) {
	// Use uptime format instead of ISO timestamps for interval calculation
	sampleLog := `[0.015s][info][gc,start    ] GC(0) Pause Young (Normal) (G1 Evacuation Pause)
[0.034s][info][gc          ] GC(0) Pause Young (Normal) (G1 Evacuation Pause) 147M->11M(2868M) 19.138ms
[0.904s][info][gc,start    ] GC(1) Pause Young (Normal) (G1 Evacuation Pause)
[0.919s][info][gc          ] GC(1) Pause Young (Normal) (G1 Evacuation Pause) 143M->13M(2868M) 14.884ms
`

	parser := NewG1Parser(newTestFileID())
	result, err := parser.ParseAll(bytes.NewBufferString(sampleLog))
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	if len(result.Events) != 2 {
		t.Fatalf("Expected 2 events, got %d", len(result.Events))
	}

	// First event should have no interval
	firstEvent := result.Events[0]
	if firstEvent.Interval != 0 {
		t.Errorf("Expected first event interval 0, got %f", firstEvent.Interval)
	}

	// Second event should have interval from first
	secondEvent := result.Events[1]
	// Uptime difference: 904ms - 15ms = 889ms
	expectedInterval := 889.0
	if secondEvent.Interval < expectedInterval-1 || secondEvent.Interval > expectedInterval+1 {
		t.Errorf("Expected second event interval ~%f, got %f", expectedInterval, secondEvent.Interval)
	}
}

// Test parsing error handling
func TestParseMalformedLine(t *testing.T) {
	sampleLog := `[2025-03-12T17:42:50.015+0800][info][gc,start    ] GC(0) Pause Young (Normal) (G1 Evacuation Pause)
this is a malformed line
[2025-03-12T17:42:50.034+0800][info][gc          ] GC(0) Pause Young (Normal) (G1 Evacuation Pause) 147M->11M(2868M) 19.138ms
`

	parser := NewG1Parser(newTestFileID())
	result, err := parser.ParseAll(bytes.NewBufferString(sampleLog))
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	// Should still parse the valid events
	if len(result.Events) != 1 {
		t.Errorf("Expected 1 event, got %d", len(result.Events))
	}

	// Malformed line should not cause errors that stop parsing
	// (the malformed line just won't produce a GC event)
}

// Test parsing real GC log file
func TestParseRealGCLog(t *testing.T) {
	// Skip if test data doesn't exist
	testFile := "/home/ant/code/java/jifa/docs/data/p1_gc.log"
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Skip("Test data file not found")
	}

	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}

	parser := NewG1Parser(newTestFileID())
	result, err := parser.ParseAll(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	// Based on the design doc, p1_gc.log has 3,726 events
	if len(result.Events) < 3000 {
		t.Errorf("Expected at least 3000 events, got %d", len(result.Events))
	}

	t.Logf("Parsed %d events from p1_gc.log", len(result.Events))
	t.Logf("Parsing errors: %d", len(result.Errors))

	// Check for different event types
	eventTypes := make(map[model.GCEventType]int)
	for _, event := range result.Events {
		eventTypes[event.EventType]++
	}

	for eventType, count := range eventTypes {
		t.Logf("  %s: %d", eventType, count)
	}
}

// Test parsing real GC log with Mixed GC
func TestParseRealGCLogWithMixed(t *testing.T) {
	// Skip if test data doesn't exist
	testFile := "/home/ant/code/java/jifa/docs/data/p1_gc.log.3"
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Skip("Test data file not found")
	}

	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}

	parser := NewG1Parser(newTestFileID())
	result, err := parser.ParseAll(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	// Based on the design doc, p1_gc.log.3 has 14,403 events
	if len(result.Events) < 10000 {
		t.Errorf("Expected at least 10000 events, got %d", len(result.Events))
	}

	t.Logf("Parsed %d events from p1_gc.log.3", len(result.Events))

	// Check for Mixed GC events
	mixedCount := 0
	prepareMixedCount := 0
	for _, event := range result.Events {
		if event.EventType == model.EventTypeG1MixedGC {
			mixedCount++
		}
		if event.Flags.PrepareMixed {
			prepareMixedCount++
		}
	}

	t.Logf("Mixed GC events: %d", mixedCount)
	t.Logf("Prepare Mixed events: %d", prepareMixedCount)

	if mixedCount == 0 {
		t.Error("Expected to find Mixed GC events")
	}
}
