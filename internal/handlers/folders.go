package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"go-cloud/internal/database"
	"go-cloud/internal/middleware"
	"go-cloud/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type FolderHandler struct{}

func NewFolderHandler() *FolderHandler {
	return &FolderHandler{}
}

// CreateFolder handles POST /api/v1/folders
func (h *FolderHandler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var req models.CreateFolderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.FolderName == "" {
		respondError(w, http.StatusBadRequest, "Folder name is required")
		return
	}

	// Verify parent folder exists if specified
	if req.ParentFolderID != nil {
		_, err := database.GetFolderByID(r.Context(), *req.ParentFolderID, userID)
		if err != nil {
			respondError(w, http.StatusNotFound, "Parent folder not found")
			return
		}
	}

	folder := &models.Folder{
		FolderID:       uuid.New(),
		UserID:         userID,
		ParentFolderID: req.ParentFolderID,
		FolderName:     req.FolderName,
	}

	if err := database.CreateFolder(r.Context(), folder); err != nil {
		log.Printf("Error creating folder: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to create folder")
		return
	}

	respondJSON(w, http.StatusCreated, folder)
}

// ListFolders handles GET /api/v1/folders
func (h *FolderHandler) ListFolders(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	folders, err := database.ListRootFolders(r.Context(), userID)
	if err != nil {
		log.Printf("Error listing folders: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to list folders")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"folders": folders,
		"count":   len(folders),
	})
}

// GetFolderContents handles GET /api/v1/folders/{id}
func (h *FolderHandler) GetFolderContents(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	folderIDStr := chi.URLParam(r, "id")

	var folderID *uuid.UUID
	if folderIDStr != "root" {
		id, err := uuid.Parse(folderIDStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "Invalid folder ID")
			return
		}
		folderID = &id
	}

	contents, err := database.GetFolderContents(r.Context(), userID, folderID)
	if err != nil {
		log.Printf("Error getting folder contents: %v", err)
		respondError(w, http.StatusNotFound, "Folder not found")
		return
	}

	respondJSON(w, http.StatusOK, contents)
}

// RenameFolder handles PUT /api/v1/folders/{id}
func (h *FolderHandler) RenameFolder(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	folderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid folder ID")
		return
	}

	var req models.RenameFolderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.FolderName == "" {
		respondError(w, http.StatusBadRequest, "Folder name is required")
		return
	}

	if err := database.RenameFolder(r.Context(), folderID, userID, req.FolderName); err != nil {
		log.Printf("Error renaming folder: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to rename folder")
		return
	}

	folder, err := database.GetFolderByID(r.Context(), folderID, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Folder renamed but failed to retrieve")
		return
	}

	respondJSON(w, http.StatusOK, folder)
}

// DeleteFolder handles DELETE /api/v1/folders/{id}
func (h *FolderHandler) DeleteFolder(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	folderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid folder ID")
		return
	}

	if err := database.SoftDeleteFolder(r.Context(), folderID, userID); err != nil {
		log.Printf("Error deleting folder: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to delete folder")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetFolderPath handles GET /api/v1/folders/{id}/path
func (h *FolderHandler) GetFolderPath(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	folderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid folder ID")
		return
	}

	path, err := database.GetFolderPath(r.Context(), folderID, userID)
	if err != nil {
		log.Printf("Error getting folder path: %v", err)
		respondError(w, http.StatusNotFound, "Folder not found")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"folder_id": folderID.String(),
		"path":      path,
	})
}

// MoveFile handles POST /api/v1/files/{id}/move
func (h *FolderHandler) MoveFile(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid file ID")
		return
	}

	var req models.MoveFileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := database.MoveFile(r.Context(), fileID, userID, req.FolderID); err != nil {
		log.Printf("Error moving file: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to move file")
		return
	}

	file, err := database.GetFileByID(fileID, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "File moved but failed to retrieve")
		return
	}

	respondJSON(w, http.StatusOK, file)
}

