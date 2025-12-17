package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-cloud/internal/auth"
	"go-cloud/internal/config"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAuthMiddleware_RequireAuth_ValidToken(t *testing.T) {
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret:          "test-secret-key",
			ExpirationHours: 24,
		},
	}

	middleware := NewAuthMiddleware(cfg)

	// Generate a valid token
	userID := uuid.New()
	username := "testuser"
	token, _ := auth.GenerateJWT(userID, username, cfg.JWT.Secret, time.Hour)

	// Create request with valid token
	req := httptest.NewRequest(http.MethodGet, "/api/v1/files", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	// Mock next handler
	nextCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		
		// Verify user ID was injected into context
		ctxUserID, err := GetUserID(r.Context())
		assert.NoError(t, err)
		assert.Equal(t, userID, ctxUserID)

		// Verify username was injected
		ctxUsername, err := GetUsername(r.Context())
		assert.NoError(t, err)
		assert.Equal(t, username, ctxUsername)
	})

	// Execute middleware
	middleware.RequireAuth(nextHandler).ServeHTTP(w, req)

	assert.True(t, nextCalled)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuthMiddleware_RequireAuth_MissingToken(t *testing.T) {
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret:          "test-secret-key",
			ExpirationHours: 24,
		},
	}

	middleware := NewAuthMiddleware(cfg)

	// Create request without token
	req := httptest.NewRequest(http.MethodGet, "/api/v1/files", nil)
	w := httptest.NewRecorder()

	// Mock next handler (should not be called)
	nextCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	// Execute middleware
	middleware.RequireAuth(nextHandler).ServeHTTP(w, req)

	assert.False(t, nextCalled)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddleware_RequireAuth_InvalidToken(t *testing.T) {
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret:          "test-secret-key",
			ExpirationHours: 24,
		},
	}

	middleware := NewAuthMiddleware(cfg)

	// Create request with invalid token
	req := httptest.NewRequest(http.MethodGet, "/api/v1/files", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	w := httptest.NewRecorder()

	// Mock next handler (should not be called)
	nextCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	// Execute middleware
	middleware.RequireAuth(nextHandler).ServeHTTP(w, req)

	assert.False(t, nextCalled)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddleware_RequireAuth_ExpiredToken(t *testing.T) {
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret:          "test-secret-key",
			ExpirationHours: 24,
		},
	}

	middleware := NewAuthMiddleware(cfg)

	// Generate an expired token
	userID := uuid.New()
	username := "testuser"
	token, _ := auth.GenerateJWT(userID, username, cfg.JWT.Secret, -time.Hour)

	// Create request with expired token
	req := httptest.NewRequest(http.MethodGet, "/api/v1/files", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	// Mock next handler (should not be called)
	nextCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	// Execute middleware
	middleware.RequireAuth(nextHandler).ServeHTTP(w, req)

	assert.False(t, nextCalled)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestGetUserID_Success(t *testing.T) {
	userID := uuid.New()
	ctx := context.WithValue(context.Background(), UserIDKey, userID)

	result, err := GetUserID(ctx)
	assert.NoError(t, err)
	assert.Equal(t, userID, result)
}

func TestGetUserID_NotFound(t *testing.T) {
	ctx := context.Background()

	result, err := GetUserID(ctx)
	assert.Error(t, err)
	assert.Equal(t, uuid.Nil, result)
}

func TestGetUsername_Success(t *testing.T) {
	username := "testuser"
	ctx := context.WithValue(context.Background(), UsernameKey, username)

	result, err := GetUsername(ctx)
	assert.NoError(t, err)
	assert.Equal(t, username, result)
}

func TestGetUsername_NotFound(t *testing.T) {
	ctx := context.Background()

	result, err := GetUsername(ctx)
	assert.Error(t, err)
	assert.Equal(t, "", result)
}
