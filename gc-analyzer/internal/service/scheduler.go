package service

import (
	"context"
	"log"
	"sync"
	"time"
)

// CleanupRunner defines the interface for running cleanup operations
type CleanupRunner interface {
	CleanupExpiredFiles(ctx context.Context) (*CleanupStats, error)
	GetLastCleanupStats() *CleanupStats
}

// CleanupScheduler manages scheduled cleanup operations
type CleanupScheduler struct {
	runner      CleanupRunner
	cleanupHour int // Hour of day to run cleanup (0-23)

	mu              sync.RWMutex
	running         bool
	stopChan        chan struct{}
	lastRunTime     time.Time
	nextRunTime     time.Time
}

// NewCleanupScheduler creates a new CleanupScheduler
func NewCleanupScheduler(runner CleanupRunner, cleanupHour int) *CleanupScheduler {
	if cleanupHour < 0 || cleanupHour > 23 {
		cleanupHour = 2 // Default to 2 AM
	}
	return &CleanupScheduler{
		runner:      runner,
		cleanupHour: cleanupHour,
		stopChan:    make(chan struct{}),
	}
}

// Start begins the scheduled cleanup loop
func (s *CleanupScheduler) Start(ctx context.Context) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	go s.runLoop(ctx)
}

// Stop stops the scheduled cleanup loop
func (s *CleanupScheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	close(s.stopChan)
	s.running = false
}

// runLoop is the main scheduling loop
func (s *CleanupScheduler) runLoop(ctx context.Context) {
	// Calculate next run time
	s.scheduleNextRun()

	for {
		s.mu.RLock()
		nextRun := s.nextRunTime
		s.mu.RUnlock()

		select {
		case <-ctx.Done():
			log.Println("Scheduler stopped: context cancelled")
			return
		case <-s.stopChan:
			log.Println("Scheduler stopped: stop signal received")
			return
		case <-time.After(time.Until(nextRun)):
			// Run cleanup
			s.runCleanup(ctx)
			// Schedule next run
			s.scheduleNextRun()
		}
	}
}

// runCleanup executes a cleanup operation
func (s *CleanupScheduler) runCleanup(ctx context.Context) {
	s.mu.Lock()
	s.lastRunTime = time.Now()
	s.mu.Unlock()

	log.Printf("Starting scheduled cleanup at %s", time.Now().Format(time.RFC3339))

	stats, err := s.runner.CleanupExpiredFiles(ctx)
	if err != nil {
		log.Printf("Scheduled cleanup failed: %v", err)
		return
	}

	log.Printf("Scheduled cleanup completed: %s", stats.String())
}

// scheduleNextRun calculates and sets the next cleanup time
func (s *CleanupScheduler) scheduleNextRun() {
	now := time.Now()

	// Calculate next cleanup time
	nextRun := time.Date(
		now.Year(), now.Month(), now.Day(),
		s.cleanupHour, 0, 0, 0, now.Location(),
	)

	// If the time has already passed today, schedule for tomorrow
	if nextRun.Before(now) || nextRun.Equal(now) {
		nextRun = nextRun.Add(24 * time.Hour)
	}

	s.mu.Lock()
	s.nextRunTime = nextRun
	s.mu.Unlock()

	log.Printf("Next cleanup scheduled for: %s", nextRun.Format(time.RFC3339))
}

// TriggerCleanup manually triggers a cleanup operation
func (s *CleanupScheduler) TriggerCleanup() error {
	_, err := s.runner.CleanupExpiredFiles(context.Background())
	return err
}

// RunOnce runs a single cleanup with the provided context
func (s *CleanupScheduler) RunOnce(ctx context.Context) (*CleanupStats, error) {
	return s.runner.CleanupExpiredFiles(ctx)
}

// GetNextRunTime returns the scheduled time for the next cleanup
func (s *CleanupScheduler) GetNextRunTime() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.nextRunTime
}

// GetLastRunTime returns the time of the last cleanup
func (s *CleanupScheduler) GetLastRunTime() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastRunTime
}

// IsRunning returns whether the scheduler is currently active
func (s *CleanupScheduler) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// GetTimeUntilNextRun returns the duration until the next scheduled cleanup
func (s *CleanupScheduler) GetTimeUntilNextRun() time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.nextRunTime.IsZero() {
		return 0
	}

	return time.Until(s.nextRunTime)
}

// GetScheduledHour returns the hour of day when cleanup is scheduled
func (s *CleanupScheduler) GetScheduledHour() int {
	return s.cleanupHour
}
