package main

import (
	"log"

	"gc-analyzer/internal/config"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("Starting GC Analyzer on port %s", cfg.Server.Port)
	log.Printf("MongoDB URI: %s", cfg.MongoDB.URI)
	log.Printf("Storage path: %s", cfg.Storage.Path)
}
