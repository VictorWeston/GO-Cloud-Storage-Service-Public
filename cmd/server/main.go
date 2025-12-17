package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"go-cloud/internal/config"
	"go-cloud/internal/database"
	"go-cloud/internal/handlers"
	"go-cloud/internal/middleware"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file (if exists)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	if err := database.Connect(cfg.Database.GetDSN()); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	log.Println("Application initialized successfully")

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(cfg)
	fileHandler := handlers.NewFileHandler(cfg)
	uploadHandler := handlers.NewUploadHandler(cfg)
	folderHandler := handlers.NewFolderHandler()
	serviceAccountHandler := handlers.NewServiceAccountHandler()

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(cfg)
	rateLimiter := middleware.NewRateLimiter(10, 20) // 10 req/sec, burst of 20
	securityHeaders := middleware.NewSecurityHeaders()
	requestValidator := middleware.NewRequestValidator(10 * 1024 * 1024) // 10MB max for non-upload requests

	// Initialize router
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(securityHeaders.AddHeaders)
	r.Use(rateLimiter.Limit)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Logger)
	r.Use(requestValidator.Validate)

	// CORS configuration
	corsOrigins := strings.Split(cfg.CORS.AllowedOrigins, ",")
	// Trim spaces from origins
	for i := range corsOrigins {
		corsOrigins[i] = strings.TrimSpace(corsOrigins[i])
	}

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   corsOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false, // Must be false when using wildcard
		MaxAge:           300,
	}))

	// Health check endpoint
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		// Check database health
		if err := database.HealthCheck(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte("Database unavailable"))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Go-Cloud API v1"))
		})

		// Public authentication routes
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)
		})

		// Protected routes (require authentication)
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.RequireAuth)

			// Virtual views (must come before parameterized routes)
			r.Get("/files/recent", folderHandler.ListRecentFiles)
			r.Get("/files/starred", folderHandler.ListStarredFiles)
			r.Get("/files/search", folderHandler.SearchFiles)

			// File metadata operations
			r.Get("/files", fileHandler.ListFiles)
			r.Get("/files/{file_id}", fileHandler.GetFile)
			r.Delete("/files/{file_id}", fileHandler.DeleteFile)

			// File enhancements
			r.Post("/files/{id}/move", folderHandler.MoveFile)
			r.Post("/files/{id}/star", folderHandler.StarFile)

			// File upload and download
			r.Post("/upload", uploadHandler.Upload)
			r.Get("/download/{file_id}", uploadHandler.Download)

			// Folder operations
			r.Post("/folders", folderHandler.CreateFolder)
			r.Get("/folders", folderHandler.ListFolders)
			r.Get("/folders/{id}", folderHandler.GetFolderContents)
			r.Get("/folders/{id}/path", folderHandler.GetFolderPath)
			r.Put("/folders/{id}", folderHandler.RenameFolder)
			r.Delete("/folders/{id}", folderHandler.DeleteFolder)

			// Trash management
			r.Get("/trash", folderHandler.ListTrash)
			r.Post("/trash/files/{id}/restore", folderHandler.RestoreFile)
			r.Post("/trash/folders/{id}/restore", folderHandler.RestoreFolder)
			r.Delete("/trash/files/{id}", folderHandler.PermanentlyDeleteFile)
			r.Delete("/trash/folders/{id}", folderHandler.PermanentlyDeleteFolder)

			// Service account management
			r.Post("/service-accounts", serviceAccountHandler.CreateServiceAccount)
			r.Get("/service-accounts", serviceAccountHandler.ListServiceAccounts)
			r.Delete("/service-accounts/{id}", serviceAccountHandler.DeleteServiceAccount)
			r.Post("/service-accounts/{id}/regenerate", serviceAccountHandler.RegenerateAPIKey)
		})
	})

	// Start server
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
