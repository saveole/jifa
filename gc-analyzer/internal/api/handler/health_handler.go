package handler

import (
	"net/http"
	"runtime"
	"time"

	"gc-analyzer/internal/store"

	"github.com/gin-gonic/gin"
)

// HealthHandler handles health-related API endpoints
type HealthHandler struct {
	store  *store.MongoDB
	startTime time.Time
}

// NewHealthHandler creates a new HealthHandler
func NewHealthHandler(store *store.MongoDB) *HealthHandler {
	return &HealthHandler{
		store:     store,
		startTime: time.Now(),
	}
}

// HealthStatus represents the health status response
type HealthStatus struct {
	Status    string            `json:"status"`
	Timestamp string            `json:"timestamp"`
	Uptime    string            `json:"uptime"`
	Version   string            `json:"version"`
	Checks    map[string]Check  `json:"checks"`
}

// Check represents a health check result
type Check struct {
	Status  string `json:"status"`
	Latency string `json:"latency,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Health handles GET /api/v1/health
// @Summary Health check
// @Description Check the health status of the service
// @Tags health
// @Success 200 {object} HealthStatus
// @Failure 503 {object} HealthStatus
// @Router /api/v1/health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	status := &HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Uptime:    time.Since(h.startTime).String(),
		Version:   "1.0.0",
		Checks:    make(map[string]Check),
	}

	// Check MongoDB
	start := time.Now()
	err := h.store.Ping(c.Request.Context())
	latency := time.Since(start)

	if err != nil {
		status.Status = "unhealthy"
		status.Checks["mongodb"] = Check{
			Status: "unhealthy",
			Error:  err.Error(),
		}
		c.JSON(http.StatusServiceUnavailable, status)
		return
	}

	status.Checks["mongodb"] = Check{
		Status:  "healthy",
		Latency: latency.String(),
	}

	c.JSON(http.StatusOK, status)
}

// Ready handles GET /api/v1/ready
// @Summary Readiness check
// @Description Check if the service is ready to accept requests
// @Tags health
// @Success 200 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /api/v1/ready [get]
func (h *HealthHandler) Ready(c *gin.Context) {
	// Check MongoDB connection
	if err := h.store.Ping(c.Request.Context()); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}

// Live handles GET /api/v1/live
// @Summary Liveness check
// @Description Check if the service is alive
// @Tags health
// @Success 200 {object} map[string]string
// @Router /api/v1/live [get]
func (h *HealthHandler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "alive"})
}

// Metrics handles GET /api/v1/metrics
// @Summary Service metrics
// @Description Get service metrics
// @Tags health
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/metrics [get]
func (h *HealthHandler) Metrics(c *gin.Context) {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	c.JSON(http.StatusOK, gin.H{
		"uptime_seconds": time.Since(h.startTime).Seconds(),
		"goroutines":     runtime.NumGoroutine(),
		"go_version":     runtime.Version(),
		"memory": gin.H{
			"alloc_mb":       memStats.Alloc / 1024 / 1024,
			"total_alloc_mb": memStats.TotalAlloc / 1024 / 1024,
			"sys_mb":         memStats.Sys / 1024 / 1024,
			"num_gc":         memStats.NumGC,
		},
	})
}
