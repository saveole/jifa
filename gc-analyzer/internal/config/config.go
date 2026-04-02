package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the GC analyzer
type Config struct {
	Server   ServerConfig
	MongoDB  MongoDBConfig
	Storage  StorageConfig
	Analyzer AnalyzerConfig
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// MongoDBConfig holds MongoDB connection configuration
type MongoDBConfig struct {
	URI            string
	Database       string
	ConnectTimeout time.Duration
}

// StorageConfig holds file storage configuration
type StorageConfig struct {
	Path string
}

// AnalyzerConfig holds GC analyzer specific configuration
type AnalyzerConfig struct {
	LongPauseThreshold      time.Duration // Default: 100ms
	FrequentGCThreshold     time.Duration // Default: 500ms (min interval)
	DataRetentionDays       int           // Default: 14 days
	CleanupScheduleHour     int           // Default: 2 (2 AM)
	MaxFileSizeForDirectParse int64        // Default: 10MB
}

// Load reads configuration from environment variables and .env file
func Load() (*Config, error) {
	// Load .env file if exists (ignore error if not found)
	_ = godotenv.Load()

	cfg := &Config{
		Server: ServerConfig{
			Port:         getEnv("SERVER_PORT", "8080"),
			ReadTimeout:  getDurationEnv("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getDurationEnv("SERVER_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:  getDurationEnv("SERVER_IDLE_TIMEOUT", 120*time.Second),
		},
		MongoDB: MongoDBConfig{
			URI:            getEnv("MONGODB_URI", "mongodb://localhost:27017"),
			Database:       getEnv("MONGODB_DATABASE", "gc_analyzer"),
			ConnectTimeout: getDurationEnv("MONGODB_CONNECT_TIMEOUT", 10*time.Second),
		},
		Storage: StorageConfig{
			Path: getEnv("STORAGE_PATH", "./data"),
		},
		Analyzer: AnalyzerConfig{
			LongPauseThreshold:      getDurationEnv("ANALYZER_LONG_PAUSE_THRESHOLD", 100*time.Millisecond),
			FrequentGCThreshold:     getDurationEnv("ANALYZER_FREQUENT_GC_THRESHOLD", 500*time.Millisecond),
			DataRetentionDays:       getIntEnv("ANALYZER_DATA_RETENTION_DAYS", 14),
			CleanupScheduleHour:     getIntEnv("ANALYZER_CLEANUP_SCHEDULE_HOUR", 2),
			MaxFileSizeForDirectParse: getInt64Env("ANALYZER_MAX_FILE_SIZE_DIRECT_PARSE", 10*1024*1024),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}

// Validate checks if all required configuration is present
func (c *Config) Validate() error {
	if c.MongoDB.URI == "" {
		return fmt.Errorf("MONGODB_URI is required")
	}
	if c.Storage.Path == "" {
		return fmt.Errorf("STORAGE_PATH is required")
	}
	return nil
}

// Helper functions for environment variable parsing

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getInt64Env(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
