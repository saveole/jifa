package handler

import (
	"net/http"

	"gc-analyzer/internal/service"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CleanupHandler handles cleanup-related HTTP requests
type CleanupHandler struct {
	cleanupService *service.CleanupService
	scheduler      *service.CleanupScheduler
}

// NewCleanupHandler creates a new CleanupHandler
func NewCleanupHandler(cleanupService *service.CleanupService, scheduler *service.CleanupScheduler) *CleanupHandler {
	return &CleanupHandler{
		cleanupService: cleanupService,
		scheduler:      scheduler,
	}
}

// GetStorageStats returns current storage statistics
// GET /api/v1/cleanup/stats
func (h *CleanupHandler) GetStorageStats(c *gin.Context) {
	stats, err := h.cleanupService.GetStorageStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to get storage stats: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetCleanupStatus returns the current cleanup status
// GET /api/v1/cleanup/status
func (h *CleanupHandler) GetCleanupStatus(c *gin.Context) {
	status := gin.H{
		"running":            h.cleanupService.IsCleanupRunning(),
		"retention_days":     h.cleanupService.GetRetentionDays(),
		"last_cleanup_time":  h.cleanupService.GetLastCleanupTime(),
		"last_cleanup_stats": h.cleanupService.GetLastCleanupStats(),
	}

	if h.scheduler != nil {
		status["scheduler_running"] = h.scheduler.IsRunning()
		status["next_run_time"] = h.scheduler.GetNextRunTime()
		status["time_until_next_run"] = h.scheduler.GetTimeUntilNextRun().String()
		status["scheduled_hour"] = h.scheduler.GetScheduledHour()
	}

	c.JSON(http.StatusOK, status)
}

// TriggerCleanup manually triggers a cleanup operation
// POST /api/v1/cleanup/run
func (h *CleanupHandler) TriggerCleanup(c *gin.Context) {
	if h.cleanupService.IsCleanupRunning() {
		c.JSON(http.StatusConflict, ErrorResponse{Error: "Cleanup is already in progress"})
		return
	}

	stats, err := h.cleanupService.CleanupExpiredFiles(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Cleanup failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Cleanup completed successfully",
		"stats":   stats,
	})
}

// DryRunCleanup simulates a cleanup without actually deleting data
// POST /api/v1/cleanup/dry-run
func (h *CleanupHandler) DryRunCleanup(c *gin.Context) {
	stats, err := h.cleanupService.DryRunCleanup(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Dry run failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Dry run completed successfully",
		"stats":   stats,
	})
}

// CleanupFileByID manually cleans up a specific file
// DELETE /api/v1/cleanup/files/:id
func (h *CleanupHandler) CleanupFileByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	stats, err := h.cleanupService.CleanupFileByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to cleanup file: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "File cleaned up successfully",
		"stats":   stats,
	})
}

// StartScheduler starts the cleanup scheduler
// POST /api/v1/cleanup/scheduler/start
func (h *CleanupHandler) StartScheduler(c *gin.Context) {
	if h.scheduler == nil {
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{Error: "Scheduler not configured"})
		return
	}

	if h.scheduler.IsRunning() {
		c.JSON(http.StatusConflict, ErrorResponse{Error: "Scheduler is already running"})
		return
	}

	h.scheduler.Start(c.Request.Context())
	c.JSON(http.StatusOK, gin.H{
		"message": "Scheduler started successfully",
	})
}

// StopScheduler stops the cleanup scheduler
// POST /api/v1/cleanup/scheduler/stop
func (h *CleanupHandler) StopScheduler(c *gin.Context) {
	if h.scheduler == nil {
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{Error: "Scheduler not configured"})
		return
	}

	if !h.scheduler.IsRunning() {
		c.JSON(http.StatusConflict, ErrorResponse{Error: "Scheduler is not running"})
		return
	}

	h.scheduler.Stop()
	c.JSON(http.StatusOK, gin.H{
		"message": "Scheduler stopped successfully",
	})
}
