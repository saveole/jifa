package watcher

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// RotationType indicates the type of file rotation detected
type RotationType string

const (
	RotationTypeRotate   RotationType = "rotate"   // File was renamed and new file created
	RotationTypeTruncate RotationType = "truncate" // File was truncated
	RotationTypeCreate   RotationType = "create"   // File was created
)

// RotationEvent represents a file rotation event
type RotationEvent struct {
	Type     RotationType
	OldSize  int64
	NewSize  int64
	OldInode uint64 // Optional: for platforms that support inode detection
}

// BackpressureMode defines how to handle queue overflow
type BackpressureMode int

const (
	BackpressureBlock     BackpressureMode = iota // Block producer when queue is full
	BackpressureDropOldest                         // Drop oldest messages when queue is full
	BackpressureDropNewest                         // Drop newest messages when queue is full
)

// Progress represents parsing progress
type Progress struct {
	TotalBytes    int64
	ParsedBytes   int64
	Percentage    int
	EventsParsed  int
	ElapsedTime   time.Duration
	EstimatedTime time.Duration
}

// LoadResult represents the result of loading a file
type LoadResult struct {
	TotalLines int
	TotalBytes int64
	Duration   time.Duration
}

// WatcherOption is a functional option for configuring LogWatcher
type WatcherOption func(*LogWatcher)

// WithTailFromEnd configures the watcher to start from the end of file (tail -f mode)
func WithTailFromEnd() WatcherOption {
	return func(w *LogWatcher) {
		w.tailFromEnd = true
	}
}

// WithParseFromStart configures the watcher to parse existing content from the start
func WithParseFromStart() WatcherOption {
	return func(w *LogWatcher) {
		w.tailFromEnd = false
		w.parseFromStart = true
	}
}

// WithDebounce configures the debounce delay for file events
func WithDebounce(delay time.Duration) WatcherOption {
	return func(w *LogWatcher) {
		w.debounceDelay = delay
	}
}

// WithQueueCapacity configures the bounded queue capacity
func WithQueueCapacity(capacity int) WatcherOption {
	return func(w *LogWatcher) {
		w.queueCapacity = capacity
	}
}

// WithBackpressureMode configures the backpressure handling mode
func WithBackpressureMode(mode BackpressureMode) WatcherOption {
	return func(w *LogWatcher) {
		w.backpressureMode = mode
	}
}

// WithRotationCallback sets the callback for rotation events
func WithRotationCallback(callback func(RotationEvent)) WatcherOption {
	return func(w *LogWatcher) {
		w.rotationCallback = callback
	}
}

// WithErrorCallback sets the callback for error events
func WithErrorCallback(callback func(error)) WatcherOption {
	return func(w *LogWatcher) {
		w.errorCallback = callback
	}
}

// WithDropCallback sets the callback for dropped events (backpressure)
func WithDropCallback(callback func(dropped int)) WatcherOption {
	return func(w *LogWatcher) {
		w.dropCallback = callback
	}
}

// LogWatcher monitors a log file for changes and emits new lines
type LogWatcher struct {
	filePath     string
	events       chan string
	offset       int64
	fileSize     int64
	fileModTime  time.Time

	// Configuration options
	tailFromEnd     bool
	parseFromStart  bool
	debounceDelay   time.Duration
	queueCapacity   int
	backpressureMode BackpressureMode

	// Callbacks
	rotationCallback func(RotationEvent)
	errorCallback    func(error)
	dropCallback     func(dropped int)

	// Internal state
	watcher     *fsnotify.Watcher
	debounceTimer *time.Timer
	debounceMu    sync.Mutex
	running       bool
	runningMu     sync.RWMutex
	wg            sync.WaitGroup
	stopCh        chan struct{}

	// Queue management
	pendingLines []string
	pendingMu    sync.Mutex
	droppedCount int
}

