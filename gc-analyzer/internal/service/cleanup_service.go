package service

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"gc-analyzer/internal/model"
	"gc-analyzer/internal/store"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CleanupStats holds statistics about a cleanup operation
type CleanupStats struct {
	FilesDeleted       int64         `json:"files_deleted"`
	EventsDeleted      int64         `json:"events_deleted"`
	StatisticsDeleted  int64         `json:"statistics_deleted"`
	DiagnosesDeleted   int64         `json:"diagnoses_deleted"`
	BytesReclaimed     int64         `json:"bytes_reclaimed"`
	Duration           time.Duration `json:"duration"`
	ExpiredFilesFound  int64         `json:"expired_files_found"`
	OrphanRecordsFound int64         `json:"orphan_records_found"`
}

// String returns a human-readable summary of the cleanup stats
func (s *CleanupStats) String() string {
	return fmt.Sprintf(
		"CleanupStats{files=%d, events=%d, statistics=%d, diagnoses=%d, bytes=%d, duration=%v}",
		s.FilesDeleted, s.EventsDeleted, s.StatisticsDeleted, s.DiagnosesDeleted, s.BytesReclaimed, s.Duration,
	)
}

// CleanupStore defines the interface for cleanup operations
type CleanupStore interface {
	// FindExpiredFiles finds all files created before the cutoff time
	FindExpiredFiles(ctx context.Context, cutoffTime time.Time) ([]model.File, error)

	// DeleteFileWithCascade deletes a file and all its associated data (events, statistics, diagnosis)
	// Returns: filesDeleted, eventsDeleted, statisticsDeleted, diagnosesDeleted, error
	DeleteFileWithCascade(ctx context.Context, id primitive.ObjectID) (int64, int64, int64, int64, error)

	// CountEvents counts events for a file
	CountEvents(ctx context.Context, fileID primitive.ObjectID) (int64, error)

	// GetStorageStats returns storage statistics
	GetStorageStats(ctx context.Context) (*store.CleanupStorageStats, error)

	// GetFile retrieves a file by ID (needed for file size info)
	GetFile(ctx context.Context, id primitive.ObjectID) (*model.File, error)
}

// CleanupService handles data cleanup operations
type CleanupService struct {
	store           CleanupStore
	retentionDays   int
	cleanupHour     int // Hour of day to run scheduled cleanup (0-23)
	mu              sync.Mutex
	lastCleanupTime time.Time
	lastCleanupStats *CleanupStats
	running         bool
}

// NewCleanupService creates a new CleanupService
func NewCleanupService(store CleanupStore, retentionDays int) *CleanupService {
	return &CleanupService{
		store:         store,
		retentionDays: retentionDays,
		cleanupHour:   2, // Default to 2 AM
	}
}

// SetCleanupHour sets the hour of day for scheduled cleanup (0-23)
func (s *CleanupService) SetCleanupHour(hour int) {
	if hour >= 0 && hour <= 23 {
		s.cleanupHour = hour
	}
}

// CleanupExpiredFiles removes all files and associated data older than retention period
func (s *CleanupService) CleanupExpiredFiles(ctx context.Context) (*CleanupStats, error) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil, fmt.Errorf("cleanup already in progress")
	}
	s.running = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.running = false
		s.lastCleanupTime = time.Now()
		s.mu.Unlock()
	}()

	startTime := time.Now()
	cutoffTime := time.Now().AddDate(0, 0, -s.retentionDays)

	// Find expired files
	expiredFiles, err := s.store.FindExpiredFiles(ctx, cutoffTime)
	if err != nil {
		return nil, fmt.Errorf("failed to find expired files: %w", err)
	}

	totalStats := &CleanupStats{
		ExpiredFilesFound: int64(len(expiredFiles)),
	}

	// Delete each file with cascade
	for _, file := range expiredFiles {
		select {
		case <-ctx.Done():
			return totalStats, ctx.Err()
		default:
		}

		filesDeleted, eventsDeleted, statsDeleted, diagnosesDeleted, err := s.store.DeleteFileWithCascade(ctx, file.ID)
		if err != nil {
			log.Printf("Failed to delete file %s: %v", file.ID.Hex(), err)
			continue
		}

		totalStats.FilesDeleted += filesDeleted
		totalStats.EventsDeleted += eventsDeleted
		totalStats.StatisticsDeleted += statsDeleted
		totalStats.DiagnosesDeleted += diagnosesDeleted
		totalStats.BytesReclaimed += file.Size
	}

	totalStats.Duration = time.Since(startTime)
	s.lastCleanupStats = totalStats

	log.Printf("Cleanup completed: %s", totalStats.String())
	return totalStats, nil
}

// DryRunCleanup simulates cleanup without actually deleting data
func (s *CleanupService) DryRunCleanup(ctx context.Context) (*CleanupStats, error) {
	cutoffTime := time.Now().AddDate(0, 0, -s.retentionDays)

	// Find expired files
	expiredFiles, err := s.store.FindExpiredFiles(ctx, cutoffTime)
	if err != nil {
		return nil, fmt.Errorf("failed to find expired files: %w", err)
	}

	stats := &CleanupStats{
		ExpiredFilesFound: int64(len(expiredFiles)),
		FilesDeleted:      int64(len(expiredFiles)),
	}

	// Count events that would be deleted
	for _, file := range expiredFiles {
		count, err := s.store.CountEvents(ctx, file.ID)
		if err != nil {
			continue
		}
		stats.EventsDeleted += count
		stats.BytesReclaimed += file.Size
		// Assume 1 statistics and 1 diagnosis per file
		stats.StatisticsDeleted++
		stats.DiagnosesDeleted++
	}

	return stats, nil
}

// CleanupFileByID manually cleans up a specific file by ID
func (s *CleanupService) CleanupFileByID(ctx context.Context, fileID primitive.ObjectID) (*CleanupStats, error) {
	filesDeleted, eventsDeleted, statsDeleted, diagnosesDeleted, err := s.store.DeleteFileWithCascade(ctx, fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to delete file %s: %w", fileID.Hex(), err)
	}

	stats := &CleanupStats{
		FilesDeleted:      filesDeleted,
		EventsDeleted:     eventsDeleted,
		StatisticsDeleted: statsDeleted,
		DiagnosesDeleted:  diagnosesDeleted,
	}

	// Get file info for size if available
	if file, err := s.store.GetFile(ctx, fileID); err == nil {
		stats.BytesReclaimed = file.Size
	}

	log.Printf("Manual cleanup completed for file %s: %s", fileID.Hex(), stats.String())
	return stats, nil
}

// GetStorageStats returns current storage statistics
func (s *CleanupService) GetStorageStats(ctx context.Context) (*store.CleanupStorageStats, error) {
	return s.store.GetStorageStats(ctx)
}

// GetLastCleanupStats returns statistics from the last cleanup
func (s *CleanupService) GetLastCleanupStats() *CleanupStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastCleanupStats
}

// GetLastCleanupTime returns the time of the last cleanup
func (s *CleanupService) GetLastCleanupTime() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastCleanupTime
}

// IsCleanupRunning returns whether a cleanup is currently in progress
func (s *CleanupService) IsCleanupRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// GetRetentionDays returns the configured retention period in days
func (s *CleanupService) GetRetentionDays() int {
	return s.retentionDays
}