// StarFile handles POST /api/v1/files/{id}/star
func (h *FolderHandler) StarFile(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid file ID")
		return
	}

	var req struct {
		Starred bool `json:"starred"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := database.StarFile(r.Context(), fileID, userID, req.Starred); err != nil {
		log.Printf("Error starring file: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to star file")
		return
	}

	file, err := database.GetFileByID(fileID, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "File starred but failed to retrieve")
		return
	}

	respondJSON(w, http.StatusOK, file)
}

// ListRecentFiles handles GET /api/v1/files/recent
func (h *FolderHandler) ListRecentFiles(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	files, err := database.ListRecentFiles(r.Context(), userID, 50)
	if err != nil {
		log.Printf("Error listing recent files: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to list recent files")
		return
	}

	respondJSON(w, http.StatusOK, models.FileListResponse{
		Files: files,
		Count: len(files),
	})
}

// ListStarredFiles handles GET /api/v1/files/starred
func (h *FolderHandler) ListStarredFiles(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	files, err := database.ListStarredFiles(r.Context(), userID)
	if err != nil {
		log.Printf("Error listing starred files: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to list starred files")
		return
	}

	respondJSON(w, http.StatusOK, models.FileListResponse{
		Files: files,
		Count: len(files),
	})
}

// ListTrash handles GET /api/v1/trash
func (h *FolderHandler) ListTrash(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	files, err := database.ListDeletedFiles(r.Context(), userID)
	if err != nil {
		log.Printf("Error listing deleted files: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to list trash")
		return
	}

	folders, err := database.ListDeletedFolders(r.Context(), userID)
	if err != nil {
		log.Printf("Error listing deleted folders: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to list trash")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"files":   files,
		"folders": folders,
		"count":   len(files) + len(folders),
	})
}

// RestoreFile handles POST /api/v1/trash/files/{id}/restore
func (h *FolderHandler) RestoreFile(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid file ID")
		return
	}

	if err := database.RestoreFile(r.Context(), fileID, userID); err != nil {
		log.Printf("Error restoring file: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to restore file")
		return
	}

	file, err := database.GetFileByID(fileID, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "File restored but failed to retrieve")
		return
	}

	respondJSON(w, http.StatusOK, file)
}

// RestoreFolder handles POST /api/v1/trash/folders/{id}/restore
func (h *FolderHandler) RestoreFolder(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	folderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid folder ID")
		return
	}

	if err := database.RestoreFolder(r.Context(), folderID, userID); err != nil {
		log.Printf("Error restoring folder: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to restore folder")
		return
	}

	folder, err := database.GetFolderByID(r.Context(), folderID, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Folder restored but failed to retrieve")
		return
	}

	respondJSON(w, http.StatusOK, folder)
}

// PermanentlyDeleteFile handles DELETE /api/v1/trash/files/{id}
func (h *FolderHandler) PermanentlyDeleteFile(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	fileID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid file ID")
		return
	}

	file, err := database.GetFileByID(fileID, userID)
	if err != nil || !file.Deleted {
		respondError(w, http.StatusNotFound, "File not found in trash")
		return
	}

	if err := database.DeleteFile(fileID, userID); err != nil {
		log.Printf("Error permanently deleting file: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to delete file")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// PermanentlyDeleteFolder handles DELETE /api/v1/trash/folders/{id}
func (h *FolderHandler) PermanentlyDeleteFolder(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	folderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid folder ID")
		return
	}

	if err := database.PermanentlyDeleteFolder(r.Context(), folderID, userID); err != nil {
		log.Printf("Error permanently deleting folder: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to delete folder")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// SearchFiles handles GET /api/v1/files/search
func (h *FolderHandler) SearchFiles(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	query := r.URL.Query().Get("q")
	if query == "" {
		respondError(w, http.StatusBadRequest, "Search query required")
		return
	}

	files, err := database.SearchFiles(r.Context(), userID, query, 50, 0)
	if err != nil {
		log.Printf("Error searching files: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to search files")
		return
	}

	respondJSON(w, http.StatusOK, models.FileListResponse{
		Files: files,
		Count: len(files),
	})
}
