package service

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"gc-analyzer/internal/config"
	"gc-analyzer/internal/diagnose"
	"gc-analyzer/internal/model"
	"gc-analyzer/internal/parser"
	"gc-analyzer/internal/store"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Common errors
var (
	ErrParseInProgress    = errors.New("parse already in progress")
	ErrParseNotInProgress = errors.New("no parse in progress")
)

// ParseStatus represents the status of a parse operation
type ParseStatus string

const (
	ParseStatusIdle      ParseStatus = "idle"
	ParseStatusParsing   ParseStatus = "parsing"
	ParseStatusCompleted ParseStatus = "completed"
	ParseStatusFailed    ParseStatus = "failed"
	ParseStatusCancelled ParseStatus = "cancelled"
)

// ParseProgress represents the progress of a parse operation
type ParseProgress struct {
	FileID             primitive.ObjectID `json:"file_id"`
	Status             ParseStatus        `json:"status"`
	TotalBytes         int64              `json:"total_bytes"`
	ParsedBytes        int64              `json:"parsed_bytes"`
	Percentage         int                `json:"percentage"`
	EventsParsed       int32              `json:"events_parsed"`
	ElapsedSeconds     float64            `json:"elapsed_seconds"`
	EstimatedRemaining float64            `json:"estimated_remaining_seconds"`
	Error              string             `json:"error,omitempty"`
	StartedAt          time.Time          `json:"started_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
}

// ParseCallback is called during parsing to report progress
type ParseCallback func(progress *ParseProgress)

// ParseService provides file parsing operations
type ParseService struct {
	store       *store.MongoDB
	cfg         *config.Config
	statsCalc   *StatsCalculator
	progressMap sync.Map // map[primitive.ObjectID]*ParseProgress
	cancelMap   sync.Map // map[primitive.ObjectID]context.CancelFunc
}

// NewParseService creates a new ParseService
func NewParseService(store *store.MongoDB, cfg *config.Config) *ParseService {
	return &ParseService{
		store:     store,
		cfg:       cfg,
		statsCalc: NewStatsCalculator(),
	}
}

// ParseFile parses a file completely (for historical files)
func (s *ParseService) ParseFile(ctx context.Context, fileID primitive.ObjectID, callback ParseCallback) error {
	// Check if already parsing
	if _, exists := s.progressMap.Load(fileID); exists {
		return ErrParseInProgress
	}

	// Get file
	file, err := s.store.GetFile(ctx, fileID)
	if err != nil {
		return err
	}

	// Initialize progress
	progress := &ParseProgress{
		FileID:     fileID,
		Status:     ParseStatusParsing,
		TotalBytes: file.Size,
		StartedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	s.progressMap.Store(fileID, progress)

	// Create cancellable context
	parseCtx, cancel := context.WithCancel(context.Background())
	s.cancelMap.Store(fileID, cancel)

	// Start parsing in background
	go s.doParse(parseCtx, file, callback)

	// Update file status
	_ = s.store.UpdateFileStatus(ctx, fileID, model.FileStatusParsing)

	return nil
}

// doParse performs the actual parsing
func (s *ParseService) doParse(ctx context.Context, file *model.File, callback ParseCallback) {
	defer func() {
		s.cancelMap.Delete(file.ID)
	}()

	progress, _ := s.progressMap.Load(file.ID)
	p := progress.(*ParseProgress)
	startTime := time.Now()

	// Open file
	f, err := os.Open(file.Path)
	if err != nil {
		s.updateProgressError(p, err.Error(), callback)
		return
	}
	defer f.Close()

	// Get file size
	stat, _ := f.Stat()
	p.TotalBytes = stat.Size()

	// Create parser
	g1Parser := parser.NewG1Parser(file.ID)

	// Parse file line by line
	var events []*model.GCEvent
	scanner := bufio.NewScanner(f)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024) // Max 1MB per line

	lastReportTime := startTime
	reportInterval := 100 * time.Millisecond

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			s.updateProgress(p, ParseStatusCancelled, callback)
			return
		default:
		}

		line := scanner.Text()
		parsedEvents := g1Parser.ParseLine(line)
		events = append(events, parsedEvents...)
		atomic.AddInt32(&p.EventsParsed, int32(len(parsedEvents)))

		// Report progress periodically
		now := time.Now()
		if now.Sub(lastReportTime) >= reportInterval && callback != nil {
			lastReportTime = now
			if offset, err := f.Seek(0, io.SeekCurrent); err == nil {
				p.ParsedBytes = offset
				if p.TotalBytes > 0 {
					p.Percentage = int(float64(offset) * 100 / float64(p.TotalBytes))
				}
				p.ElapsedSeconds = time.Since(startTime).Seconds()
				if p.Percentage > 0 && p.Percentage < 100 {
					p.EstimatedRemaining = p.ElapsedSeconds / float64(p.Percentage) * float64(100-p.Percentage)
				}
				p.UpdatedAt = time.Now()
				callback(p)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		s.updateProgressError(p, err.Error(), callback)
		return
	}

	// Flush any pending events
	pendingEvents := g1Parser.FlushPendingEvents()
	events = append(events, pendingEvents...)
	atomic.AddInt32(&p.EventsParsed, int32(len(pendingEvents)))

	// Save events to database
	if len(events) > 0 {
		// Clear existing events first
		_ = s.store.DeleteEventsByFileID(context.Background(), file.ID)

		// Save in batches
		batchSize := 1000
		for i := 0; i < len(events); i += batchSize {
			end := i + batchSize
			if end > len(events) {
				end = len(events)
			}
			if err := s.store.CreateEvents(context.Background(), events[i:end]); err != nil {
				s.updateProgressError(p, err.Error(), callback)
				return
			}
		}
	}

	// Calculate and save statistics
	if len(events) > 0 {
		s.calculateAndSaveStats(context.Background(), file.ID, events)
	}

	// Run diagnosis
	s.runDiagnosis(context.Background(), file.ID, events)

	// Update progress as completed
	p.Status = ParseStatusCompleted
	p.Percentage = 100
	p.UpdatedAt = time.Now()
	if callback != nil {
		callback(p)
	}

	// Update file status
	_ = s.store.UpdateFileStatus(context.Background(), file.ID, model.FileStatusComplete)
}

// calculateAndSaveStats calculates statistics and saves to database
func (s *ParseService) calculateAndSaveStats(ctx context.Context, fileID primitive.ObjectID, events []*model.GCEvent) {
	// Calculate statistics using StatsCalculator
	calc := NewStatsCalculator()
	for _, e := range events {
		calc.AddEvent(e)
	}

	// Get time range
	timeRange := calc.GetTimeRange()

	// Create GCModel
	gcModel := model.NewGCModel(fileID)
	gcModel.PauseStats = calc.GetPauseStatistics()
	gcModel.Throughput = calc.GetThroughput()
	gcModel.MemoryStats = calc.GetMemoryStatistics()
	gcModel.PhaseStats = calc.GetPhaseStatistics()
	objStats := calc.GetObjectStatistics()
	gcModel.ObjectStats = model.ObjectStatistics{
		AllocationRate: objStats.AllocationRate,
		PromotionRate:  0,
		AvgPromotion:   objStats.AvgPromotion,
		MaxPromotion:   objStats.MaxPromotion,
	}
	gcModel.TimeRange = timeRange

	// Save to database
	_ = s.store.SaveStatistics(ctx, gcModel)
}

// runDiagnosis runs diagnosis on events
func (s *ParseService) runDiagnosis(ctx context.Context, fileID primitive.ObjectID, events []*model.GCEvent) {
	// Create diagnoser with config thresholds
	cfg := diagnose.DefaultDiagnoserConfig()
	cfg.LongPauseThreshold = float64(s.cfg.Analyzer.LongPauseThreshold.Milliseconds())
	cfg.YoungGCFrequentIntervalThreshold = float64(s.cfg.Analyzer.FrequentGCThreshold.Milliseconds())

	diagnoser := diagnose.NewGlobalDiagnoser(cfg)
	diagnoser.SetFileID(fileID)

	// Add events
	for _, e := range events {
		diagnoser.AddEvent(e)
	}

	// Diagnose
	diagnosis := diagnoser.Diagnose()

	// Save to database
	_ = s.store.SaveDiagnosis(ctx, diagnosis)
}

// updateProgressError updates progress with error
func (s *ParseService) updateProgressError(p *ParseProgress, errMsg string, callback ParseCallback) {
	p.Status = ParseStatusFailed
	p.Error = errMsg
	p.UpdatedAt = time.Now()
	if callback != nil {
		callback(p)
	}
	_ = s.store.UpdateFileStatus(context.Background(), p.FileID, model.FileStatusFailed)
}

// updateProgress updates progress status
func (s *ParseService) updateProgress(p *ParseProgress, status ParseStatus, callback ParseCallback) {
	p.Status = status
	p.UpdatedAt = time.Now()
	if callback != nil {
		callback(p)
	}
}

// GetProgress gets the parse progress for a file
func (s *ParseService) GetProgress(fileID primitive.ObjectID) *ParseProgress {
	if progress, ok := s.progressMap.Load(fileID); ok {
		return progress.(*ParseProgress)
	}
	return nil
}

// CancelParse cancels an ongoing parse operation
func (s *ParseService) CancelParse(fileID primitive.ObjectID) error {
	if cancel, ok := s.cancelMap.Load(fileID); ok {
		cancel.(context.CancelFunc)()
		return nil
	}
	return ErrParseNotInProgress
}

// ParseReader parses from an io.Reader (for streaming uploads)
func (s *ParseService) ParseReader(ctx context.Context, fileID primitive.ObjectID, reader io.Reader, size int64, callback ParseCallback) error {
	// Initialize progress
	progress := &ParseProgress{
		FileID:     fileID,
		Status:     ParseStatusParsing,
		TotalBytes: size,
		StartedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	s.progressMap.Store(fileID, progress)

	// Parse synchronously
	g1Parser := parser.NewG1Parser(fileID)
	startTime := time.Now()

	var events []*model.GCEvent
	scanner := bufio.NewScanner(reader)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	var totalRead int64

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			s.updateProgress(progress, ParseStatusCancelled, callback)
			return context.Canceled
		default:
		}

		line := scanner.Text()
		totalRead += int64(len(line) + 1)

		parsedEvents := g1Parser.ParseLine(line)
		events = append(events, parsedEvents...)
		atomic.AddInt32(&progress.EventsParsed, int32(len(parsedEvents)))

		// Update progress
		progress.ParsedBytes = totalRead
		if size > 0 {
			progress.Percentage = int(totalRead * 100 / size)
		}
		progress.ElapsedSeconds = time.Since(startTime).Seconds()
		progress.UpdatedAt = time.Now()
		if callback != nil && progress.Percentage%10 == 0 {
			callback(progress)
		}
	}

	if err := scanner.Err(); err != nil {
		s.updateProgressError(progress, err.Error(), callback)
		return err
	}

	// Flush pending events
	pendingEvents := g1Parser.FlushPendingEvents()
	events = append(events, pendingEvents...)

	// Save events
	if len(events) > 0 {
		_ = s.store.DeleteEventsByFileID(ctx, fileID)
		_ = s.store.CreateEvents(ctx, events)
		s.calculateAndSaveStats(ctx, fileID, events)
		s.runDiagnosis(ctx, fileID, events)
	}

	// Update progress
	progress.Status = ParseStatusCompleted
	progress.Percentage = 100
	progress.UpdatedAt = time.Now()
	if callback != nil {
		callback(progress)
	}

	_ = s.store.UpdateFileStatus(ctx, fileID, model.FileStatusComplete)

	return nil
}