// NewLogWatcher creates a new LogWatcher for the specified file
func NewLogWatcher(filePath string, events chan string, opts ...WatcherOption) (*LogWatcher, error) {
	// Get initial file info
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	w := &LogWatcher{
		filePath:        filePath,
		events:          events,
		offset:          0,
		fileSize:        info.Size(),
		fileModTime:     info.ModTime(),
		tailFromEnd:     false,
		parseFromStart:  false,
		debounceDelay:   100 * time.Millisecond,
		queueCapacity:   10000,
		backpressureMode: BackpressureBlock,
		stopCh:          make(chan struct{}),
		pendingLines:    make([]string, 0),
	}

	// Apply options
	for _, opt := range opts {
		opt(w)
	}

	// Create fsnotify watcher
	fswatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create fsnotify watcher: %w", err)
	}
	w.watcher = fswatcher

	// Start watching the file's directory (for rename detection)
	dir := filepath.Dir(filePath)
	if err := w.watcher.Add(dir); err != nil {
		w.watcher.Close()
		return nil, fmt.Errorf("failed to watch directory: %w", err)
	}

	// Initial parse if requested
	if w.parseFromStart {
		if err := w.parseExistingContent(); err != nil {
			w.watcher.Close()
			return nil, fmt.Errorf("failed to parse existing content: %w", err)
		}
	} else if w.tailFromEnd {
		// Set offset to end of file
		w.offset = w.fileSize
	}

	// Start the watch loop
	w.running = true
	w.wg.Add(1)
	go w.watchLoop()

	return w, nil
}

// FilePath returns the path of the watched file
func (w *LogWatcher) FilePath() string {
	return w.filePath
}

// Offset returns the current read offset
func (w *LogWatcher) Offset() int64 {
	w.runningMu.RLock()
	defer w.runningMu.RUnlock()
	return w.offset
}

// Stop stops the watcher
func (w *LogWatcher) Stop() {
	w.runningMu.Lock()
	w.running = false
	w.runningMu.Unlock()

	close(w.stopCh)
	w.watcher.Close()
	w.wg.Wait()

	// Flush any pending lines
	w.flushPending()
}

// watchLoop is the main event loop for file watching
func (w *LogWatcher) watchLoop() {
	defer w.wg.Done()

	for {
		select {
		case <-w.stopCh:
			return
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			w.handleFsEvent(event)
		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			if w.errorCallback != nil {
				w.errorCallback(err)
			}
		}
	}
}

// handleFsEvent handles filesystem events with debouncing
func (w *LogWatcher) handleFsEvent(event fsnotify.Event) {
	// Check if event is for our file
	if filepath.Base(event.Name) != filepath.Base(w.filePath) {
		return
	}

	// Handle remove/delete events
	if event.Op&fsnotify.Remove == fsnotify.Remove {
		w.handleRemove()
		return
	}

	// Handle rotation (rename) separately
	if event.Op&fsnotify.Rename == fsnotify.Rename {
		w.handleRotation()
		return
	}

	// Handle write events with debounce
	if event.Op&fsnotify.Write == fsnotify.Write {
		w.debouncedRead()
	}

	// Handle create events (file recreated after rotation)
	if event.Op&fsnotify.Create == fsnotify.Create {
		w.handleCreate()
	}
}

// debouncedRead reads new content with debouncing
func (w *LogWatcher) debouncedRead() {
	w.debounceMu.Lock()
	defer w.debounceMu.Unlock()

	if w.debounceTimer != nil {
		w.debounceTimer.Stop()
	}

	w.debounceTimer = time.AfterFunc(w.debounceDelay, func() {
		w.readNewContent()
	})
}

// readNewContent reads new content from the current offset
func (w *LogWatcher) readNewContent() {
	w.runningMu.RLock()
	if !w.running {
		w.runningMu.RUnlock()
		return
	}
	w.runningMu.RUnlock()

	// Check for truncation
	info, err := os.Stat(w.filePath)
	if err != nil {
		if w.errorCallback != nil {
			w.errorCallback(err)
		}
		return
	}

	// Detect truncation
	if info.Size() < w.offset {
		if w.rotationCallback != nil {
			w.rotationCallback(RotationEvent{
				Type:    RotationTypeTruncate,
				OldSize: w.fileSize,
				NewSize: info.Size(),
			})
		}
		w.offset = 0
	}

	w.fileSize = info.Size()
	w.fileModTime = info.ModTime()

	// Nothing new to read
	if info.Size() <= w.offset {
		return
	}

	// Read new content
	file, err := os.Open(w.filePath)
	if err != nil {
		if w.errorCallback != nil {
			w.errorCallback(err)
		}
		return
	}
	defer file.Close()

	// Seek to current offset
	if _, err := file.Seek(w.offset, io.SeekStart); err != nil {
		if w.errorCallback != nil {
			w.errorCallback(err)
		}
		return
	}

	// Read lines
	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		w.emitLine(line)
	}

	if err := scanner.Err(); err != nil {
		if w.errorCallback != nil {
			w.errorCallback(err)
		}
	}

	// Update offset
	newOffset, err := file.Seek(0, io.SeekCurrent)
	if err == nil {
		w.runningMu.Lock()
		w.offset = newOffset
		w.runningMu.Unlock()
	}
}

