package parser

import (
	"bytes"
		"os"
		"testing"
)

	// BenchmarkParseYoungGC benchmarks parsing a simple Young GC event
	func BenchmarkParseYoungGC(b *testing.B) {
		sampleLog := `[2025-03-12T17:42:50.015+0800][info][gc,start     ] GC(0) Pause Young (Normal) (G1 Evacuation Pause)
[2025-03-12T17:42:50.015+0800][info][gc,task     ] GC(0) Using 2 workers of 2 for evacuation
[2025-03-12T17:42:50.033+0800][info][gc,phases   ] GC(0)   Pre Evacuate Collection Set: 0ms
[2025-03-12T17:42:50.034+0800][info][gc,phases   ] GC(0)   Merge Heap Roots: 1ms
[2025-03-12T17:42:50.034+0800][info][gc,phases   ] GC(0)   Evacuate Collection Set: 17ms
[2025-03-12T17:42:50.034+0800][info][gc,phases   ] GC(0)   Post Evacuate Collection Set: 1ms
[2025-03-12T17:42:50.034+0800][info][gc,phases   ] GC(0)   Other: 0ms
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

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parser.ParseAll(bytes.NewBufferString(sampleLog))
	}
}

// BenchmarkParseRealGCLog benchmarks parsing a real GC log file
func BenchmarkParseRealGCLog(b *testing.B) {
	// Skip if test data doesn't exist
	testFile := "/home/ant/code/java/jifa/docs/data/p1_gc.log"
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		b.Skip("Test data file not found")
	}

	data, err := os.ReadFile(testFile)
	if err != nil {
		b.Fatalf("Failed to read test file: %v", err)
	}

	parser := NewG1Parser(newTestFileID())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parser.ParseAll(bytes.NewReader(data))
	}
}

// BenchmarkParseLine benchmarks parsing a single log line
func BenchmarkParseLine(b *testing.B) {
	sampleLines := []string{
		`[2025-03-12T17:42:50.015+0800][info][gc,start     ] GC(0) Pause Young (Normal) (G1 Evacuation Pause)`,
		`[2025-03-12T17:42:50.034+0800][info][gc          ] GC(0) Pause Young (Normal) (G1 Evacuation Pause) 147M->11M(2868M) 19.138ms`,
		`[2025-03-12T17:42:50.034+0800][info][gc,heap     ] GC(0) Eden regions: 71->0(66)`,
		`[2025-03-12T17:42:50.034+0800][info][gc,metaspace] GC(0) Metaspace: 7464K(7680K)->7464K(7680K)`,
		`[2025-03-12T17:42:50.034+0800][info][gc,cpu      ] GC(0) User=0.04s Sys=0.00s Real=0.02s`,
	}

	parser := NewG1Parser(newTestFileID())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, line := range sampleLines {
			parser.ParseLine(line)
		}
	}
}
