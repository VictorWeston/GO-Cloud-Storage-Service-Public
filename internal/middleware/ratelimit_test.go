package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRateLimiter_Allow(t *testing.T) {
	limiter := NewRateLimiter(10, 20) // 10 req/sec, burst 20

	req := httptest.NewRequest(http.MethodGet, "/api/v1/files", nil)
	req.RemoteAddr = "192.168.1.1:12345"

	// First request should pass
	w := httptest.NewRecorder()
	nextCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	limiter.Limit(nextHandler).ServeHTTP(w, req)
	assert.True(t, nextCalled)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRateLimiter_Exceed(t *testing.T) {
	limiter := NewRateLimiter(1, 2) // 1 req/sec, burst 2

	req := httptest.NewRequest(http.MethodGet, "/api/v1/files", nil)
	req.RemoteAddr = "192.168.1.1:12345"

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// First two requests should pass (burst)
	w1 := httptest.NewRecorder()
	limiter.Limit(nextHandler).ServeHTTP(w1, req)
	assert.Equal(t, http.StatusOK, w1.Code)

	w2 := httptest.NewRecorder()
	limiter.Limit(nextHandler).ServeHTTP(w2, req)
	assert.Equal(t, http.StatusOK, w2.Code)

	// Third request should be rate limited
	w3 := httptest.NewRecorder()
	limiter.Limit(nextHandler).ServeHTTP(w3, req)
	assert.Equal(t, http.StatusTooManyRequests, w3.Code)
}

func TestRateLimiter_DifferentIPs(t *testing.T) {
	limiter := NewRateLimiter(1, 1) // 1 req/sec, burst 1

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Request from first IP
	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/files", nil)
	req1.RemoteAddr = "192.168.1.1:12345"
	w1 := httptest.NewRecorder()
	limiter.Limit(nextHandler).ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusOK, w1.Code)

	// Request from different IP should also pass
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/files", nil)
	req2.RemoteAddr = "192.168.1.2:12345"
	w2 := httptest.NewRecorder()
	limiter.Limit(nextHandler).ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusOK, w2.Code)
}

func TestRateLimiter_XForwardedFor(t *testing.T) {
	limiter := NewRateLimiter(10, 20)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/files", nil)
	req.Header.Set("X-Forwarded-For", "10.0.0.1")

	w := httptest.NewRecorder()
	nextCalled := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	limiter.Limit(nextHandler).ServeHTTP(w, req)
	assert.True(t, nextCalled)
}

func TestRateLimiter_Recovery(t *testing.T) {
	limiter := NewRateLimiter(10, 2) // 10 req/sec, burst 2

	req := httptest.NewRequest(http.MethodGet, "/api/v1/files", nil)
	req.RemoteAddr = "192.168.1.1:12345"

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Use up burst
	w1 := httptest.NewRecorder()
	limiter.Limit(nextHandler).ServeHTTP(w1, req)
	w2 := httptest.NewRecorder()
	limiter.Limit(nextHandler).ServeHTTP(w2, req)

	// Should be rate limited
	w3 := httptest.NewRecorder()
	limiter.Limit(nextHandler).ServeHTTP(w3, req)
	assert.Equal(t, http.StatusTooManyRequests, w3.Code)

	// Wait for recovery (100ms allows token bucket to refill)
	time.Sleep(200 * time.Millisecond)

	// Should pass now
	w4 := httptest.NewRecorder()
	limiter.Limit(nextHandler).ServeHTTP(w4, req)
	assert.Equal(t, http.StatusOK, w4.Code)
}
