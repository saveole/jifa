package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gc-analyzer/internal/config"
	"gc-analyzer/internal/model"
	"gc-analyzer/internal/store"
	"gc-analyzer/internal/watcher"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Common errors
var (
	ErrFileNotFound      = errors.New("file not found")
	ErrFileAlreadyExists = errors.New("file already exists")
	ErrInvalidFilePath   = errors.New("invalid file path")
	ErrFileNotActive     = errors.New("file is not active")
)

// FileService provides file management operations
type FileService struct {
	store    *store.MongoDB
	cfg      *config.Config
	watchers map[primitive.ObjectID]*watcher.LogWatcher
	mu       sync.RWMutex
}

// NewFileService creates a new FileService
func NewFileService(store *store.MongoDB, cfg *config.Config) *FileService {
	return &FileService{
		store:    store,
		cfg:      cfg,
		watchers: make(map[primitive.ObjectID]*watcher.LogWatcher),
	}
}

// CreateFile creates a new file record
func (s *FileService) CreateFile(ctx context.Context, name, path string) (*model.File, error) {
	// Validate path
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, ErrInvalidFilePath
	}

	// Check if file already exists
	if existing, _ := s.store.GetFileByPath(ctx, path); existing != nil {
		return nil, ErrFileAlreadyExists
	}

	// Get file info
	fileInfo, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	file := model.NewFile(name, path)
	file.Size = fileInfo.Size()
	file.LastModified = fileInfo.ModTime()

	if err := s.store.CreateFile(ctx, file); err != nil {
		return nil, err
	}

	return file, nil
}

// GetFile retrieves a file by ID
func (s *FileService) GetFile(ctx context.Context, id primitive.ObjectID) (*model.File, error) {
	file, err := s.store.GetFile(ctx, id)
	if err != nil {
		return nil, ErrFileNotFound
	}
	return file, nil
}

// ListFiles lists all files with optional status filter
func (s *FileService) ListFiles(ctx context.Context, status model.FileStatus) ([]model.File, error) {
	return s.store.ListFiles(ctx, status)
}

// UpdateFile updates a file
func (s *FileService) UpdateFile(ctx context.Context, file *model.File) error {
	return s.store.UpdateFile(ctx, file)
}

// DeleteFile deletes a file and stops monitoring
func (s *FileService) DeleteFile(ctx context.Context, id primitive.ObjectID) error {
	// Stop watcher if active
	s.stopWatcher(id)

	return s.store.DeleteFile(ctx, id)
}

// PauseFile pauses file monitoring
func (s *FileService) PauseFile(ctx context.Context, id primitive.ObjectID) error {
	file, err := s.store.GetFile(ctx, id)
	if err != nil {
		return ErrFileNotFound
	}

	if file.Status != model.FileStatusActive {
		return ErrFileNotActive
	}

	s.stopWatcher(id)
	return s.store.UpdateFileStatus(ctx, id, model.FileStatusPaused)
}

// ResumeFile resumes file monitoring
func (s *FileService) ResumeFile(ctx context.Context, id primitive.ObjectID) error {
	file, err := s.store.GetFile(ctx, id)
	if err != nil {
		return ErrFileNotFound
	}

	if file.Status != model.FileStatusPaused {
		return errors.New("file is not paused")
	}

	// Start watcher
	if err := s.startWatcher(ctx, file); err != nil {
		return err
	}

	return s.store.UpdateFileStatus(ctx, id, model.FileStatusActive)
}

// GetFileWatcher gets the watcher for a file
func (s *FileService) GetFileWatcher(id primitive.ObjectID) *watcher.LogWatcher {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.watchers[id]
}

// StartAllWatchers starts watchers for all active files
func (s *FileService) StartAllWatchers(ctx context.Context) error {
	files, err := s.store.ListFiles(ctx, model.FileStatusActive)
	if err != nil {
		return err
	}

	for _, file := range files {
		if err := s.startWatcher(ctx, &file); err != nil {
			// Log error but continue
			continue
		}
	}

	return nil
}

// StopAllWatchers stops all active watchers
func (s *FileService) StopAllWatchers() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for id, w := range s.watchers {
		w.Stop()
		delete(s.watchers, id)
	}
}

// startWatcher starts a watcher for a file
func (s *FileService) startWatcher(ctx context.Context, file *model.File) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if watcher already exists
	if _, exists := s.watchers[file.ID]; exists {
		return nil
	}

	// Create events channel
	events := make(chan string, 1000)

	// Create watcher with tail from end mode
	w, err := watcher.NewLogWatcher(
		file.Path,
		events,
		watcher.WithTailFromEnd(),
		watcher.WithDebounce(100*time.Millisecond),
		watcher.WithBackpressureMode(watcher.BackpressureDropOldest),
	)
	if err != nil {
		return err
	}

	s.watchers[file.ID] = w

	// Start goroutine to process events
	go s.processWatcherEvents(ctx, file.ID, events)

	return nil
}

// processWatcherEvents processes events from the watcher
func (s *FileService) processWatcherEvents(ctx context.Context, fileID primitive.ObjectID, events <-chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case line, ok := <-events:
			if !ok {
				return
			}
			// Process the line (could parse and store events)
			_ = line // For now, just consume the events
		}
	}
}

// stopWatcher stops a watcher for a file
func (s *FileService) stopWatcher(id primitive.ObjectID) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if w, exists := s.watchers[id]; exists {
		w.Stop()
		delete(s.watchers, id)
	}
}

// UploadFile handles file upload for historical analysis
func (s *FileService) UploadFile(ctx context.Context, name string, data []byte) (*model.File, error) {
	// Create storage directory if not exists
	storagePath := s.cfg.Storage.Path
	if err := os.MkdirAll(storagePath, 0755); err != nil {
		return nil, err
	}

	// Generate unique filename
	fileName := primitive.NewObjectID().Hex() + "_" + name
	filePath := filepath.Join(storagePath, fileName)

	// Write file
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return nil, err
	}

	// Create file record
	file, err := s.CreateFile(ctx, name, filePath)
	if err != nil {
		// Clean up file on error
		os.Remove(filePath)
		return nil, err
	}

	return file, nil
}
