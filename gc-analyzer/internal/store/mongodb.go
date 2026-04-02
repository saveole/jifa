package store

import (
	"context"
	"fmt"
	"time"

	"gc-analyzer/internal/config"
	"gc-analyzer/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Collections
const (
	FilesCollection      = "files"
	EventsCollection     = "events"
	StatisticsCollection = "statistics"
	DiagnosisCollection  = "diagnosis"
)

// MongoDB represents the MongoDB store
type MongoDB struct {
	client   *mongo.Client
	database *mongo.Database
	cfg      *config.MongoDBConfig
}

// NewMongoDB creates a new MongoDB store
func NewMongoDB(cfg *config.MongoDBConfig) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	clientOptions := options.Client().ApplyURI(cfg.URI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping to verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	db := client.Database(cfg.Database)

	// Create indexes
	if err := createIndexes(ctx, db); err != nil {
		return nil, fmt.Errorf("failed to create indexes: %w", err)
	}

	return &MongoDB{
		client:   client,
		database: db,
		cfg:      cfg,
	}, nil
}

// createIndexes creates necessary indexes for the collections
func createIndexes(ctx context.Context, db *mongo.Database) error {
	// File indexes
	fileIndexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "path", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "status", Value: 1}}},
		{Keys: bson.D{{Key: "created_at", Value: -1}}},
	}
	if _, err := db.Collection(FilesCollection).Indexes().CreateMany(ctx, fileIndexes); err != nil {
		return err
	}

	// Event indexes
	eventIndexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "file_id", Value: 1}, {Key: "gcid", Value: 1}}},
		{Keys: bson.D{{Key: "file_id", Value: 1}, {Key: "start_time", Value: 1}}},
		{Keys: bson.D{{Key: "file_id", Value: 1}, {Key: "event_type", Value: 1}}},
		{Keys: bson.D{{Key: "file_id", Value: 1}, {Key: "pause", Value: -1}}},
	}
	if _, err := db.Collection(EventsCollection).Indexes().CreateMany(ctx, eventIndexes); err != nil {
		return err
	}

	// Statistics indexes
	statsIndexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "file_id", Value: 1}}, Options: options.Index().SetUnique(true)},
	}
	if _, err := db.Collection(StatisticsCollection).Indexes().CreateMany(ctx, statsIndexes); err != nil {
		return err
	}

	// Diagnosis indexes
	diagnosisIndexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "file_id", Value: 1}}, Options: options.Index().SetUnique(true)},
	}
	if _, err := db.Collection(DiagnosisCollection).Indexes().CreateMany(ctx, diagnosisIndexes); err != nil {
		return err
	}

	return nil
}

// Close closes the MongoDB connection
func (m *MongoDB) Close(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}

// Ping checks the MongoDB connection
func (m *MongoDB) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return m.client.Ping(ctx, nil)
}

// File operations

// CreateFile creates a new file record
func (m *MongoDB) CreateFile(ctx context.Context, file *model.File) error {
	file.CreatedAt = time.Now()
	file.UpdatedAt = time.Now()
	_, err := m.database.Collection(FilesCollection).InsertOne(ctx, file)
	return err
}

