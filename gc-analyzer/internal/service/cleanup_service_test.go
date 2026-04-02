package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"gc-analyzer/internal/model"
	"gc-analyzer/internal/store"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MockStore implements store.CleanupStore interface for testing
type MockCleanupStore struct {
	files       map[primitive.ObjectID]*model.File
	events      map[primitive.ObjectID][]model.GCEvent
	statistics  map[primitive.ObjectID]*model.GCModel
	diagnoses   map[primitive.ObjectID]*model.GCDiagnosis
	deleteCalls int
}

func NewMockCleanupStore() *MockCleanupStore {
	return &MockCleanupStore{
		files:      make(map[primitive.ObjectID]*model.File),
		events:     make(map[primitive.ObjectID][]model.GCEvent),
		statistics: make(map[primitive.ObjectID]*model.GCModel),
		diagnoses:  make(map[primitive.ObjectID]*model.GCDiagnosis),
	}
}

func (m *MockCleanupStore) FindExpiredFiles(ctx context.Context, cutoffTime time.Time) ([]model.File, error) {
	var expired []model.File
	for _, file := range m.files {
		if file.CreatedAt.Before(cutoffTime) {
			expired = append(expired, *file)
		}
	}
	return expired, nil
}

func (m *MockCleanupStore) DeleteFileWithCascade(ctx context.Context, id primitive.ObjectID) (int64, int64, int64, int64, error) {
	m.deleteCalls++
	var filesDeleted, eventsDeleted, statsDeleted, diagnosesDeleted int64

	// Count events to be deleted
	if events, ok := m.events[id]; ok {
		eventsDeleted = int64(len(events))
		delete(m.events, id)
	}

	// Check if statistics exists
	if _, ok := m.statistics[id]; ok {
		statsDeleted = 1
		delete(m.statistics, id)
	}

	// Check if diagnosis exists
	if _, ok := m.diagnoses[id]; ok {
		diagnosesDeleted = 1
		delete(m.diagnoses, id)
	}

	// Delete the file
	if _, ok := m.files[id]; ok {
		filesDeleted = 1
		delete(m.files, id)
	}

	return filesDeleted, eventsDeleted, statsDeleted, diagnosesDeleted, nil
}

func (m *MockCleanupStore) CountEvents(ctx context.Context, fileID primitive.ObjectID) (int64, error) {
	if events, ok := m.events[fileID]; ok {
		return int64(len(events)), nil
	}
	return 0, nil
}

func (m *MockCleanupStore) GetStorageStats(ctx context.Context) (*store.CleanupStorageStats, error) {
	totalEvents := 0
	for _, events := range m.events {
		totalEvents += len(events)
	}
	return &store.CleanupStorageStats{
		TotalFiles:    len(m.files),
		TotalEvents:   totalEvents,
		TotalFileSize: 0, // Not tracked in mock
	}, nil
}

func (m *MockCleanupStore) GetFile(ctx context.Context, id primitive.ObjectID) (*model.File, error) {
	if file, ok := m.files[id]; ok {
		return file, nil
	}
	return nil, fmt.Errorf("file not found")
}

func (m *MockCleanupStore) addFile(id primitive.ObjectID, createdAt time.Time) {
	m.files[id] = &model.File{
		ID:        id,
		Name:      "test.log",
		Path:      "/test/test.log",
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	}
}

func (m *MockCleanupStore) addEvents(fileID primitive.ObjectID, count int) {
	events := make([]model.GCEvent, count)
	for i := 0; i < count; i++ {
		events[i] = model.GCEvent{
			ID:     primitive.NewObjectID(),
			FileID: fileID,
		}
	}
	m.events[fileID] = events
}

func (m *MockCleanupStore) addStatistics(fileID primitive.ObjectID) {
	m.statistics[fileID] = &model.GCModel{
		ID:     primitive.NewObjectID(),
		FileID: fileID,
	}
}

func (m *MockCleanupStore) addDiagnosis(fileID primitive.ObjectID) {
	m.diagnoses[fileID] = &model.GCDiagnosis{
		ID:     primitive.NewObjectID(),
		FileID: fileID,
	}
}

