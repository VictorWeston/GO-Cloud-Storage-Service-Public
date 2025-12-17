package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"

	"go-cloud/internal/database"
	"go-cloud/internal/middleware"
	"go-cloud/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type ServiceAccountHandler struct{}

func NewServiceAccountHandler() *ServiceAccountHandler {
	return &ServiceAccountHandler{}
}

// GenerateAPIKey creates a cryptographically secure random API key
func GenerateAPIKey() (string, error) {
	b := make([]byte, 32) // 256 bits
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "sk_" + base64.URLEncoding.EncodeToString(b), nil
}

// CreateServiceAccount handles POST /api/v1/service-accounts
func (h *ServiceAccountHandler) CreateServiceAccount(w http.ResponseWriter, r *http.Request) {
	// Only regular users can create service accounts (verified by JWT middleware)
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var req models.CreateServiceAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Username == "" {
		respondError(w, http.StatusBadRequest, "Username is required")
		return
	}

	// Generate API key
	apiKey, err := GenerateAPIKey()
	if err != nil {
		log.Printf("Failed to generate API key: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to generate API key")
		return
	}

	// Create service account
	serviceAccount, err := database.CreateServiceAccount(req.Username, req.Email, apiKey)
	if err != nil {
		log.Printf("Failed to create service account: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to create service account")
		return
	}

	log.Printf("Service account created: %s by user %s", serviceAccount.Username, userID)

	// Return response with API key (only shown once)
	response := models.CreateServiceAccountResponse{
		UserID:    serviceAccount.UserID,
		Username:  serviceAccount.Username,
		APIKey:    apiKey,
		CreatedAt: serviceAccount.CreatedAt,
	}

	respondJSON(w, http.StatusCreated, response)
}

// ListServiceAccounts handles GET /api/v1/service-accounts
func (h *ServiceAccountHandler) ListServiceAccounts(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Query all service accounts (in production, you might want to filter by creator)
	query := `SELECT user_id, username, email, type, created_at, updated_at 
	          FROM cloudusers WHERE type = 'service' ORDER BY created_at DESC`

	rows, err := database.DB.Query(query)
	if err != nil {
		log.Printf("Failed to list service accounts: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to list service accounts")
		return
	}
	defer rows.Close()

	var accounts []models.User
	for rows.Next() {
		var account models.User
		err := rows.Scan(
			&account.UserID,
			&account.Username,
			&account.Email,
			&account.Type,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		if err != nil {
			log.Printf("Failed to scan service account: %v", err)
			continue
		}
		accounts = append(accounts, account)
	}

	log.Printf("User %s listed %d service accounts", userID, len(accounts))
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"service_accounts": accounts,
		"count":            len(accounts),
	})
}

// DeleteServiceAccount handles DELETE /api/v1/service-accounts/{id}
func (h *ServiceAccountHandler) DeleteServiceAccount(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	serviceAccountID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service account ID")
		return
	}

	// Verify it's a service account
	query := `DELETE FROM cloudusers WHERE user_id = $1 AND type = 'service'`
	result, err := database.DB.Exec(query, serviceAccountID)
	if err != nil {
		log.Printf("Failed to delete service account: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to delete service account")
		return
	}

	rows, err := result.RowsAffected()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to delete service account")
		return
	}

	if rows == 0 {
		respondError(w, http.StatusNotFound, "Service account not found")
		return
	}

	log.Printf("Service account %s deleted by user %s", serviceAccountID, userID)
	w.WriteHeader(http.StatusNoContent)
}

// RegenerateAPIKey handles POST /api/v1/service-accounts/{id}/regenerate
func (h *ServiceAccountHandler) RegenerateAPIKey(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		respondError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	serviceAccountID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service account ID")
		return
	}

	// Generate new API key
	newAPIKey, err := GenerateAPIKey()
	if err != nil {
		log.Printf("Failed to generate new API key: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to generate API key")
		return
	}

	// Update service account
	query := `UPDATE cloudusers 
	          SET service_api_key = $1, updated_at = NOW() 
	          WHERE user_id = $2 AND type = 'service'
	          RETURNING user_id, username, email, created_at, updated_at`

	var account models.User
	err = database.DB.QueryRow(query, newAPIKey, serviceAccountID).Scan(
		&account.UserID,
		&account.Username,
		&account.Email,
		&account.CreatedAt,
		&account.UpdatedAt,
	)

	if err != nil {
		log.Printf("Failed to regenerate API key: %v", err)
		respondError(w, http.StatusNotFound, "Service account not found")
		return
	}

	log.Printf("API key regenerated for service account %s by user %s", serviceAccountID, userID)

	// Return new API key (only shown once)
	response := models.CreateServiceAccountResponse{
		UserID:    account.UserID,
		Username:  account.Username,
		APIKey:    newAPIKey,
		CreatedAt: account.CreatedAt,
	}

	respondJSON(w, http.StatusOK, response)
}
