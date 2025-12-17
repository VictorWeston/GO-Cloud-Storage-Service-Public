package handlers

import (
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go-cloud/internal/config"
	"go-cloud/internal/database"
	"go-cloud/internal/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// UploadHandler handles file upload operations
type UploadHandler struct {
	cfg *config.Config
}

// NewUploadHandler creates a new UploadHandler
func NewUploadHandler(cfg *config.Config) *UploadHandler {
	return &UploadHandler{cfg: cfg}
}

// Upload handles POST /api/v1/upload
func (h *UploadHandler) Upload(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Parse multipart form (limit to max file size + 10MB for metadata)
	maxSize := h.cfg.Storage.GetMaxFileSize() + (10 * 1024 * 1024)
	if err := r.ParseMultipartForm(maxSize); err != nil {
		log.Printf("Failed to parse multipart form: %v", err)
		respondError(w, http.StatusBadRequest, "Invalid multipart form data")
		return
	}

	// Get file from form
	file, header, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "File is required")
		return
	}
	defer file.Close()

	// Get optional folder_id from form
	var folderID *uuid.UUID
	if folderIDStr := r.FormValue("folder_id"); folderIDStr != "" {
		parsedID, err := uuid.Parse(folderIDStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "Invalid folder ID")
			return
		}
		folderID = &parsedID
	}

	// Validate file size
	if header.Size > h.cfg.Storage.GetMaxFileSize() {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("File size exceeds maximum of %d MB", h.cfg.Storage.MaxFileSizeMB))
		return
	}

	// Validate filename
	if header.Filename == "" {
		respondError(w, http.StatusBadRequest, "Filename is required")
		return
	}

	// Detect MIME type first
	mimeType := detectMimeType(header)

	// Validate file type
	if !ValidateFileType(mimeType, header.Filename) {
		respondError(w, http.StatusBadRequest, "File type not allowed")
		return
	}

	// Sanitize filename and create unique file ID
	fileID := uuid.New()
	ext := filepath.Ext(header.Filename)
	sanitizedFilename := sanitizeFilename(header.Filename)

	// Create user-specific directory (sandboxing)
	userDir := filepath.Join(h.cfg.Storage.Path, userID.String())
	if err := os.MkdirAll(userDir, 0755); err != nil {
		log.Printf("Failed to create user directory %s: %v", userDir, err)
		respondError(w, http.StatusInternalServerError, "Failed to create storage directory")
		return
	}

	// Create unique file path
	uniqueFilename := fmt.Sprintf("%s%s", fileID.String(), ext)
	filePath := filepath.Join(userDir, uniqueFilename)

	// Create destination file
	dst, err := os.Create(filePath)
	if err != nil {
		log.Printf("Failed to create file %s: %v", filePath, err)
		respondError(w, http.StatusInternalServerError, "Failed to create file")
		return
	}
	defer dst.Close()

	// Stream file to disk
	written, err := io.Copy(dst, file)
	if err != nil {
		log.Printf("Failed to write file %s: %v", filePath, err)
		os.Remove(filePath) // Clean up partial file
		respondError(w, http.StatusInternalServerError, "Failed to save file")
		return
	}

	// Save file metadata to database
	fileRecord, err := database.CreateFile(userID, sanitizedFilename, filePath, written, mimeType, folderID)
	if err != nil {
		log.Printf("Failed to save file metadata: %v", err)
		os.Remove(filePath) // Clean up file if database insert fails
		respondError(w, http.StatusInternalServerError, "Failed to save file metadata")
		return
	}

	log.Printf("File %s uploaded successfully by user %s", fileID, userID)
	respondJSON(w, http.StatusCreated, fileRecord)
}

// Download handles GET /api/v1/download/:file_id
func (h *UploadHandler) Download(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get file ID from URL parameter
	fileIDStr := chi.URLParam(r, "file_id")
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid file ID")
		return
	}

	// Get file metadata from database (with authorization check)
	fileRecord, err := database.GetFileByID(fileID, userID)
	if err != nil {
		if err.Error() == "file not found" {
			respondError(w, http.StatusNotFound, "File not found")
			return
		}
		log.Printf("Failed to get file %s: %v", fileID, err)
		respondError(w, http.StatusInternalServerError, "Failed to retrieve file")
		return
	}

	// Verify file path is within user's sandboxed directory (security check)
	userDir := filepath.Join(h.cfg.Storage.Path, userID.String())
	if !strings.HasPrefix(fileRecord.FilePath, userDir) {
		log.Printf("Security violation: file path %s is outside user directory %s", fileRecord.FilePath, userDir)
		respondError(w, http.StatusForbidden, "Access denied")
		return
	}

	// Open file
	file, err := os.Open(fileRecord.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("File %s not found on disk", fileRecord.FilePath)
			respondError(w, http.StatusNotFound, "File not found on disk")
			return
		}
		log.Printf("Failed to open file %s: %v", fileRecord.FilePath, err)
		respondError(w, http.StatusInternalServerError, "Failed to open file")
		return
	}
	defer file.Close()

	// Get file info for size
	fileInfo, err := file.Stat()
	if err != nil {
		log.Printf("Failed to stat file %s: %v", fileRecord.FilePath, err)
		respondError(w, http.StatusInternalServerError, "Failed to retrieve file info")
		return
	}

	// Set headers for download
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileRecord.Filename))
	w.Header().Set("Content-Type", fileRecord.MimeType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", fileInfo.Size()))

	// Stream file to client
	if _, err := io.Copy(w, file); err != nil {
		log.Printf("Failed to stream file %s: %v", fileRecord.FilePath, err)
		return
	}

	log.Printf("File %s downloaded by user %s", fileID, userID)
}

// Helper functions

// sanitizeFilename removes potentially dangerous characters from filename
func sanitizeFilename(filename string) string {
	// Remove path separators and null bytes
	filename = strings.ReplaceAll(filename, "/", "_")
	filename = strings.ReplaceAll(filename, "\\", "_")
	filename = strings.ReplaceAll(filename, "\x00", "")

	// Limit length
	if len(filename) > 255 {
		ext := filepath.Ext(filename)
		name := filename[:255-len(ext)]
		filename = name + ext
	}

	return filename
}

// detectMimeType detects MIME type from file header
func detectMimeType(header *multipart.FileHeader) string {
	// Get content type from header
	contentType := header.Header.Get("Content-Type")
	if contentType != "" {
		return contentType
	}

	// Fallback to extension-based detection
	ext := strings.ToLower(filepath.Ext(header.Filename))
	mimeTypes := map[string]string{
		".txt":  "text/plain",
		".html": "text/html",
		".css":  "text/css",
		".js":   "application/javascript",
		".json": "application/json",
		".xml":  "application/xml",
		".pdf":  "application/pdf",
		".zip":  "application/zip",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".gif":  "image/gif",
		".svg":  "image/svg+xml",
		".mp3":  "audio/mpeg",
		".mp4":  "video/mp4",
		".avi":  "video/x-msvideo",
	}

	if mimeType, ok := mimeTypes[ext]; ok {
		return mimeType
	}

	return "application/octet-stream"
}
