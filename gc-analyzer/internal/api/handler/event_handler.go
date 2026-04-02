package handler

import (
	"fmt"
	"net/http"

	"gc-analyzer/internal/model"
	"gc-analyzer/internal/service"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// EventHandler handles event-related API endpoints
type EventHandler struct {
	eventService *service.EventService
}

// NewEventHandler creates a new EventHandler
func NewEventHandler(eventService *service.EventService) *EventHandler {
	return &EventHandler{
		eventService: eventService,
	}
}

// ListEvents handles GET /api/v1/files/:id/events
// @Summary List events for a file
// @Description Get a paginated list of GC events for a file with optional filters
// @Tags events
// @Param id path string true "File ID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param start_time query number false "Start time filter (ms from JVM start)"
// @Param end_time query number false "End time filter (ms from JVM start)"
// @Param event_type query string false "Event type filter"
// @Param pause_min query number false "Minimum pause time filter (ms)"
// @Success 200 {object} service.EventQueryResult
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/files/{id}/events [get]
func (h *EventHandler) ListEvents(c *gin.Context) {
	fileID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	// Parse pagination
	var pagination PaginationQuery
	if err := c.ShouldBindQuery(&pagination); err != nil {
		pagination.Page = 1
		pagination.PageSize = DefaultPageSize
	}

	// Build filter
	filter := &model.GCEventFilter{
		FileID:   fileID,
		Page:     pagination.GetPage(),
		PageSize: pagination.GetPageSize(),
	}

	// Parse optional filters
	if startTime := c.Query("start_time"); startTime != "" {
		var st float64
		if _, err := fmt.Sscanf(startTime, "%f", &st); err == nil {
			filter.StartTime = &st
		}
	}

	if endTime := c.Query("end_time"); endTime != "" {
		var et float64
		if _, err := fmt.Sscanf(endTime, "%f", &et); err == nil {
			filter.EndTime = &et
		}
	}

	if eventType := c.Query("event_type"); eventType != "" {
		filter.EventType = model.GCEventType(eventType)
	}

	if pauseMin := c.Query("pause_min"); pauseMin != "" {
		var pm float64
		if _, err := fmt.Sscanf(pauseMin, "%f", &pm); err == nil {
			filter.PauseMin = &pm
		}
	}

	result, err := h.eventService.QueryEvents(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetEvent handles GET /api/v1/events/:id
// @Summary Get event by ID
// @Description Get a single GC event by its ID
// @Tags events
// @Param id path string true "Event ID"
// @Success 200 {object} model.GCEvent
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/events/{id} [get]
func (h *EventHandler) GetEvent(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid event ID"})
		return
	}

	event, err := h.eventService.GetEvent(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "Event not found"})
		return
	}

	c.JSON(http.StatusOK, event)
}

// GetLatestEvent handles GET /api/v1/files/:id/events/latest
// @Summary Get latest event
// @Description Get the latest GC event for a file
// @Tags events
// @Param id path string true "File ID"
// @Success 200 {object} model.GCEvent
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/files/{id}/events/latest [get]
func (h *EventHandler) GetLatestEvent(c *gin.Context) {
	fileID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	event, err := h.eventService.GetLatestEvent(c.Request.Context(), fileID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "No events found"})
		return
	}

	c.JSON(http.StatusOK, event)
}

// CountEvents handles GET /api/v1/files/:id/events/count
// @Summary Count events
// @Description Get the total count of events for a file
// @Tags events
// @Param id path string true "File ID"
// @Success 200 {object} map[string]int64
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/files/{id}/events/count [get]
func (h *EventHandler) CountEvents(c *gin.Context) {
	fileID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	count, err := h.eventService.CountEvents(c.Request.Context(), fileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": count})
}

// GetLongPauseEvents handles GET /api/v1/files/:id/events/long-pause
// @Summary Get long pause events
// @Description Get events with pause time above a threshold
// @Tags events
// @Param id path string true "File ID"
// @Param threshold query number true "Minimum pause threshold (ms)"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} service.EventQueryResult
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/files/{id}/events/long-pause [get]
func (h *EventHandler) GetLongPauseEvents(c *gin.Context) {
	fileID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	thresholdStr := c.Query("threshold")
	if thresholdStr == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Threshold parameter is required"})
		return
	}

	var threshold float64
	if _, err := fmt.Sscanf(thresholdStr, "%f", &threshold); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid threshold value"})
		return
	}

	var pagination PaginationQuery
	if err := c.ShouldBindQuery(&pagination); err != nil {
		pagination.Page = 1
		pagination.PageSize = DefaultPageSize
	}

	result, err := h.eventService.GetLongPauseEvents(
		c.Request.Context(),
		fileID,
		threshold,
		pagination.GetPage(),
		pagination.GetPageSize(),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