// emitLine emits a line to the events channel with backpressure handling
func (w *LogWatcher) emitLine(line string) {
	if w.events == nil {
		return
	}

	switch w.backpressureMode {
	case BackpressureBlock:
		select {
		case w.events <- line:
		case <-w.stopCh:
		}

	case BackpressureDropOldest:
		select {
		case w.events <- line:
		default:
			// Queue is full, drop oldest
			w.pendingMu.Lock()
			w.droppedCount++
			dropped := w.droppedCount
			w.pendingMu.Unlock()

			if w.dropCallback != nil {
				w.dropCallback(dropped)
			}

			// Try to make room by draining one
			select {
			case <-w.events:
				w.events <- line
			default:
				// Still full, drop this line
			}
		}

	case BackpressureDropNewest:
		select {
		case w.events <- line:
		default:
			// Queue is full, drop this (newest) line
			w.pendingMu.Lock()
			w.droppedCount++
			dropped := w.droppedCount
			w.pendingMu.Unlock()

			if w.dropCallback != nil {
				w.dropCallback(dropped)
			}
		}
	}
}

// handleRotation handles file rotation (rename)
func (w *LogWatcher) handleRotation() {
	oldSize := w.fileSize

	// Check if file still exists
	if _, err := os.Stat(w.filePath); os.IsNotExist(err) {
		// File was deleted or renamed, wait for recreation
		if w.errorCallback != nil {
			w.errorCallback(errors.New("file removed or renamed"))
		}
		return
	}

	// File exists, check if it's a new file (rotation)
	info, err := os.Stat(w.filePath)
	if err != nil {
		return
	}

	// If size is smaller or mod time changed significantly, likely rotation
	if info.Size() < w.offset || info.ModTime().After(w.fileModTime.Add(time.Second)) {
		if w.rotationCallback != nil {
			w.rotationCallback(RotationEvent{
				Type:    RotationTypeRotate,
				OldSize: oldSize,
				NewSize: info.Size(),
			})
		}

		// Reset offset
		w.runningMu.Lock()
		w.offset = 0
		w.fileSize = info.Size()
		w.fileModTime = info.ModTime()
		w.runningMu.Unlock()

		// Parse from beginning if needed
		if w.parseFromStart || !w.tailFromEnd {
			w.readNewContent()
		}
	}
}

// handleRemove handles file removal events
func (w *LogWatcher) handleRemove() {
	// File was deleted
	if w.errorCallback != nil {
		w.errorCallback(errors.New("file deleted"))
	}
}

// handleCreate handles file creation events
func (w *LogWatcher) handleCreate() {
	info, err := os.Stat(w.filePath)
	if err != nil {
		return
	}

	// Determine if this is a rotation (file was being watched and now a new file appeared)
	// A rotation is detected when:
	// 1. We had an offset > 0 (we were reading an existing file)
	// 2. A CREATE event is received - this means a new file was created at our path
	// In a typical log rotation scenario, the old file is renamed and a new file is created
	// at the same path. Any CREATE event for a file we're watching is a rotation.
	isRotation := w.offset > 0 || w.fileSize > 0

	var eventType RotationType
	if isRotation {
		eventType = RotationTypeRotate
	} else {
		eventType = RotationTypeCreate
	}

	if w.rotationCallback != nil {
		w.rotationCallback(RotationEvent{
			Type:    eventType,
			OldSize: w.fileSize,
			NewSize: info.Size(),
		})
	}

	// Reset offset for rotation or new file
	w.runningMu.Lock()
	w.offset = 0
	w.fileSize = info.Size()
	w.fileModTime = info.ModTime()
	w.runningMu.Unlock()

	// Read from beginning
	w.readNewContent()
}

// parseExistingContent parses existing content from the start of file
func (w *LogWatcher) parseExistingContent() error {
	file, err := os.Open(w.filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		w.emitLine(line)
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	// Update offset to end of file
	offset, err := file.Seek(0, io.SeekCurrent)
	if err == nil {
		w.offset = offset
	}

	return nil
}

// flushPending flushes any pending lines
func (w *LogWatcher) flushPending() {
	w.pendingMu.Lock()
	defer w.pendingMu.Unlock()

	for _, line := range w.pendingLines {
		select {
		case w.events <- line:
		default:
		}
	}
	w.pendingLines = nil
}
