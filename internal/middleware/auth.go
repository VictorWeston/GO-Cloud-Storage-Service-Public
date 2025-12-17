package middleware

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"strings"

	"go-cloud/internal/auth"
	"go-cloud/internal/config"
	"go-cloud/internal/database"
	"go-cloud/internal/models"

	"github.com/google/uuid"
)

// ContextKey is a custom type for context keys to avoid collisions
type ContextKey string

const (
	// UserIDKey is the context key for storing user ID
	UserIDKey ContextKey = "user_id"
	// UsernameKey is the context key for storing username
	UsernameKey ContextKey = "username"
)

// AuthMiddleware validates JWT tokens and injects user information into the request context
type AuthMiddleware struct {
	cfg *config.Config
}

// NewAuthMiddleware creates a new AuthMiddleware
func NewAuthMiddleware(cfg *config.Config) *AuthMiddleware {
	return &AuthMiddleware{cfg: cfg}
}

// RequireAuth is the middleware function that enforces authentication
// Supports both JWT (Bearer token) and API Key (X-API-Key header) authentication
func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check for API Key first (service accounts)
		apiKey := r.Header.Get("X-API-Key")
		if apiKey != "" {
			// Authenticate using API key
			user, err := database.GetUserByAPIKey(apiKey)
			if err != nil {
				if err == sql.ErrNoRows {
					respondUnauthorized(w, "Invalid API key")
					return
				}
				log.Printf("API key validation failed: %v", err)
				respondUnauthorized(w, "Authentication failed")
				return
			}

			// Verify it's a service account
			if user.Type != "service" {
				respondUnauthorized(w, "Invalid API key")
				return
			}

			// Inject user information into request context
			ctx := context.WithValue(r.Context(), UserIDKey, user.UserID)
			ctx = context.WithValue(ctx, UsernameKey, user.Username)

			// Call the next handler
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		// Fall back to JWT authentication (regular users)
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondUnauthorized(w, "Missing authorization header or API key")
			return
		}

		// Check for Bearer token format
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			respondUnauthorized(w, "Invalid authorization header format")
			return
		}

		tokenString := parts[1]

		// Validate JWT token
		claims, err := auth.ValidateJWT(tokenString, m.cfg.JWT.Secret)
		if err != nil {
			log.Printf("JWT validation failed: %v", err)
			respondUnauthorized(w, "Invalid or expired token")
			return
		}

		// Inject user information into request context
		ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, UsernameKey, claims.Username)

		// Call the next handler with the enriched context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUserID extracts the user ID from the request context
func GetUserID(ctx context.Context) (uuid.UUID, error) {
	userID, ok := ctx.Value(UserIDKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, http.ErrNoCookie
	}
	return userID, nil
}

// GetUsername extracts the username from the request context
func GetUsername(ctx context.Context) (string, error) {
	username, ok := ctx.Value(UsernameKey).(string)
	if !ok {
		return "", http.ErrNoCookie
	}
	return username, nil
}

// Helper function to respond with 401 Unauthorized
func respondUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)

	response := models.ErrorResponse{
		Error:   "Unauthorized",
		Message: message,
	}

	// Use a simple JSON encoder
	w.Write([]byte(`{"error":"` + response.Error + `","message":"` + response.Message + `"}`))
}