// GetFile retrieves a file by ID
func (m *MongoDB) GetFile(ctx context.Context, id primitive.ObjectID) (*model.File, error) {
	var file model.File
	err := m.database.Collection(FilesCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&file)
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// GetFileByPath retrieves a file by path
func (m *MongoDB) GetFileByPath(ctx context.Context, path string) (*model.File, error) {
	var file model.File
	err := m.database.Collection(FilesCollection).FindOne(ctx, bson.M{"path": path}).Decode(&file)
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// ListFiles lists all files with optional status filter
func (m *MongoDB) ListFiles(ctx context.Context, status model.FileStatus) ([]model.File, error) {
	filter := bson.M{}
	if status != "" {
		filter["status"] = status
	}

	cursor, err := m.database.Collection(FilesCollection).Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var files []model.File
	if err := cursor.All(ctx, &files); err != nil {
		return nil, err
	}
	return files, nil
}

// UpdateFile updates a file
func (m *MongoDB) UpdateFile(ctx context.Context, file *model.File) error {
	file.UpdatedAt = time.Now()
	filter := bson.M{"_id": file.ID}
	update := bson.M{"$set": file}
	_, err := m.database.Collection(FilesCollection).UpdateOne(ctx, filter, update)
	return err
}

// UpdateFileStatus updates the file status
func (m *MongoDB) UpdateFileStatus(ctx context.Context, id primitive.ObjectID, status model.FileStatus) error {
	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"status":     status,
			"updated_at": time.Now(),
		},
	}
	_, err := m.database.Collection(FilesCollection).UpdateOne(ctx, filter, update)
	return err
}

// UpdateFileWatchOffset updates the file watch offset
func (m *MongoDB) UpdateFileWatchOffset(ctx context.Context, id primitive.ObjectID, offset int64) error {
	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"watch_offset": offset,
			"updated_at":   time.Now(),
		},
	}
	_, err := m.database.Collection(FilesCollection).UpdateOne(ctx, filter, update)
	return err
}

