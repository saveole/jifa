package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockCleanupRunner implements CleanupRunner for testing
type MockCleanupRunner struct {
	mu           sync.Mutex
	cleanupCount int
	lastCleanup  *CleanupStats
	err          error
}

func (m *MockCleanupRunner) CleanupExpiredFiles(ctx context.Context) (*CleanupStats, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanupCount++
	m.lastCleanup = &CleanupStats{FilesDeleted: int64(m.cleanupCount)}
	return m.lastCleanup, m.err
}

func (m *MockCleanupRunner) GetLastCleanupStats() *CleanupStats {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lastCleanup
}

func (m *MockCleanupRunner) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cleanupCount
}

// TestScheduler_New tests creating a new scheduler
func TestScheduler_New(t *testing.T) {
	runner := &MockCleanupRunner{}
	scheduler := NewCleanupScheduler(runner, 2) // 2 AM

	assert.NotNil(t, scheduler)
	assert.False(t, scheduler.IsRunning())
}

// TestScheduler_StartStop tests starting and stopping the scheduler
func TestScheduler_StartStop(t *testing.T) {
	runner := &MockCleanupRunner{}
	scheduler := NewCleanupScheduler(runner, 2)

	ctx := context.Background()
	scheduler.Start(ctx)

	// Give it a moment to start
	time.Sleep(10 * time.Millisecond)

	assert.True(t, scheduler.IsRunning())

	// Stop the scheduler
	scheduler.Stop()
	assert.False(t, scheduler.IsRunning())
}

// TestScheduler_RunOnce tests running cleanup once immediately
func TestScheduler_RunOnce(t *testing.T) {
	runner := &MockCleanupRunner{}
	scheduler := NewCleanupScheduler(runner, 2)

	stats, err := scheduler.RunOnce(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, stats)
	assert.Equal(t, int64(1), stats.FilesDeleted)
}

// TestScheduler_TriggerCleanup tests manual trigger of cleanup
func TestScheduler_TriggerCleanup(t *testing.T) {
	runner := &MockCleanupRunner{}
	scheduler := NewCleanupScheduler(runner, 2)

	// Trigger cleanup multiple times
	for i := 0; i < 3; i++ {
		err := scheduler.TriggerCleanup()
		require.NoError(t, err)
	}

	assert.Equal(t, 3, runner.count())
}

// TestScheduler_NextRunTime tests calculation of next run time
func TestScheduler_NextRunTime(t *testing.T) {
	runner := &MockCleanupRunner{}

	// Test with cleanup at 2 AM
	scheduler := NewCleanupScheduler(runner, 2)

	// Start scheduler to initialize next run time
	ctx := context.Background()
	scheduler.Start(ctx)
	time.Sleep(10 * time.Millisecond)

	now := time.Now()
	nextRun := scheduler.GetNextRunTime()

	assert.True(t, nextRun.After(now))
	assert.Equal(t, 2, nextRun.Hour())

	// Stop the scheduler
	scheduler.Stop()
}

// TestScheduler_GetTimeUntilNextRun tests getting delay until next run
func TestScheduler_GetTimeUntilNextRun(t *testing.T) {
	runner := &MockCleanupRunner{}
	scheduler := NewCleanupScheduler(runner, 2)

	// Start scheduler to initialize next run time
	ctx := context.Background()
	scheduler.Start(ctx)
	time.Sleep(10 * time.Millisecond)

	delay := scheduler.GetTimeUntilNextRun()
	assert.True(t, delay > 0)

	// Delay should be less than 24 hours
	assert.Less(t, delay, 24*time.Hour)

	// Stop the scheduler
	scheduler.Stop()
}

// TestScheduler_ConcurrentSafety tests concurrent access to scheduler
func TestScheduler_ConcurrentSafety(t *testing.T) {
	runner := &MockCleanupRunner{}
	scheduler := NewCleanupScheduler(runner, 2)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = scheduler.TriggerCleanup()
		}()
	}
	wg.Wait()

	assert.Equal(t, 10, runner.count())
}

// TestScheduler_ContextCancellationDuringCleanup tests context cancellation
func TestScheduler_ContextCancellationDuringCleanup(t *testing.T) {
	runner := &MockCleanupRunner{}
	scheduler := NewCleanupScheduler(runner, 2)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	stats, err := scheduler.RunOnce(ctx)
	if err != nil {
		assert.ErrorIs(t, err, context.Canceled)
	} else {
		// May have completed before cancellation
		assert.NotNil(t, stats)
	}
}
