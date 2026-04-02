package service

import (
	"context"

	"gc-analyzer/internal/model"
	"gc-analyzer/internal/store"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// EventService provides event query operations
type EventService struct {
	store *store.MongoDB
}

// NewEventService creates a new EventService
func NewEventService(store *store.MongoDB) *EventService {
	return &EventService{store: store}
}

// GetEvent retrieves an event by ID
func (s *EventService) GetEvent(ctx context.Context, id primitive.ObjectID) (*model.GCEvent, error) {
	return s.store.GetEvent(ctx, id)
}

// GetLatestEvent retrieves the latest event for a file
func (s *EventService) GetLatestEvent(ctx context.Context, fileID primitive.ObjectID) (*model.GCEvent, error) {
	return s.store.GetLatestEvent(ctx, fileID)
}

// QueryEvents queries events with filter and pagination
func (s *EventService) QueryEvents(ctx context.Context, filter *model.GCEventFilter) (*EventQueryResult, error) {
	events, total, err := s.store.QueryEvents(ctx, filter)
	if err != nil {
		return nil, err
	}

	// Calculate pagination info
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 20
	}

	return &EventQueryResult{
		Events:    events,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
		TotalPage: (total + int64(pageSize) - 1) / int64(pageSize),
	}, nil
}

// EventQueryResult represents the result of event query
type EventQueryResult struct {
	Events    []model.GCEvent `json:"events"`
	Total     int64           `json:"total"`
	Page      int             `json:"page"`
	PageSize  int             `json:"page_size"`
	TotalPage int64           `json:"total_page"`
}

// CountEvents counts events for a file
func (s *EventService) CountEvents(ctx context.Context, fileID primitive.ObjectID) (int64, error) {
	return s.store.CountEvents(ctx, fileID)
}

// GetEventsByTimeRange retrieves events within a time range
func (s *EventService) GetEventsByTimeRange(ctx context.Context, fileID primitive.ObjectID, startTime, endTime float64) ([]model.GCEvent, error) {
	filter := &model.GCEventFilter{
		FileID:    fileID,
		StartTime: &startTime,
		EndTime:   &endTime,
		Page:      1,
		PageSize:  10000, // Large page size for time range queries
	}
	events, _, err := s.store.QueryEvents(ctx, filter)
	return events, err
}

// GetEventsByType retrieves events by event type
func (s *EventService) GetEventsByType(ctx context.Context, fileID primitive.ObjectID, eventType model.GCEventType, page, pageSize int) (*EventQueryResult, error) {
	filter := &model.GCEventFilter{
		FileID:    fileID,
		EventType: eventType,
		Page:      page,
		PageSize:  pageSize,
	}
	return s.QueryEvents(ctx, filter)
}

// GetLongPauseEvents retrieves events with pause time above threshold
func (s *EventService) GetLongPauseEvents(ctx context.Context, fileID primitive.ObjectID, minPause float64, page, pageSize int) (*EventQueryResult, error) {
	filter := &model.GCEventFilter{
		FileID:   fileID,
		PauseMin: &minPause,
		Page:     page,
		PageSize: pageSize,
	}
	return s.QueryEvents(ctx, filter)
}

// GetAllEvents retrieves all events for a file (for statistics calculation)
func (s *EventService) GetAllEvents(ctx context.Context, fileID primitive.ObjectID) ([]model.GCEvent, error) {
	return s.store.GetAllEvents(ctx, fileID)
}

// SaveEvent saves a single event
func (s *EventService) SaveEvent(ctx context.Context, event *model.GCEvent) error {
	return s.store.CreateEvent(ctx, event)
}

// SaveEvents saves multiple events in batch
func (s *EventService) SaveEvents(ctx context.Context, events []*model.GCEvent) error {
	return s.store.CreateEvents(ctx, events)
}