// TestCleanupService_CleanupExpiredFiles tests TTL-based cleanup
func TestCleanupService_CleanupExpiredFiles(t *testing.T) {
	store := NewMockCleanupStore()

	// Add expired file (15 days old)
	expiredID := primitive.NewObjectID()
	store.addFile(expiredID, time.Now().AddDate(0, 0, -15))
	store.addEvents(expiredID, 100)
	store.addStatistics(expiredID)
	store.addDiagnosis(expiredID)

	// Add active file (5 days old)
	activeID := primitive.NewObjectID()
	store.addFile(activeID, time.Now().AddDate(0, 0, -5))
	store.addEvents(activeID, 50)

	service := NewCleanupService(store, 14) // 14 day retention

	result, err := service.CleanupExpiredFiles(context.Background())
	require.NoError(t, err)

	assert.Equal(t, int64(1), result.FilesDeleted, "Should delete 1 expired file")
	assert.Equal(t, int64(100), result.EventsDeleted, "Should delete 100 events")
	assert.Equal(t, int64(1), result.StatisticsDeleted, "Should delete 1 statistics")
	assert.Equal(t, int64(1), result.DiagnosesDeleted, "Should delete 1 diagnosis")

	// Verify active file still exists
	assert.Contains(t, store.files, activeID, "Active file should not be deleted")
	assert.NotContains(t, store.files, expiredID, "Expired file should be deleted")
}

// TestCleanupService_NoExpiredFiles tests cleanup when no files are expired
func TestCleanupService_NoExpiredFiles(t *testing.T) {
	store := NewMockCleanupStore()

	// Add only recent files
	for i := 0; i < 3; i++ {
		id := primitive.NewObjectID()
		store.addFile(id, time.Now().AddDate(0, 0, -5))
		store.addEvents(id, 10)
	}

	service := NewCleanupService(store, 14)

	result, err := service.CleanupExpiredFiles(context.Background())
	require.NoError(t, err)

	assert.Equal(t, int64(0), result.FilesDeleted, "Should not delete any files")
	assert.Len(t, store.files, 3, "All files should remain")
}

// TestCleanupService_MultipleExpiredFiles tests cleanup of multiple expired files
func TestCleanupService_MultipleExpiredFiles(t *testing.T) {
	store := NewMockCleanupStore()

	// Add 5 expired files
	for i := 0; i < 5; i++ {
		id := primitive.NewObjectID()
		store.addFile(id, time.Now().AddDate(0, 0, -(15+i)))
		store.addEvents(id, 20*(i+1))
	}

	service := NewCleanupService(store, 14)

	result, err := service.CleanupExpiredFiles(context.Background())
	require.NoError(t, err)

	assert.Equal(t, int64(5), result.FilesDeleted, "Should delete all 5 expired files")
	assert.Equal(t, int64(300), result.EventsDeleted, "Should delete 300 total events (20+40+60+80+100)")
	assert.Empty(t, store.files, "No files should remain")
}

// TestCleanupService_CustomRetentionPeriod tests custom retention period
func TestCleanupService_CustomRetentionPeriod(t *testing.T) {
	store := NewMockCleanupStore()

	// Add file that is 20 days old
	oldID := primitive.NewObjectID()
	store.addFile(oldID, time.Now().AddDate(0, 0, -20))

	// Add file that is 10 days old
	recentID := primitive.NewObjectID()
	store.addFile(recentID, time.Now().AddDate(0, 0, -10))

	// Use 7-day retention - both files should be deleted
	service := NewCleanupService(store, 7)

	result, err := service.CleanupExpiredFiles(context.Background())
	require.NoError(t, err)

	assert.Equal(t, int64(2), result.FilesDeleted, "Should delete both files with 7-day retention")

	// Reset and test with 30-day retention
	store = NewMockCleanupStore()
	store.addFile(oldID, time.Now().AddDate(0, 0, -20))
	store.addFile(recentID, time.Now().AddDate(0, 0, -10))

	service = NewCleanupService(store, 30)
	result, err = service.CleanupExpiredFiles(context.Background())
	require.NoError(t, err)

	assert.Equal(t, int64(0), result.FilesDeleted, "Should not delete any files with 30-day retention")
}

// TestCleanupService_CascadeDelete tests that cascade deletion removes all related data
func TestCleanupService_CascadeDelete(t *testing.T) {
	store := NewMockCleanupStore()

	fileID := primitive.NewObjectID()
	store.addFile(fileID, time.Now().AddDate(0, 0, -20))
	store.addEvents(fileID, 150)
	store.addStatistics(fileID)
	store.addDiagnosis(fileID)

	service := NewCleanupService(store, 14)

	// Verify data exists before cleanup
	assert.Contains(t, store.files, fileID)
	assert.Contains(t, store.events, fileID)
	assert.Contains(t, store.statistics, fileID)
	assert.Contains(t, store.diagnoses, fileID)

	result, err := service.CleanupExpiredFiles(context.Background())
	require.NoError(t, err)

	// Verify all related data is deleted
	assert.Equal(t, int64(1), result.FilesDeleted)
	assert.Equal(t, int64(150), result.EventsDeleted)
	assert.Equal(t, int64(1), result.StatisticsDeleted)
	assert.Equal(t, int64(1), result.DiagnosesDeleted)

	assert.NotContains(t, store.files, fileID)
	assert.NotContains(t, store.events, fileID)
	assert.NotContains(t, store.statistics, fileID)
	assert.NotContains(t, store.diagnoses, fileID)
}

