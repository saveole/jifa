package handler

import (
	"net/http"

	"gc-analyzer/internal/model"
	"gc-analyzer/internal/service"
	"gc-analyzer/internal/store"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// StatsHandler handles statistics-related API endpoints
type StatsHandler struct {
	store        *store.MongoDB
	eventService *service.EventService
}

// NewStatsHandler creates a new StatsHandler
func NewStatsHandler(store *store.MongoDB, eventService *service.EventService) *StatsHandler {
	return &StatsHandler{
		store:        store,
		eventService: eventService,
	}
}

// GetStatistics handles GET /api/v1/files/:id/statistics
// @Summary Get statistics for a file
// @Description Get GC statistics for a file
// @Tags statistics
// @Param id path string true "File ID"
// @Success 200 {object} model.GCModel
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/files/{id}/statistics [get]
func (h *StatsHandler) GetStatistics(c *gin.Context) {
	fileID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	stats, err := h.store.GetStatistics(c.Request.Context(), fileID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "Statistics not found"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// CalculateStatistics handles POST /api/v1/files/:id/statistics/calculate
// @Summary Calculate statistics
// @Description Recalculate statistics for a file from its events
// @Tags statistics
// @Param id path string true "File ID"
// @Success 200 {object} model.GCModel
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/files/{id}/statistics/calculate [post]
func (h *StatsHandler) CalculateStatistics(c *gin.Context) {
	fileID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	// Get all events for the file
	events, err := h.eventService.GetAllEvents(c.Request.Context(), fileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	if len(events) == 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "No events found for this file"})
		return
	}

	// Calculate statistics
	calc := service.NewStatsCalculator()
	for i := range events {
		calc.AddEvent(&events[i])
	}

	// Get object statistics and convert to model type
	objStats := calc.GetObjectStatistics()

	stats := &model.GCModel{
		FileID:      fileID,
		PauseStats:  calc.GetPauseStatistics(),
		Throughput:  calc.GetThroughput(),
		MemoryStats: calc.GetMemoryStatistics(),
		PhaseStats:  calc.GetPhaseStatistics(),
		ObjectStats: model.ObjectStatistics{
			AllocationRate: objStats.AllocationRate,
			AvgPromotion:   objStats.AvgPromotion,
			MaxPromotion:   objStats.MaxPromotion,
		},
		TimeRange: calc.GetTimeRange(),
	}

	// Save to database
	if err := h.store.SaveStatistics(c.Request.Context(), stats); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}
