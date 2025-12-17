package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestHashPassword(t *testing.T) {
	password := "testPassword123"

	hash, err := HashPassword(password)
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)

	// Hash should be different each time
	hash2, err := HashPassword(password)
	assert.NoError(t, err)
	assert.NotEqual(t, hash, hash2)
}

func TestVerifyPassword(t *testing.T) {
	password := "testPassword123"
	hash, _ := HashPassword(password)

	// Correct password
	err := VerifyPassword(hash, password)
	assert.NoError(t, err)

	// Incorrect password
	err = VerifyPassword(hash, "wrongPassword")
	assert.Error(t, err)
}

func TestGenerateJWT(t *testing.T) {
	userID := uuid.New()
	username := "testuser"
	secret := "test-secret-key-for-jwt-signing"
	expiration := time.Hour

	token, err := GenerateJWT(userID, username, secret, expiration)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestValidateJWT(t *testing.T) {
	userID := uuid.New()
	username := "testuser"
	secret := "test-secret-key-for-jwt-signing"
	expiration := time.Hour

	// Generate valid token
	token, err := GenerateJWT(userID, username, secret, expiration)
	assert.NoError(t, err)

	// Validate token
	claims, err := ValidateJWT(token, secret)
	assert.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, username, claims.Username)

	// Validate with wrong secret
	_, err = ValidateJWT(token, "wrong-secret")
	assert.Error(t, err)

	// Validate expired token
	expiredToken, _ := GenerateJWT(userID, username, secret, -time.Hour)
	_, err = ValidateJWT(expiredToken, secret)
	assert.Error(t, err)
}

func TestGenerateRefreshToken(t *testing.T) {
	token1 := GenerateRefreshToken()
	token2 := GenerateRefreshToken()

	assert.NotEmpty(t, token1)
	assert.NotEmpty(t, token2)
	assert.NotEqual(t, token1, token2)

	// Should be valid UUID format
	_, err := uuid.Parse(token1)
	assert.NoError(t, err)
}

func TestHashRefreshToken(t *testing.T) {
	token := "test-refresh-token-12345"

	hash1 := HashRefreshToken(token)
	hash2 := HashRefreshToken(token)

	assert.NotEmpty(t, hash1)
	assert.Equal(t, hash1, hash2) // Same input should produce same hash
	assert.NotEqual(t, token, hash1)
	assert.Len(t, hash1, 64) // SHA-256 produces 64 character hex string
}