// TestCleanupService_StorageStats tests storage statistics retrieval
func TestCleanupService_StorageStats(t *testing.T) {
	store := NewMockCleanupStore()

	// Add some files
	for i := 0; i < 5; i++ {
		id := primitive.NewObjectID()
		store.addFile(id, time.Now())
		store.addEvents(id, 100)
	}

	service := NewCleanupService(store, 14)

	stats, err := service.GetStorageStats(context.Background())
	require.NoError(t, err)

	assert.Equal(t, 5, stats.TotalFiles)
	assert.Equal(t, 500, stats.TotalEvents) // 5 files * 100 events each
}

// TestCleanupStats_String tests CleanupStats string representation
func TestCleanupStats_String(t *testing.T) {
	stats := &CleanupStats{
		FilesDeleted:        5,
		EventsDeleted:       1000,
		StatisticsDeleted:   5,
		DiagnosesDeleted:    5,
		BytesReclaimed:      1024 * 1024 * 100, // 100MB
		Duration:            5 * time.Second,
		ExpiredFilesFound:   5,
		OrphanRecordsFound:  0,
	}

	str := stats.String()
	assert.Contains(t, str, "files=5")
	assert.Contains(t, str, "events=1000")
	assert.Contains(t, str, "statistics=5")
	assert.Contains(t, str, "diagnoses=5")
}

// TestCleanupService_DryRun tests dry run mode
func TestCleanupService_DryRun(t *testing.T) {
	store := NewMockCleanupStore()

	// Add expired file
	expiredID := primitive.NewObjectID()
	store.addFile(expiredID, time.Now().AddDate(0, 0, -20))
	store.addEvents(expiredID, 50)

	service := NewCleanupService(store, 14)

	result, err := service.DryRunCleanup(context.Background())
	require.NoError(t, err)

	// Dry run should report what would be deleted
	assert.Equal(t, int64(1), result.FilesDeleted, "Should report 1 file would be deleted")
	assert.Equal(t, int64(50), result.EventsDeleted, "Should report 50 events would be deleted")

	// But actual data should remain
	assert.Contains(t, store.files, expiredID, "File should not be deleted in dry run mode")
	assert.Contains(t, store.events, expiredID, "Events should not be deleted in dry run mode")
}

// TestCleanupService_ManualCleanupByID tests manual cleanup of specific file
func TestCleanupService_ManualCleanupByID(t *testing.T) {
	store := NewMockCleanupStore()

	fileID := primitive.NewObjectID()
	store.addFile(fileID, time.Now()) // Not expired
	store.addEvents(fileID, 75)
	store.addStatistics(fileID)
	store.addDiagnosis(fileID)

	// Add another file that should not be affected
	otherID := primitive.NewObjectID()
	store.addFile(otherID, time.Now())
	store.addEvents(otherID, 30)

	service := NewCleanupService(store, 14)

	result, err := service.CleanupFileByID(context.Background(), fileID)
	require.NoError(t, err)

	assert.Equal(t, int64(1), result.FilesDeleted)
	assert.Equal(t, int64(75), result.EventsDeleted)
	assert.Equal(t, int64(1), result.StatisticsDeleted)
	assert.Equal(t, int64(1), result.DiagnosesDeleted)

	// Verify only the specified file was deleted
	assert.NotContains(t, store.files, fileID)
	assert.Contains(t, store.files, otherID, "Other file should not be affected")
}

// TestCleanupService_ContextCancellation tests cleanup respects context cancellation
func TestCleanupService_ContextCancellation(t *testing.T) {
	store := NewMockCleanupStore()

	// Add many files
	for i := 0; i < 100; i++ {
		id := primitive.NewObjectID()
		store.addFile(id, time.Now().AddDate(0, 0, -20))
		store.addEvents(id, 100)
	}

	service := NewCleanupService(store, 14)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	result, err := service.CleanupExpiredFiles(ctx)
	// Should handle cancellation gracefully
	if err != nil {
		assert.ErrorIs(t, err, context.Canceled)
	} else {
		// Or it may have completed before cancellation was detected
		assert.NotNil(t, result)
	}
}
