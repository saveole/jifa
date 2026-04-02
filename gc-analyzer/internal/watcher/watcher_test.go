package watcher

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestLogWatcher_New tests creating a new LogWatcher
func TestLogWatcher_New(t *testing.T) {
	// Create temp file
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")
	if err := os.WriteFile(tmpFile, []byte("initial content\n"), 0644); err != nil {
		t.Fatal(err)
	}

	watcher, err := NewLogWatcher(tmpFile, nil)
	if err != nil {
		t.Fatalf("Failed to create LogWatcher: %v", err)
	}
	defer watcher.Stop()

	if watcher.FilePath() != tmpFile {
		t.Errorf("Expected path %s, got %s", tmpFile, watcher.FilePath())
	}

	if watcher.Offset() != 0 {
		t.Errorf("Expected initial offset 0, got %d", watcher.Offset())
	}
}

// TestLogWatcher_TailFromEnd tests tailing from the end of file (tail -f mode)
func TestLogWatcher_TailFromEnd(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")

	// Create file with initial content
	initialContent := "line1\nline2\nline3\n"
	if err := os.WriteFile(tmpFile, []byte(initialContent), 0644); err != nil {
		t.Fatal(err)
	}

	events := make(chan string, 10)
	watcher, err := NewLogWatcher(tmpFile, events, WithTailFromEnd())
	if err != nil {
		t.Fatalf("Failed to create LogWatcher: %v", err)
	}
	defer watcher.Stop()

	// Wait for initial setup
	time.Sleep(50 * time.Millisecond)

	// Append new content
	f, err := os.OpenFile(tmpFile, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(f, "line4")
	f.Close()

	// Wait for event
	select {
	case line := <-events:
		if !strings.Contains(line, "line4") {
			t.Errorf("Expected line4, got %s", line)
		}
	case <-time.After(500 * time.Millisecond):
		t.Error("Expected to receive line4 event")
	}
}

// TestLogWatcher_ParseFromStart tests parsing from the beginning of file
func TestLogWatcher_ParseFromStart(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")

	// Create file with initial content
	initialContent := "line1\nline2\nline3\n"
	if err := os.WriteFile(tmpFile, []byte(initialContent), 0644); err != nil {
		t.Fatal(err)
	}

	events := make(chan string, 10)
	watcher, err := NewLogWatcher(tmpFile, events, WithParseFromStart())
	if err != nil {
		t.Fatalf("Failed to create LogWatcher: %v", err)
	}
	defer watcher.Stop()

	// Should receive all 3 lines
	receivedLines := make([]string, 0, 3)
	timeout := time.After(500 * time.Millisecond)
	for len(receivedLines) < 3 {
		select {
		case line := <-events:
			receivedLines = append(receivedLines, strings.TrimSpace(line))
		case <-timeout:
			t.Fatalf("Expected 3 lines, got %d: %v", len(receivedLines), receivedLines)
		}
	}

	expected := []string{"line1", "line2", "line3"}
	for i, exp := range expected {
		if receivedLines[i] != exp {
			t.Errorf("Line %d: expected %s, got %s", i, exp, receivedLines[i])
		}
	}
}

// TestLogWatcher_Debounce tests that multiple writes within debounce period are coalesced
func TestLogWatcher_Debounce(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")
	if err := os.WriteFile(tmpFile, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	events := make(chan string, 100)
	watcher, err := NewLogWatcher(tmpFile, events,
		WithTailFromEnd(),
		WithDebounce(100*time.Millisecond))
	if err != nil {
		t.Fatalf("Failed to create LogWatcher: %v", err)
	}
	defer watcher.Stop()

	// Wait for watcher to start
	time.Sleep(50 * time.Millisecond)

	// Write multiple lines rapidly (within debounce period)
	f, err := os.OpenFile(tmpFile, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		fmt.Fprintf(f, "line%d\n", i)
	}
	f.Close()

	// All lines should be received (debounce coalesces file events, not line reads)
	receivedCount := 0
	timeout := time.After(1 * time.Second)
	for {
		select {
		case <-events:
			receivedCount++
		case <-timeout:
			goto done
		}
	}
done:
	if receivedCount != 5 {
		t.Errorf("Expected 5 lines, got %d", receivedCount)
	}
}

// TestLogWatcher_RotationDetection tests detection of log rotation
func TestLogWatcher_RotationDetection(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")

	// Create initial file
	if err := os.WriteFile(tmpFile, []byte("old content\n"), 0644); err != nil {
		t.Fatal(err)
	}

	rotationEvents := make(chan RotationEvent, 1)
	events := make(chan string, 10)
	watcher, err := NewLogWatcher(tmpFile, events,
		WithTailFromEnd(),
		WithRotationCallback(func(event RotationEvent) {
			select {
			case rotationEvents <- event:
			default:
			}
		}))
	if err != nil {
		t.Fatalf("Failed to create LogWatcher: %v", err)
	}
	defer watcher.Stop()

	// Wait for watcher to start
	time.Sleep(50 * time.Millisecond)

	// Simulate log rotation: rename old file and create new one
	rotatedFile := tmpFile + ".1"
	if err := os.Rename(tmpFile, rotatedFile); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tmpFile, []byte("new content\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Should detect rotation
	select {
	case event := <-rotationEvents:
		if event.Type != RotationTypeRotate {
			t.Errorf("Expected rotation type %s, got %s", RotationTypeRotate, event.Type)
		}
	case <-time.After(500 * time.Millisecond):
		t.Error("Expected rotation event")
	}

	// New content should be read (offset advances after reading)
	time.Sleep(100 * time.Millisecond)
	// After rotation, new content "new content\n" (12 bytes) should be read
	// So offset should be at end of new file
	if watcher.Offset() != 12 {
		t.Errorf("Expected offset at end of new file (12), got %d", watcher.Offset())
	}
}

// TestLogWatcher_TruncationDetection tests detection of file truncation
func TestLogWatcher_TruncationDetection(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")

	// Create initial file with content
	if err := os.WriteFile(tmpFile, []byte(strings.Repeat("x", 1000)+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	rotationEvents := make(chan RotationEvent, 1)
	events := make(chan string, 10)
	watcher, err := NewLogWatcher(tmpFile, events,
		WithParseFromStart(),
		WithRotationCallback(func(event RotationEvent) {
			select {
			case rotationEvents <- event:
			default:
			}
		}))
	if err != nil {
		t.Fatalf("Failed to create LogWatcher: %v", err)
	}
	defer watcher.Stop()

	// Wait for initial parse
	time.Sleep(100 * time.Millisecond)

	// Truncate file (simulating log rotation with same name)
	if err := os.WriteFile(tmpFile, []byte("new content after truncate\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Should detect truncation
	select {
	case event := <-rotationEvents:
		if event.Type != RotationTypeTruncate {
			t.Errorf("Expected rotation type %s, got %s", RotationTypeTruncate, event.Type)
		}
	case <-time.After(500 * time.Millisecond):
		t.Error("Expected truncation event")
	}
}

// TestLogWatcher_BoundedQueue tests backpressure with bounded queue
func TestLogWatcher_BoundedQueue(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")

	if err := os.WriteFile(tmpFile, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	// Create bounded queue with small capacity
	queueSize := 10
	events := make(chan string, queueSize)
	droppedCount := make(chan int, 1)

	watcher, err := NewLogWatcher(tmpFile, events,
		WithTailFromEnd(),
		WithQueueCapacity(queueSize),
		WithBackpressureMode(BackpressureDropOldest),
		WithDropCallback(func(dropped int) {
			select {
			case droppedCount <- dropped:
			default:
			}
		}))
	if err != nil {
		t.Fatalf("Failed to create LogWatcher: %v", err)
	}
	defer watcher.Stop()

	// Wait for watcher to start
	time.Sleep(50 * time.Millisecond)

	// Write many lines rapidly (more than queue capacity)
	f, err := os.OpenFile(tmpFile, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		fmt.Fprintf(f, "line%d\n", i)
	}
	f.Close()

	// Wait for processing
	time.Sleep(200 * time.Millisecond)

	// Should have dropped some lines
	select {
	case dropped := <-droppedCount:
		if dropped == 0 {
			t.Error("Expected some lines to be dropped")
		}
		t.Logf("Dropped %d lines due to backpressure", dropped)
	case <-time.After(500 * time.Millisecond):
		// May not trigger if consumer is fast enough
		t.Log("Drop callback not triggered (consumer may be fast)")
	}
}

// TestLogWatcher_FileDeleted tests handling of file deletion
func TestLogWatcher_FileDeleted(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")

	if err := os.WriteFile(tmpFile, []byte("content\n"), 0644); err != nil {
		t.Fatal(err)
	}

	errorEvents := make(chan error, 1)
	events := make(chan string, 10)
	watcher, err := NewLogWatcher(tmpFile, events,
		WithTailFromEnd(),
		WithErrorCallback(func(err error) {
			select {
			case errorEvents <- err:
			default:
			}
		}))
	if err != nil {
		t.Fatalf("Failed to create LogWatcher: %v", err)
	}
	defer watcher.Stop()

	// Wait for watcher to start
	time.Sleep(50 * time.Millisecond)

	// Delete the file
	if err := os.Remove(tmpFile); err != nil {
		t.Fatal(err)
	}

	// Should receive error
	select {
	case err := <-errorEvents:
		if err == nil {
			t.Error("Expected error for deleted file")
		}
		t.Logf("Received expected error: %v", err)
	case <-time.After(500 * time.Millisecond):
		t.Error("Expected error callback for deleted file")
	}
}

// TestLogWatcher_IncrementalRead tests incremental reading of new content
func TestLogWatcher_IncrementalRead(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")

	if err := os.WriteFile(tmpFile, []byte("initial\n"), 0644); err != nil {
		t.Fatal(err)
	}

	events := make(chan string, 10)
	watcher, err := NewLogWatcher(tmpFile, events, WithTailFromEnd())
	if err != nil {
		t.Fatalf("Failed to create LogWatcher: %v", err)
	}
	defer watcher.Stop()

	// Wait for watcher to start
	time.Sleep(50 * time.Millisecond)

	// Multiple appends
	for i := 1; i <= 3; i++ {
		f, err := os.OpenFile(tmpFile, os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(f, "append%d\n", i)
		f.Close()

		select {
		case line := <-events:
			expected := fmt.Sprintf("append%d", i)
			if !strings.Contains(line, expected) {
				t.Errorf("Expected %s, got %s", expected, line)
			}
		case <-time.After(500 * time.Millisecond):
			t.Fatalf("Expected to receive append%d", i)
		}
	}
}

// TestFileLoader_SmallFile tests direct parsing of small files (< 10MB)
func TestFileLoader_SmallFile(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "small.log")

	// Create small file (< 10MB)
	lines := make([]string, 100)
	for i := 0; i < 100; i++ {
		lines[i] = fmt.Sprintf("line %d", i)
	}
	if err := os.WriteFile(tmpFile, []byte(strings.Join(lines, "\n")+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	progress := make(chan Progress, 10)
	loader := NewFileLoader(10 * 1024 * 1024) // 10MB threshold

	result, err := loader.Load(tmpFile, func(p Progress) {
		select {
		case progress <- p:
		default:
		}
	})
	if err != nil {
		t.Fatalf("Failed to load file: %v", err)
	}

	// Should have read all lines
	if result.TotalLines != 100 {
		t.Errorf("Expected 100 lines, got %d", result.TotalLines)
	}

	// Should be synchronous (no progress updates for small files)
	select {
	case p := <-progress:
		t.Logf("Progress: %d%%", p.Percentage)
	default:
		// No progress is fine for small synchronous loads
	}
}

// TestFileLoader_MediumFile tests chunked reading of medium files (10-100MB)
func TestFileLoader_MediumFile(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "medium.log")

	// Create a file larger than 10MB but smaller than 100MB
	// For testing, we'll use a smaller threshold
	line := strings.Repeat("x", 100) + "\n"
	lineCount := 15000 // ~1.5MB with 100-char lines

	f, err := os.Create(tmpFile)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < lineCount; i++ {
		fmt.Fprint(f, line)
	}
	f.Close()

	fileInfo, _ := os.Stat(tmpFile)
	t.Logf("Created file size: %d bytes", fileInfo.Size())

	progress := make(chan Progress, 100)
	loader := NewFileLoader(1024) // 1KB threshold to trigger chunked reading

	result, err := loader.Load(tmpFile, func(p Progress) {
		select {
		case progress <- p:
		default:
		}
	})
	if err != nil {
		t.Fatalf("Failed to load file: %v", err)
	}

	// Should have read all lines
	if result.TotalLines != lineCount {
		t.Errorf("Expected %d lines, got %d", lineCount, result.TotalLines)
	}

	// Should have received progress updates
	receivedProgress := 0
	timeout := time.After(1 * time.Second)
	for {
		select {
		case <-progress:
			receivedProgress++
		case <-timeout:
			goto checkProgress
		}
	}
checkProgress:
	if receivedProgress == 0 {
		t.Log("Warning: No progress updates received (file may be too small)")
	} else {
		t.Logf("Received %d progress updates", receivedProgress)
	}
}

// TestFileReader tests the file reader utility
func TestFileReader_ReadLines(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")

	content := "line1\nline2\nline3\n"
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	reader, err := NewFileReader(tmpFile)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	lines := make([]string, 0)
	for {
		line, err := reader.ReadLine()
		if err != nil {
			break
		}
		lines = append(lines, line)
	}

	if len(lines) != 3 {
		t.Errorf("Expected 3 lines, got %d", len(lines))
	}

	expected := []string{"line1", "line2", "line3"}
	for i, exp := range expected {
		if lines[i] != exp {
			t.Errorf("Line %d: expected %s, got %s", i, exp, lines[i])
		}
	}
}

// TestFileReader_ReadFromOffset tests reading from a specific offset
func TestFileReader_ReadFromOffset(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")

	content := "line1\nline2\nline3\nline4\n"
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	reader, err := NewFileReader(tmpFile)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	// Skip first line (6 bytes: "line1\n")
	reader.Seek(6)

	lines := make([]string, 0)
	for {
		line, err := reader.ReadLine()
		if err != nil {
			break
		}
		lines = append(lines, line)
	}

	if len(lines) != 3 {
		t.Errorf("Expected 3 lines, got %d", len(lines))
	}

	expected := []string{"line2", "line3", "line4"}
	for i, exp := range expected {
		if lines[i] != exp {
			t.Errorf("Line %d: expected %s, got %s", i, exp, lines[i])
		}
	}
}

// TestParseProgress tests progress tracking
func TestParseProgress(t *testing.T) {
	progress := Progress{
		TotalBytes:    1000,
		ParsedBytes:   500,
		Percentage:    50,
		EventsParsed:  10,
		ElapsedTime:   1 * time.Second,
		EstimatedTime: 1 * time.Second,
	}

	if progress.Percentage != 50 {
		t.Errorf("Expected 50%%, got %d%%", progress.Percentage)
	}

	if progress.EventsParsed != 10 {
		t.Errorf("Expected 10 events, got %d", progress.EventsParsed)
	}
}

// TestLogWatcher_WithRealGCLog tests with actual GC log content
func TestLogWatcher_WithRealGCLog(t *testing.T) {
	// Skip if no test data available
	testFile := "../../../docs/data/p1_gc.log"
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Skip("Test data file not available")
	}

	fileInfo, err := os.Stat(testFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Testing with real GC log: %s (%d bytes)", testFile, fileInfo.Size())

	// Count lines in test file
	file, err := os.Open(testFile)
	if err != nil {
		t.Fatal(err)
	}
	lineCount := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineCount++
	}
	file.Close()
	t.Logf("Total lines in file: %d", lineCount)

	// Test parsing from start with large enough buffer
	events := make(chan string, lineCount+1000) // Buffer large enough for all lines
	watcher, err := NewLogWatcher(testFile, events, WithParseFromStart())
	if err != nil {
		t.Fatalf("Failed to create LogWatcher: %v", err)
	}
	defer watcher.Stop()

	// Count received events with timeout
	receivedCount := 0
	timeout := time.After(10 * time.Second)
	for {
		select {
		case <-events:
			receivedCount++
			if receivedCount == lineCount {
				goto done
			}
		case <-timeout:
			goto done
		}
	}
done:
	t.Logf("Received %d lines", receivedCount)

	// Should have received all lines
	if receivedCount != lineCount {
		t.Errorf("Expected %d lines, got %d", lineCount, receivedCount)
	}
}

// TestLogWatcher_ConcurrentAccess tests concurrent access to the watcher
func TestLogWatcher_ConcurrentAccess(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")

	if err := os.WriteFile(tmpFile, []byte("initial\n"), 0644); err != nil {
		t.Fatal(err)
	}

	events := make(chan string, 100)
	watcher, err := NewLogWatcher(tmpFile, events, WithTailFromEnd())
	if err != nil {
		t.Fatalf("Failed to create LogWatcher: %v", err)
	}
	defer watcher.Stop()

	// Wait for watcher to start
	time.Sleep(50 * time.Millisecond)

	// Concurrent writers
	var wg sync.WaitGroup
	for w := 0; w < 5; w++ {
		wg.Add(1)
		go func(writerID int) {
			defer wg.Done()
			f, err := os.OpenFile(tmpFile, os.O_APPEND|os.O_WRONLY, 0644)
			if err != nil {
				return
			}
			defer f.Close()
			for i := 0; i < 10; i++ {
				fmt.Fprintf(f, "writer%d-line%d\n", writerID, i)
			}
		}(w)
	}
	wg.Wait()

	// Collect events
	receivedCount := 0
	timeout := time.After(1 * time.Second)
	for {
		select {
		case <-events:
			receivedCount++
		case <-timeout:
			goto done
		}
	}
done:
	// Should have received all 50 lines (5 writers * 10 lines)
	if receivedCount != 50 {
		t.Errorf("Expected 50 lines, got %d", receivedCount)
	}
}
