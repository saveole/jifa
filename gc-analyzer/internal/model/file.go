package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// FileStatus represents the current status of a file being monitored
type FileStatus string

const (
	FileStatusActive   FileStatus = "active"   // File is being actively monitored/parsed
	FileStatusPaused   FileStatus = "paused"   // Monitoring is paused
	FileStatusStopped  FileStatus = "stopped"  // Monitoring has stopped
	FileStatusParsing  FileStatus = "parsing"  // File is being parsed
	FileStatusComplete FileStatus = "completed" // Parsing completed
	FileStatusFailed   FileStatus = "failed"   // Parsing failed
)

// FileType represents the type of file
type FileType string

const (
	FileTypeGCLog FileType = "GC_LOG"
)

// File represents a GC log file being monitored or analyzed
// Corresponds to Jifa FileEntity
type File struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name         string             `bson:"name" json:"name"`
	Path         string             `bson:"path" json:"path"`
	Size         int64              `bson:"size" json:"size"`
	Type         FileType           `bson:"type" json:"type"`
	Status       FileStatus         `bson:"status" json:"status"`
	WatchOffset  int64              `bson:"watch_offset" json:"watch_offset"`
	LastModified time.Time          `bson:"last_modified" json:"last_modified"`
	Metadata     FileMetadata       `bson:"metadata" json:"metadata"`
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updated_at"`
}

// FileMetadata contains extracted metadata from the GC log
type FileMetadata struct {
	CollectorType string   `bson:"collector_type" json:"collector_type"` // G1, CMS, Parallel, etc.
	JDKVersion    string   `bson:"jdk_version" json:"jdk_version"`
	VMOptions     []string `bson:"vm_options" json:"vm_options"`
}

// ParseProgress represents the parsing progress of a file
type ParseProgress struct {
	TotalBytes            int64   `bson:"total_bytes" json:"total_bytes"`
	ParsedBytes           int64   `bson:"parsed_bytes" json:"parsed_bytes"`
	Percentage            int     `bson:"percentage" json:"percentage"`
	EventsParsed          int     `bson:"events_parsed" json:"events_parsed"`
	ElapsedSeconds        float64 `bson:"elapsed_seconds" json:"elapsed_seconds"`
	EstimatedRemainingSec float64 `bson:"estimated_remaining_seconds" json:"estimated_remaining_seconds"`
}

// NewFile creates a new File instance
func NewFile(name, path string) *File {
	now := time.Now()
	return &File{
		ID:          primitive.NewObjectID(),
		Name:        name,
		Path:        path,
		Type:        FileTypeGCLog,
		Status:      FileStatusActive,
		WatchOffset: 0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}
