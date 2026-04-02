package handler

import (
	"io"
	"net/http"

	"gc-analyzer/internal/model"
	"gc-analyzer/internal/service"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// FileHandler handles file-related API endpoints
type FileHandler struct {
	fileService  *service.FileService
	parseService *service.ParseService
}

// NewFileHandler creates a new FileHandler
func NewFileHandler(fileService *service.FileService, parseService *service.ParseService) *FileHandler {
	return &FileHandler{
		fileService:  fileService,
		parseService: parseService,
	}
}

// ListFiles handles GET /api/v1/files
// @Summary List all files
// @Description Get a list of all files with optional status filter
// @Tags files
// @Param status query string false "Filter by status (active, paused, stopped, parsing, completed, failed)"
// @Success 200 {array} model.File
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/files [get]
func (h *FileHandler) ListFiles(c *gin.Context) {
	status := c.Query("status")

	files, err := h.fileService.ListFiles(c.Request.Context(), model.FileStatus(status))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	if files == nil {
		files = []model.File{}
	}

	c.JSON(http.StatusOK, files)
}

// GetFile handles GET /api/v1/files/:id
// @Summary Get file by ID
// @Description Get a single file by its ID
// @Tags files
// @Param id path string true "File ID"
// @Success 200 {object} model.File
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/files/{id} [get]
func (h *FileHandler) GetFile(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	file, err := h.fileService.GetFile(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "File not found"})
		return
	}

	c.JSON(http.StatusOK, file)
}

// CreateFileRequest represents the request body for creating a file
type CreateFileRequest struct {
	Name string `json:"name" binding:"required"`
	Path string `json:"path" binding:"required"`
}

// CreateFile handles POST /api/v1/files
// @Summary Create a new file
// @Description Create a new file record for monitoring
// @Tags files
// @Param request body CreateFileRequest true "File creation request"
// @Success 201 {object} model.File
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/files [post]
func (h *FileHandler) CreateFile(c *gin.Context) {
	var req CreateFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	file, err := h.fileService.CreateFile(c.Request.Context(), req.Name, req.Path)
	if err != nil {
		if err == service.ErrFileAlreadyExists {
			c.JSON(http.StatusConflict, ErrorResponse{Error: "File already exists"})
			return
		}
		if err == service.ErrInvalidFilePath {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file path"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, file)
}

// UploadFile handles POST /api/v1/files/upload
// @Summary Upload a file
// @Description Upload a GC log file for analysis
// @Tags files
// @Param file formData file true "GC log file"
// @Param name formData string false "File name (defaults to uploaded filename)"
// @Success 201 {object} model.File
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/files/upload [post]
func (h *FileHandler) UploadFile(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "No file provided"})
		return
	}
	defer file.Close()

	// Read file content
	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to read file"})
		return
	}

	// Get file name
	name := c.PostForm("name")
	if name == "" {
		name = header.Filename
	}

	// Upload file
	createdFile, err := h.fileService.UploadFile(c.Request.Context(), name, data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createdFile)
}

// DeleteFile handles DELETE /api/v1/files/:id
// @Summary Delete a file
// @Description Delete a file and stop monitoring
// @Tags files
// @Param id path string true "File ID"
// @Success 204 "No Content"
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/files/{id} [delete]
func (h *FileHandler) DeleteFile(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	if err := h.fileService.DeleteFile(c.Request.Context(), id); err != nil {
		if err == service.ErrFileNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "File not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// PauseFile handles POST /api/v1/files/:id/pause
// @Summary Pause file monitoring
// @Description Pause monitoring of a file
// @Tags files
// @Param id path string true "File ID"
// @Success 200 {object} model.File
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/files/{id}/pause [post]
func (h *FileHandler) PauseFile(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	if err := h.fileService.PauseFile(c.Request.Context(), id); err != nil {
		if err == service.ErrFileNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "File not found"})
			return
		}
		if err == service.ErrFileNotActive {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "File is not active"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	// Return updated file
	file, _ := h.fileService.GetFile(c.Request.Context(), id)
	c.JSON(http.StatusOK, file)
}

// ResumeFile handles POST /api/v1/files/:id/resume
// @Summary Resume file monitoring
// @Description Resume monitoring of a paused file
// @Tags files
// @Param id path string true "File ID"
// @Success 200 {object} model.File
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/files/{id}/resume [post]
func (h *FileHandler) ResumeFile(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	if err := h.fileService.ResumeFile(c.Request.Context(), id); err != nil {
		if err == service.ErrFileNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "File not found"})
			return
		}
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	// Return updated file
	file, _ := h.fileService.GetFile(c.Request.Context(), id)
	c.JSON(http.StatusOK, file)
}

// ParseFile handles POST /api/v1/files/:id/parse
// @Summary Parse a file
// @Description Start parsing a file for GC events
// @Tags files
// @Param id path string true "File ID"
// @Success 202 "Accepted"
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /api/v1/files/{id}/parse [post]
func (h *FileHandler) ParseFile(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	// Check if file exists
	_, err = h.fileService.GetFile(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "File not found"})
		return
	}

	// Start parsing
	err = h.parseService.ParseFile(c.Request.Context(), id, nil)
	if err != nil {
		if err == service.ErrParseInProgress {
			c.JSON(http.StatusConflict, ErrorResponse{Error: "Parse already in progress"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.Status(http.StatusAccepted)
}

// GetParseProgress handles GET /api/v1/files/:id/progress
// @Summary Get parse progress
// @Description Get the parsing progress for a file
// @Tags files
// @Param id path string true "File ID"
// @Success 200 {object} service.ParseProgress
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/files/{id}/progress [get]
func (h *FileHandler) GetParseProgress(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	progress := h.parseService.GetProgress(id)
	if progress == nil {
		c.JSON(http.StatusOK, gin.H{"status": "idle"})
		return
	}

	c.JSON(http.StatusOK, progress)
}

// CancelParse handles POST /api/v1/files/:id/cancel
// @Summary Cancel parsing
// @Description Cancel an ongoing parse operation
// @Tags files
// @Param id path string true "File ID"
// @Success 200 "OK"
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/files/{id}/cancel [post]
func (h *FileHandler) CancelParse(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid file ID"})
		return
	}

	if err := h.parseService.CancelParse(id); err != nil {
		if err == service.ErrParseNotInProgress {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "No parse in progress"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.Status(http.StatusOK)
}
