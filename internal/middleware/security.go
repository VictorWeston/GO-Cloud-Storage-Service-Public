package middleware

import (
	"net/http"
	"strings"
)

// SecurityHeaders adds security-related HTTP headers
type SecurityHeaders struct{}

// NewSecurityHeaders creates a new security headers middleware
func NewSecurityHeaders() *SecurityHeaders {
	return &SecurityHeaders{}
}

// AddHeaders is the middleware function
func (sh *SecurityHeaders) AddHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent MIME type sniffing
		w.Header().Set("X-Content-Type-Options", "nosniff")

		// Prevent clickjacking
		w.Header().Set("X-Frame-Options", "DENY")

		// Enable XSS protection
		w.Header().Set("X-XSS-Protection", "1; mode=block")

		// Enforce HTTPS (if not in development)
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

		// Referrer policy
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Content Security Policy (adjust based on your needs)
		w.Header().Set("Content-Security-Policy", "default-src 'self'")

		next.ServeHTTP(w, r)
	})
}

// RequestValidator validates incoming requests
type RequestValidator struct {
	maxBodySize int64
}

// NewRequestValidator creates a new request validator
func NewRequestValidator(maxBodySize int64) *RequestValidator {
	return &RequestValidator{
		maxBodySize: maxBodySize,
	}
}

// Validate is the middleware function
func (rv *RequestValidator) Validate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Limit request body size for non-upload endpoints
		if !strings.HasPrefix(r.URL.Path, "/api/v1/upload") {
			r.Body = http.MaxBytesReader(w, r.Body, rv.maxBodySize)
		}

		// Validate Content-Type for POST/PUT requests
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			contentType := r.Header.Get("Content-Type")

			// Allow multipart for upload endpoint
			if strings.HasPrefix(r.URL.Path, "/api/v1/upload") {
				if !strings.HasPrefix(contentType, "multipart/form-data") {
					http.Error(w, "Invalid Content-Type, expected multipart/form-data", http.StatusBadRequest)
					return
				}
			} else if r.URL.Path != "/api/v1/auth/login" && r.URL.Path != "/api/v1/auth/refresh" {
				// For other POST/PUT requests, expect JSON
				if !strings.Contains(contentType, "application/json") {
					http.Error(w, "Invalid Content-Type, expected application/json", http.StatusBadRequest)
					return
				}
			}
		}

		next.ServeHTTP(w, r)
	})
}
