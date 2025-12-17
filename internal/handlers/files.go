package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"go-cloud/internal/config"
	"go-cloud/internal/database"
	"go-cloud/internal/middleware"
	"go-cloud/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// FileHandler handles file-related requests
type FileHandler struct {
	cfg *config.Config
}

// NewFileHandler creates a new FileHandler
func NewFileHandler(cfg *config.Config) *FileHandler {
	return &FileHandler{cfg: cfg}
}

// ListFiles handles GET /api/v1/files
func (h *FileHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context (injected by auth middleware)
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get files from database
	files, err := database.GetFilesByUserID(userID)
	if err != nil {
		log.Printf("Failed to get files for user %s: %v", userID, err)
		respondError(w, http.StatusInternalServerError, "Failed to retrieve files")
		return
	}

	// If no files found, return empty array
	if files == nil {
		files = []models.File{}
	}

	// Respond with file list
	response := models.FileListResponse{
		Files: files,
		Count: len(files),
	}

	respondJSON(w, http.StatusOK, response)
}

// GetFile handles GET /api/v1/files/:file_id
func (h *FileHandler) GetFile(w http.ResponseWriter, r *http.Request) {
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

	// Get file from database
	file, err := database.GetFileByID(fileID, userID)
	if err != nil {
		if err == sql.ErrNoRows || err.Error() == "file not found" {
			respondError(w, http.StatusNotFound, "File not found")
			return
		}
		log.Printf("Failed to get file %s for user %s: %v", fileID, userID, err)
		respondError(w, http.StatusInternalServerError, "Failed to retrieve file")
		return
	}

	respondJSON(w, http.StatusOK, file)
}

// DeleteFile handles DELETE /api/v1/files/:file_id
func (h *FileHandler) DeleteFile(w http.ResponseWriter, r *http.Request) {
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

	// Soft delete the file (move to trash)
	if err := database.SoftDeleteFile(r.Context(), fileID, userID); err != nil {
		log.Printf("Failed to delete file %s: %v", fileID, err)
		respondError(w, http.StatusInternalServerError, "Failed to delete file")
		return
	}

	log.Printf("File %s moved to trash by user %s", fileID, userID)
	w.WriteHeader(http.StatusNoContent)
}
