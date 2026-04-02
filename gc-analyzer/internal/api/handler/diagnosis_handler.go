package handler

import (
	"net/http"

	"gc-analyzer/internal/diagnose"
	"gc-analyzer/internal/service"
	"gc-analyzer/internal/store"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// DiagnosisHandler handles diagnosis-related API endpoints
type DiagnosisHandler struct {
	store        *store.MongoDB
	eventService *service.EventService
}

// NewDiagnosisHandler creates a new DiagnosisHandler
func NewDiagnosisHandler(store *store.MongoDB, eventService *service.EventService) *DiagnosisHandler {
	return &DiagnosisHandler{
		store:        store,
		eventService: eventService,
	}
}

// GetDiagnosis handles GET /api/v1/files/:id/diagnosis
func (h *DiagnosisHandler) GetDiagnosis(c *gin.Context) {
	fileID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	diagnosis, err := h.store.GetDiagnosis(c.Request.Context(), fileID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "Diagnosis not found"})
		return
	}

	c.JSON(http.StatusOK, diagnosis)
}

// RunDiagnosis handles POST /api/v1/files/:id/diagnosis/run
func (h *DiagnosisHandler) RunDiagnosis(c *gin.Context) {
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

	// Run diagnosis
	diagnoser := diagnose.NewGlobalDiagnoser(diagnose.DefaultDiagnoserConfig())
	diagnoser.SetFileID(fileID)
	for i := range events {
		diagnoser.AddEvent(&events[i])
	}

	diagnosis := diagnoser.Diagnose()

	// Save to database
	if err := h.store.SaveDiagnosis(c.Request.Context(), diagnosis); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, diagnosis)
}
