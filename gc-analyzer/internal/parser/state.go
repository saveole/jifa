package parser

import (
	"sync"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"gc-analyzer/internal/model"
)

// ParserState maintains the state of the GC log parser
type ParserState struct {
	mu sync.RWMutex

	// Current parsing context
	CurrentGCID   int
	CurrentEvent  *model.GCEvent

	// Pending events waiting for completion (multi-line events)
	PendingEvents map[int]*model.GCEvent

	// Completed events ready to be returned
	CompletedEvents []*model.GCEvent

	// Completed events by GCID for quick lookup (recent events only)
	CompletedByGCID map[int]*model.GCEvent

	// Previous event tracking (for interval calculation)
	LastEventByType  map[model.GCEventType]*model.GCEvent
	LastEventByCause map[string]*model.GCEvent

	// File ID for events
	FileID primitive.ObjectID

	// Error tracking
	Errors []*ParseError
}

// NewParserState creates a new parser state
func NewParserState(fileID primitive.ObjectID) *ParserState {
	return &ParserState{
		CurrentGCID:      -1,
		PendingEvents:    make(map[int]*model.GCEvent),
		CompletedEvents:  make([]*model.GCEvent, 0),
		CompletedByGCID:  make(map[int]*model.GCEvent),
		LastEventByType:  make(map[model.GCEventType]*model.GCEvent),
		LastEventByCause: make(map[string]*model.GCEvent),
		FileID:           fileID,
		Errors:           make([]*ParseError, 0),
	}
}

// StartEvent creates a new pending event for the given GCID
func (s *ParserState) StartEvent(gcid int, uptime float64) *model.GCEvent {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if event already exists
	if event, ok := s.PendingEvents[gcid]; ok {
		return event
	}

	event := model.NewGCEvent(s.FileID, gcid)
	event.StartTime = uptime
	event.Duration = 0
	event.Pause = 0

	s.CurrentGCID = gcid
	s.CurrentEvent = event
	s.PendingEvents[gcid] = event

	return event
}

// GetCurrentEvent returns the current event being parsed
func (s *ParserState) GetCurrentEvent(gcid int) *model.GCEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if event, ok := s.PendingEvents[gcid]; ok {
		return event
	}
	return nil
}

// CompleteEvent marks an event as complete and moves it to completed list
func (s *ParserState) CompleteEvent(gcid int) *model.GCEvent {
	s.mu.Lock()
	defer s.mu.Unlock()

	event, ok := s.PendingEvents[gcid]
	if !ok {
		return nil
	}

	// Calculate intervals
	s.calculateIntervals(event)

	// Update last event tracking
	s.LastEventByType[event.EventType] = event
	// Use combined key for cause tracking to enable interval calculation
	causeKey := string(event.EventType) + ":" + string(event.Cause)
	s.LastEventByCause[causeKey] = event

	// Move to completed
	delete(s.PendingEvents, gcid)
	s.CompletedEvents = append(s.CompletedEvents, event)

	// Also store in completed by GCID map for quick lookup
	s.CompletedByGCID[gcid] = event

	// Clear current event if this was it
	if s.CurrentGCID == gcid {
		s.CurrentGCID = -1
		s.CurrentEvent = nil
	}

	return event
}

// GetCompletedEvent returns a completed event by GCID
func (s *ParserState) GetCompletedEvent(gcid int) *model.GCEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.CompletedByGCID[gcid]
}

// calculateIntervals calculates the interval from the last same-type event
func (s *ParserState) calculateIntervals(event *model.GCEvent) {
	// Calculate interval from last same-type event
	if lastType, ok := s.LastEventByType[event.EventType]; ok {
		event.Interval = event.StartTime - lastType.StartTime
		if event.Interval < 0 {
			event.Interval = 0
		}
	}

	// Calculate interval from last same-type+cause event
	causeKey := string(event.EventType) + ":" + string(event.Cause)
	if lastCause, ok := s.LastEventByCause[causeKey]; ok {
		event.CauseInterval = event.StartTime - lastCause.StartTime
		if event.CauseInterval < 0 {
			event.CauseInterval = 0
		}
	}
}

// AddError records a parsing error
func (s *ParserState) AddError(err *ParseError) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Errors = append(s.Errors, err)
}

// GetCompletedEvents returns all completed events and clears the list
func (s *ParserState) GetCompletedEvents() []*model.GCEvent {
	s.mu.Lock()
	defer s.mu.Unlock()

	events := s.CompletedEvents
	s.CompletedEvents = make([]*model.GCEvent, 0)
	return events
}

// GetErrors returns all parsing errors
func (s *ParserState) GetErrors() []*ParseError {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Errors
}

// HasPendingEvents returns true if there are pending events
func (s *ParserState) HasPendingEvents() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.PendingEvents) > 0
}

// GetPendingEventCount returns the number of pending events
func (s *ParserState) GetPendingEventCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.PendingEvents)
}

// FlushPendingEvents flushes all pending events as completed
// This is useful for handling truncated logs
func (s *ParserState) FlushPendingEvents() []*model.GCEvent {
	s.mu.Lock()
	defer s.mu.Unlock()

	events := make([]*model.GCEvent, 0, len(s.PendingEvents))
	for gcid, event := range s.PendingEvents {
		s.calculateIntervals(event)
		events = append(events, event)
		delete(s.PendingEvents, gcid)
	}

	s.CompletedEvents = append(s.CompletedEvents, events...)
	s.CurrentGCID = -1
	s.CurrentEvent = nil

	return events
}
