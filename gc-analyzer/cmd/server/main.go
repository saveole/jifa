package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gc-analyzer/internal/api/handler"
	"gc-analyzer/internal/api/middleware"
	"gc-analyzer/internal/api/websocket"
	"gc-analyzer/internal/config"
	"gc-analyzer/internal/service"
	"gc-analyzer/internal/static"
	"gc-analyzer/internal/store"

	"github.com/gin-gonic/gin"
)

// Version is set at build time
var Version = "dev"

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize MongoDB store
	mongoStore, err := store.NewMongoDB(&cfg.MongoDB)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoStore.Close(context.Background())

	// Initialize services
	fileService := service.NewFileService(mongoStore, cfg)
	eventService := service.NewEventService(mongoStore)
	parseService := service.NewParseService(mongoStore, cfg)

	// Initialize cleanup service and scheduler
	retentionDays := cfg.Analyzer.DataRetentionDays
	if retentionDays <= 0 {
		retentionDays = 14 // Default 14-day retention
	}
	cleanupHour := cfg.Analyzer.CleanupScheduleHour
	if cleanupHour <= 0 || cleanupHour > 23 {
		cleanupHour = 2 // Default to 2 AM
	}
	cleanupService := service.NewCleanupService(mongoStore, retentionDays)
	cleanupScheduler := service.NewCleanupScheduler(cleanupService, cleanupHour)

	// Initialize handlers
	fileHandler := handler.NewFileHandler(fileService, parseService)
	eventHandler := handler.NewEventHandler(eventService)
	statsHandler := handler.NewStatsHandler(mongoStore, eventService)
	diagnosisHandler := handler.NewDiagnosisHandler(mongoStore, eventService)
	healthHandler := handler.NewHealthHandler(mongoStore)
	cleanupHandler := handler.NewCleanupHandler(cleanupService, cleanupScheduler)

	// Initialize WebSocket hub
	hub := websocket.NewHub(fileService, parseService)
	go hub.Run()

	// Start cleanup scheduler
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cleanupScheduler.Start(ctx)
	log.Println("Cleanup scheduler started (runs daily at 2 AM)")

	// Setup Gin router
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(middleware.Logging())
	router.Use(middleware.CORS())
	router.Use(gin.Recovery())

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Health endpoints
		v1.GET("/health", healthHandler.Health)
		v1.GET("/ready", healthHandler.Ready)
		v1.GET("/live", healthHandler.Live)
		v1.GET("/metrics", healthHandler.Metrics)

		// Cleanup endpoints
		cleanup := v1.Group("/cleanup")
		{
			cleanup.GET("/stats", cleanupHandler.GetStorageStats)
			cleanup.GET("/status", cleanupHandler.GetCleanupStatus)
			cleanup.POST("/run", cleanupHandler.TriggerCleanup)
			cleanup.POST("/dry-run", cleanupHandler.DryRunCleanup)
			cleanup.DELETE("/files/:id", cleanupHandler.CleanupFileByID)
			cleanup.POST("/scheduler/start", cleanupHandler.StartScheduler)
			cleanup.POST("/scheduler/stop", cleanupHandler.StopScheduler)
		}

		// File management
		files := v1.Group("/files")
		{
			files.GET("", fileHandler.ListFiles)
			files.POST("", fileHandler.CreateFile)
			files.POST("/upload", fileHandler.UploadFile)

			fileByID := files.Group("/:id")
			{
				fileByID.GET("", fileHandler.GetFile)
				fileByID.DELETE("", fileHandler.DeleteFile)
				fileByID.POST("/pause", fileHandler.PauseFile)
				fileByID.POST("/resume", fileHandler.ResumeFile)
				fileByID.POST("/parse", fileHandler.ParseFile)
				fileByID.GET("/progress", fileHandler.GetParseProgress)
				fileByID.POST("/cancel", fileHandler.CancelParse)

				// Events
				fileByID.GET("/events", eventHandler.ListEvents)
				fileByID.GET("/events/latest", eventHandler.GetLatestEvent)
				fileByID.GET("/events/count", eventHandler.CountEvents)
				fileByID.GET("/events/long-pause", eventHandler.GetLongPauseEvents)

				// Statistics
				fileByID.GET("/statistics", statsHandler.GetStatistics)
				fileByID.POST("/statistics/calculate", statsHandler.CalculateStatistics)

				// Diagnosis
				fileByID.GET("/diagnosis", diagnosisHandler.GetDiagnosis)
				fileByID.POST("/diagnosis/run", diagnosisHandler.RunDiagnosis)
			}
		}

		// Event by ID
		v1.GET("/events/:id", eventHandler.GetEvent)

		// WebSocket endpoint
		v1.GET("/ws", func(c *gin.Context) {
			websocketHandler(hub, c)
		})
	}

	// Serve embedded static files (frontend)
	staticFS, err := static.GetStaticFS()
	if err != nil {
		log.Printf("Warning: Failed to load static files: %v", err)
	} else {
		// Serve static assets
		router.GET("/assets/*filepath", func(c *gin.Context) {
			c.FileFromFS(c.Request.URL.Path, staticFS)
		})

		// Serve index.html for all non-API routes (SPA support)
		router.NoRoute(func(c *gin.Context) {
			// Don't serve index.html for API routes or WebSocket
			if len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api" {
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
				return
			}
			if c.Request.URL.Path == "/ws" {
				c.JSON(http.StatusNotFound, gin.H{"error": "websocket not available"})
				return
			}

			// Serve index.html for SPA routes
			indexHTML, err := static.GetIndexHTML()
			if err != nil {
				c.String(http.StatusInternalServerError, "Failed to load index.html")
				return
			}
			c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
		})
	}

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting GC Analyzer server on port %s", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Stop cleanup scheduler
	cleanupScheduler.Stop()
	log.Println("Cleanup scheduler stopped")

	// Give outstanding requests 30 seconds to complete
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// websocketHandler handles WebSocket connections
func websocketHandler(hub *websocket.Hub, c *gin.Context) {
	upgrader := websocket.GetUpgrader()
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Failed to upgrade WebSocket: %v", err)
		return
	}

	client := websocket.NewClient(hub, conn)
	hub.RegisterClient(client)

	// Start read and write pumps
	go client.WritePump()
	go client.ReadPump()
}
