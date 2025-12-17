package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"go-cloud/internal/auth"
	"go-cloud/internal/config"
	"go-cloud/internal/database"
	"go-cloud/internal/models"
)

// AuthHandler handles authentication-related requests
type AuthHandler struct {
	cfg *config.Config
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{cfg: cfg}
}

// Login handles POST /api/v1/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Validate input
	if req.Username == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "Username and password are required")
		return
	}

	// Get user from database
	user, err := database.GetUserByUsername(req.Username)
	if err != nil {
		log.Printf("Login failed for user %s: %v", req.Username, err)
		respondError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Verify password
	if err := auth.VerifyPassword(user.PasswordHash, req.Password); err != nil {
		log.Printf("Password verification failed for user %s", req.Username)
		respondError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Generate JWT access token
	accessToken, err := auth.GenerateJWT(
		user.UserID,
		user.Username,
		h.cfg.JWT.Secret,
		h.cfg.JWT.GetJWTExpiration(),
	)
	if err != nil {
		log.Printf("Failed to generate JWT for user %s: %v", req.Username, err)
		respondError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	// Generate refresh token
	refreshToken := auth.GenerateRefreshToken()
	refreshTokenHash := auth.HashRefreshToken(refreshToken)

	// Save refresh token to database
	expiresAt := time.Now().Add(h.cfg.JWT.GetRefreshExpiration())
	if err := database.SaveRefreshToken(user.UserID, refreshTokenHash, expiresAt); err != nil {
		log.Printf("Failed to save refresh token for user %s: %v", req.Username, err)
		// Continue anyway, user can still use access token
	}

	// Respond with tokens
	response := models.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(h.cfg.JWT.GetJWTExpiration().Seconds()),
		TokenType:    "Bearer",
	}

	respondJSON(w, http.StatusOK, response)
	log.Printf("User %s logged in successfully", req.Username)
}

// Refresh handles POST /api/v1/auth/refresh
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req models.RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Validate input
	if req.RefreshToken == "" {
		respondError(w, http.StatusBadRequest, "Refresh token is required")
		return
	}

	// Hash the provided refresh token
	tokenHash := auth.HashRefreshToken(req.RefreshToken)

	// Get refresh token from database
	storedToken, err := database.GetRefreshToken(tokenHash)
	if err != nil {
		log.Printf("Invalid refresh token: %v", err)
		respondError(w, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	// Check if token is expired
	if time.Now().After(storedToken.ExpiresAt) {
		respondError(w, http.StatusUnauthorized, "Refresh token expired")
		return
	}

	// Get user
	user, err := database.GetUserByID(storedToken.UserID)
	if err != nil {
		log.Printf("User not found for refresh token: %v", err)
		respondError(w, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	// Generate new JWT access token
	accessToken, err := auth.GenerateJWT(
		user.UserID,
		user.Username,
		h.cfg.JWT.Secret,
		h.cfg.JWT.GetJWTExpiration(),
	)
	if err != nil {
		log.Printf("Failed to generate JWT for user %s: %v", user.Username, err)
		respondError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	// Generate new refresh token
	newRefreshToken := auth.GenerateRefreshToken()
	newRefreshTokenHash := auth.HashRefreshToken(newRefreshToken)

	// Revoke old refresh token and save new one
	if err := database.RevokeRefreshToken(tokenHash); err != nil {
		log.Printf("Failed to revoke old refresh token: %v", err)
	}

	expiresAt := time.Now().Add(h.cfg.JWT.GetRefreshExpiration())
	if err := database.SaveRefreshToken(user.UserID, newRefreshTokenHash, expiresAt); err != nil {
		log.Printf("Failed to save new refresh token for user %s: %v", user.Username, err)
	}

	// Respond with new tokens
	response := models.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int64(h.cfg.JWT.GetJWTExpiration().Seconds()),
		TokenType:    "Bearer",
	}

	respondJSON(w, http.StatusOK, response)
	log.Printf("Tokens refreshed for user %s", user.Username)
}

// Helper functions
func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, statusCode int, message string) {
	respondJSON(w, statusCode, models.ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
	})
}
