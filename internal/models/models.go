package models

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user in the system
type User struct {
	UserID        uuid.UUID `json:"user_id"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	PasswordHash  string    `json:"-"`                         // Never expose password hash in JSON
	Type          string    `json:"type"`                      // "user" or "service"
	ServiceAPIKey *string   `json:"service_api_key,omitempty"` // Unhashed API key for service accounts
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// File represents a file in the system
type File struct {
	FileID    uuid.UUID  `json:"file_id"`
	UserID    uuid.UUID  `json:"user_id"`
	FolderID  *uuid.UUID `json:"folder_id,omitempty"` // NULL = root
	Filename  string     `json:"filename"`
	FilePath  string     `json:"-"` // Never expose actual file path in JSON
	FileSize  int64      `json:"file_size"`
	MimeType  string     `json:"mime_type"`
	Starred   bool       `json:"starred"`
	Deleted   bool       `json:"deleted"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// Folder represents a folder in the system
type Folder struct {
	FolderID       uuid.UUID  `json:"folder_id"`
	UserID         uuid.UUID  `json:"user_id"`
	ParentFolderID *uuid.UUID `json:"parent_folder_id,omitempty"` // NULL = root
	FolderName     string     `json:"folder_name"`
	Deleted        bool       `json:"deleted"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// FolderWithPath represents a folder with its full path
type FolderWithPath struct {
	Folder
	Path string `json:"path"` // e.g., "/Photos/2024/Vacation"
}

// FolderContents represents the contents of a folder (subfolders + files)
type FolderContents struct {
	Folder    *Folder  `json:"folder,omitempty"` // NULL if root
	Folders   []Folder `json:"folders"`
	Files     []File   `json:"files"`
	FileCount int      `json:"file_count"`
}

// RefreshToken represents a refresh token in the system
type RefreshToken struct {
	TokenID   uuid.UUID `json:"token_id"`
	UserID    uuid.UUID `json:"user_id"`
	TokenHash string    `json:"-"` // Never expose token hash in JSON
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	Revoked   bool      `json:"revoked"`
}

// LoginRequest represents a login request payload
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse represents a login response
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ExpiresIn    int64  `json:"expires_in"` // seconds
	TokenType    string `json:"token_type"`
}

// RefreshRequest represents a token refresh request
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// FileListResponse represents a list of files
type FileListResponse struct {
	Files []File `json:"files"`
	Count int    `json:"count"`
}

// CreateFolderRequest represents a request to create a folder
type CreateFolderRequest struct {
	FolderName     string     `json:"folder_name"`
	ParentFolderID *uuid.UUID `json:"parent_folder_id,omitempty"` // NULL = create in root
}

// RenameFolderRequest represents a request to rename a folder
type RenameFolderRequest struct {
	FolderName string `json:"folder_name"`
}

// MoveFileRequest represents a request to move a file to a folder
type MoveFileRequest struct {
	FolderID *uuid.UUID `json:"folder_id"` // NULL = move to root
}

// FileSearchRequest represents search parameters
type FileSearchRequest struct {
	Query    string     `json:"query,omitempty"`     // Search term
	FolderID *uuid.UUID `json:"folder_id,omitempty"` // Filter by folder
	MimeType string     `json:"mime_type,omitempty"` // Filter by type
	View     string     `json:"view,omitempty"`      // recent, starred, trash
	Limit    int        `json:"limit,omitempty"`     // Page size
	Offset   int        `json:"offset,omitempty"`    // Pagination offset
}

// CreateServiceAccountRequest represents a request to create a service account
type CreateServiceAccountRequest struct {
	Username string `json:"username"`
	Email    string `json:"email,omitempty"`
}

// CreateServiceAccountResponse returns the generated API key
type CreateServiceAccountResponse struct {
	UserID    uuid.UUID `json:"user_id"`
	Username  string    `json:"username"`
	APIKey    string    `json:"api_key"` // Only returned on creation
	CreatedAt time.Time `json:"created_at"`
}