// DeleteFile deletes a file and its associated data
func (m *MongoDB) DeleteFile(ctx context.Context, id primitive.ObjectID) error {
	// Delete associated events
	_, _ = m.database.Collection(EventsCollection).DeleteMany(ctx, bson.M{"file_id": id})
	// Delete associated statistics
	_, _ = m.database.Collection(StatisticsCollection).DeleteOne(ctx, bson.M{"file_id": id})
	// Delete associated diagnosis
	_, _ = m.database.Collection(DiagnosisCollection).DeleteOne(ctx, bson.M{"file_id": id})
	// Delete the file
	_, err := m.database.Collection(FilesCollection).DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// Event operations

// CreateEvent creates a new event
func (m *MongoDB) CreateEvent(ctx context.Context, event *model.GCEvent) error {
	event.CreatedAt = time.Now()
	_, err := m.database.Collection(EventsCollection).InsertOne(ctx, event)
	return err
}

// CreateEvents creates multiple events in batch
func (m *MongoDB) CreateEvents(ctx context.Context, events []*model.GCEvent) error {
	if len(events) == 0 {
		return nil
	}
	documents := make([]interface{}, len(events))
	now := time.Now()
	for i, event := range events {
		event.CreatedAt = now
		documents[i] = event
	}
	_, err := m.database.Collection(EventsCollection).InsertMany(ctx, documents)
	return err
}

// GetEvent retrieves an event by ID
func (m *MongoDB) GetEvent(ctx context.Context, id primitive.ObjectID) (*model.GCEvent, error) {
	var event model.GCEvent
	err := m.database.Collection(EventsCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&event)
	if err != nil {
		return nil, err
	}
	return &event, nil
}

// GetLatestEvent retrieves the latest event for a file
func (m *MongoDB) GetLatestEvent(ctx context.Context, fileID primitive.ObjectID) (*model.GCEvent, error) {
	var event model.GCEvent
	opts := options.FindOne().SetSort(bson.D{{Key: "start_time", Value: -1}})
	err := m.database.Collection(EventsCollection).FindOne(ctx, bson.M{"file_id": fileID}, opts).Decode(&event)
	if err != nil {
		return nil, err
	}
	return &event, nil
}

// QueryEvents queries events with filter and pagination
func (m *MongoDB) QueryEvents(ctx context.Context, filter *model.GCEventFilter) ([]model.GCEvent, int64, error) {
	// Build query filter
	query := bson.M{"file_id": filter.FileID}

	if filter.StartTime != nil {
		query["start_time"] = bson.M{"$gte": *filter.StartTime}
	}
	if filter.EndTime != nil {
		if _, ok := query["start_time"]; ok {
			query["start_time"].(bson.M)["$lte"] = *filter.EndTime
		} else {
			query["start_time"] = bson.M{"$lte": *filter.EndTime}
		}
	}
	if filter.EventType != "" {
		query["event_type"] = filter.EventType
	}
	if filter.Cause != "" {
		query["cause"] = filter.Cause
	}
	if filter.PauseMin != nil {
		query["pause"] = bson.M{"$gte": *filter.PauseMin}
	}

	// Get total count
	total, err := m.database.Collection(EventsCollection).CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// Set default pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// Query with pagination
	opts := options.Find().
		SetSort(bson.D{{Key: "start_time", Value: 1}}).
		SetSkip(int64((page - 1) * pageSize)).
		SetLimit(int64(pageSize))

	cursor, err := m.database.Collection(EventsCollection).Find(ctx, query, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var events []model.GCEvent
	if err := cursor.All(ctx, &events); err != nil {
		return nil, 0, err
	}

	return events, total, nil
}

// CountEvents counts events for a file
func (m *MongoDB) CountEvents(ctx context.Context, fileID primitive.ObjectID) (int64, error) {
	return m.database.Collection(EventsCollection).CountDocuments(ctx, bson.M{"file_id": fileID})
}

// DeleteEventsByFileID deletes all events for a file
func (m *MongoDB) DeleteEventsByFileID(ctx context.Context, fileID primitive.ObjectID) error {
	_, err := m.database.Collection(EventsCollection).DeleteMany(ctx, bson.M{"file_id": fileID})
	return err
}

// Statistics operations

// SaveStatistics saves or updates statistics for a file
func (m *MongoDB) SaveStatistics(ctx context.Context, stats *model.GCModel) error {
	stats.UpdatedAt = time.Now()
	filter := bson.M{"file_id": stats.FileID}
	opts := options.Update().SetUpsert(true)
	update := bson.M{"$set": stats}
	_, err := m.database.Collection(StatisticsCollection).UpdateOne(ctx, filter, update, opts)
	return err
}

// GetStatistics retrieves statistics for a file
func (m *MongoDB) GetStatistics(ctx context.Context, fileID primitive.ObjectID) (*model.GCModel, error) {
	var stats model.GCModel
	err := m.database.Collection(StatisticsCollection).FindOne(ctx, bson.M{"file_id": fileID}).Decode(&stats)
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

// Diagnosis operations

// SaveDiagnosis saves or updates diagnosis for a file
func (m *MongoDB) SaveDiagnosis(ctx context.Context, diagnosis *model.GCDiagnosis) error {
	diagnosis.UpdatedAt = time.Now()
	filter := bson.M{"file_id": diagnosis.FileID}
	opts := options.Update().SetUpsert(true)
	update := bson.M{"$set": diagnosis}
	_, err := m.database.Collection(DiagnosisCollection).UpdateOne(ctx, filter, update, opts)
	return err
}

// GetDiagnosis retrieves diagnosis for a file
func (m *MongoDB) GetDiagnosis(ctx context.Context, fileID primitive.ObjectID) (*model.GCDiagnosis, error) {
	var diagnosis model.GCDiagnosis
	err := m.database.Collection(DiagnosisCollection).FindOne(ctx, bson.M{"file_id": fileID}).Decode(&diagnosis)
	if err != nil {
		return nil, err
	}
	return &diagnosis, nil
}

// GetAllEvents retrieves all events for a file (for statistics calculation)
func (m *MongoDB) GetAllEvents(ctx context.Context, fileID primitive.ObjectID) ([]model.GCEvent, error) {
	cursor, err := m.database.Collection(EventsCollection).Find(ctx, bson.M{"file_id": fileID}, options.Find().SetSort(bson.D{{Key: "start_time", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var events []model.GCEvent
	if err := cursor.All(ctx, &events); err != nil {
		return nil, err
	}
	return events, nil
}

// Cleanup-related methods

// FindExpiredFiles finds all files created before the cutoff time
func (m *MongoDB) FindExpiredFiles(ctx context.Context, cutoffTime time.Time) ([]model.File, error) {
	filter := bson.M{
		"created_at": bson.M{"$lt": cutoffTime},
	}

	cursor, err := m.database.Collection(FilesCollection).Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var files []model.File
	if err := cursor.All(ctx, &files); err != nil {
		return nil, err
	}
	return files, nil
}

// DeleteFileWithCascade deletes a file and all its associated data (events, statistics, diagnosis)
// Returns statistics about what was deleted
func (m *MongoDB) DeleteFileWithCascade(ctx context.Context, id primitive.ObjectID) (int64, int64, int64, int64, error) {
	var filesDeleted, eventsDeleted, statisticsDeleted, diagnosesDeleted int64

	// Delete associated events
	eventsResult, err := m.database.Collection(EventsCollection).DeleteMany(ctx, bson.M{"file_id": id})
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("failed to delete events: %w", err)
	}
	eventsDeleted = eventsResult.DeletedCount

	// Delete associated statistics
	statsResult, err := m.database.Collection(StatisticsCollection).DeleteOne(ctx, bson.M{"file_id": id})
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("failed to delete statistics: %w", err)
	}
	statisticsDeleted = statsResult.DeletedCount

	// Delete associated diagnosis
	diagnosisResult, err := m.database.Collection(DiagnosisCollection).DeleteOne(ctx, bson.M{"file_id": id})
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("failed to delete diagnosis: %w", err)
	}
	diagnosesDeleted = diagnosisResult.DeletedCount

	// Delete the file
	fileResult, err := m.database.Collection(FilesCollection).DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("failed to delete file: %w", err)
	}
	filesDeleted = fileResult.DeletedCount

	return filesDeleted, eventsDeleted, statisticsDeleted, diagnosesDeleted, nil
}

// GetStorageStats returns storage statistics
func (m *MongoDB) GetStorageStats(ctx context.Context) (*CleanupStorageStats, error) {
	stats := &CleanupStorageStats{
		CollectionStats: make(map[string]CollectionStat),
	}

	// Count files
	fileCount, err := m.database.Collection(FilesCollection).CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	stats.TotalFiles = int(fileCount)

	// Count events
	eventCount, err := m.database.Collection(EventsCollection).CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	stats.TotalEvents = int(eventCount)

	// Get oldest file age
	var oldestFile model.File
	opts := options.FindOne().SetSort(bson.D{{Key: "created_at", Value: 1}})
	err = m.database.Collection(FilesCollection).FindOne(ctx, bson.M{}, opts).Decode(&oldestFile)
	if err == nil {
		stats.OldestFileAge = int(time.Since(oldestFile.CreatedAt).Hours() / 24)
	}

	// Get collection stats
	collections := []string{FilesCollection, EventsCollection, StatisticsCollection, DiagnosisCollection}
	for _, coll := range collections {
		count, _ := m.database.Collection(coll).CountDocuments(ctx, bson.M{})
		stats.CollectionStats[coll] = CollectionStat{
			Count: count,
		}
	}

	return stats, nil
}

// CleanupStorageStats holds storage statistics
type CleanupStorageStats struct {
	TotalFiles      int                       `json:"total_files"`
	TotalEvents     int                       `json:"total_events"`
	TotalFileSize   int64                     `json:"total_file_size"`
	OldestFileAge   int                       `json:"oldest_file_age_days"`
	DatabaseSizeMB  int64                     `json:"database_size_mb"`
	CollectionStats map[string]CollectionStat `json:"collection_stats"`
}

// CollectionStat holds statistics for a single collection
type CollectionStat struct {
	Count     int64 `json:"count"`
	SizeBytes int64 `json:"size_bytes"`
}
