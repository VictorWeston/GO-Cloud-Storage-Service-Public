package handlers

import (
	"mime"
	"path/filepath"
	"strings"
)

// AllowedFileTypes defines allowed MIME types and extensions
var AllowedFileTypes = map[string][]string{
	// Documents
	"application/pdf":  {".pdf"},
	"text/plain":       {".txt"},
	"text/csv":         {".csv"},
	"application/json": {".json"},
	"application/xml":  {".xml"},
	"text/xml":         {".xml"},

	// Microsoft Office
	"application/msword": {".doc"},
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": {".docx"},
	"application/vnd.ms-excel": {".xls"},
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         {".xlsx"},
	"application/vnd.ms-powerpoint":                                             {".ppt"},
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": {".pptx"},

	// Images
	"image/jpeg":    {".jpg", ".jpeg"},
	"image/png":     {".png"},
	"image/gif":     {".gif"},
	"image/webp":    {".webp"},
	"image/svg+xml": {".svg"},
	"image/bmp":     {".bmp"},

	// Archives
	"application/zip":              {".zip"},
	"application/x-rar-compressed": {".rar"},
	"application/x-tar":            {".tar"},
	"application/gzip":             {".gz"},
	"application/x-7z-compressed":  {".7z"},

	// Audio
	"audio/mpeg": {".mp3"},
	"audio/wav":  {".wav"},
	"audio/ogg":  {".ogg"},
	"audio/webm": {".webm"},

	// Video
	"video/mp4":       {".mp4"},
	"video/mpeg":      {".mpeg"},
	"video/webm":      {".webm"},
	"video/x-msvideo": {".avi"},

	// Code
	"text/html":              {".html", ".htm"},
	"text/css":               {".css"},
	"application/javascript": {".js"},
	"text/x-python":          {".py"},
	"text/x-go":              {".go"},
	"text/x-java":            {".java"},
	"text/x-c":               {".c", ".h"},
	"text/x-c++":             {".cpp", ".hpp"},
}

// IsFileTypeAllowed checks if a file type is allowed
func IsFileTypeAllowed(mimeType string) bool {
	_, allowed := AllowedFileTypes[mimeType]
	return allowed
}

// IsExtensionAllowed checks if a file extension is allowed
func IsExtensionAllowed(ext string) bool {
	ext = strings.ToLower(ext)
	for _, extensions := range AllowedFileTypes {
		for _, allowedExt := range extensions {
			if ext == allowedExt {
				return true
			}
		}
	}
	return false
}

// ValidateFileType validates both MIME type and extension
func ValidateFileType(mimeType string, filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))

	// Check if extension is allowed
	if !IsExtensionAllowed(ext) {
		return false
	}

	// Check if MIME type is allowed
	if !IsFileTypeAllowed(mimeType) {
		return false
	}

	// Verify MIME type matches extension
	expectedMime := mime.TypeByExtension(ext)
	if expectedMime != "" {
		// Normalize MIME types (remove charset, etc.)
		normalizedMime := strings.Split(mimeType, ";")[0]
		normalizedExpected := strings.Split(expectedMime, ";")[0]

		if normalizedMime != normalizedExpected {
			// Allow some common mismatches
			if !isAcceptableMismatch(normalizedMime, normalizedExpected) {
				return false
			}
		}
	}

	return true
}

// isAcceptableMismatch checks for acceptable MIME type mismatches
func isAcceptableMismatch(actual, expected string) bool {
	// Allow octet-stream for unknown types
	if actual == "application/octet-stream" {
		return true
	}

	// Allow text/plain for various text formats
	if actual == "text/plain" && strings.HasPrefix(expected, "text/") {
		return true
	}

	return false
}
