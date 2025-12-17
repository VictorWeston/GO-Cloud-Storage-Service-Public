package middleware

import (
	"log"
	"net/http"
	"runtime/debug"
)

// SecureLogger is a middleware that logs requests without exposing sensitive data
type SecureLogger struct{}

// NewSecureLogger creates a new secure logger middleware
func NewSecureLogger() *SecureLogger {
	return &SecureLogger{}
}

// Log is the middleware function
func (sl *SecureLogger) Log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Create a response writer wrapper to capture status code
		wrapped := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// Log request (without sensitive headers)
		log.Printf("[%s] %s %s - User-Agent: %s",
			r.Method,
			r.URL.Path,
			r.RemoteAddr,
			r.UserAgent(),
		)

		// Call next handler
		next.ServeHTTP(wrapped, r)

		// Log response
		log.Printf("[%s] %s - Status: %d",
			r.Method,
			r.URL.Path,
			wrapped.statusCode,
		)
	})
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

// PanicRecovery is a middleware that recovers from panics and logs them securely
type PanicRecovery struct{}

// NewPanicRecovery creates a new panic recovery middleware
func NewPanicRecovery() *PanicRecovery {
	return &PanicRecovery{}
}

// Recover is the middleware function
func (pr *PanicRecovery) Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic with stack trace (server-side only)
				log.Printf("PANIC: %v\nStack trace:\n%s", err, debug.Stack())

				// Return generic error to client (no sensitive data)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
