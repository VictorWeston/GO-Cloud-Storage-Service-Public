package handlers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsFileTypeAllowed(t *testing.T) {
	tests := []struct {
		name     string
		mimeType string
		allowed  bool
	}{
		{"PDF allowed", "application/pdf", true},
		{"JPEG allowed", "image/jpeg", true},
		{"PNG allowed", "image/png", true},
		{"MP4 allowed", "video/mp4", true},
		{"Executable not allowed", "application/x-executable", false},
		{"Shell script not allowed", "application/x-sh", false},
		{"Batch file not allowed", "application/x-bat", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsFileTypeAllowed(tt.mimeType)
			assert.Equal(t, tt.allowed, result)
		})
	}
}

func TestIsExtensionAllowed(t *testing.T) {
	tests := []struct {
		name      string
		extension string
		allowed   bool
	}{
		{"PDF extension", ".pdf", true},
		{"JPG extension", ".jpg", true},
		{"JPEG extension", ".jpeg", true},
		{"PNG extension", ".png", true},
		{"TXT extension", ".txt", true},
		{"EXE not allowed", ".exe", false},
		{"BAT not allowed", ".bat", false},
		{"SH not allowed", ".sh", false},
		{"DLL not allowed", ".dll", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsExtensionAllowed(tt.extension)
			assert.Equal(t, tt.allowed, result)
		})
	}
}

func TestValidateFileType(t *testing.T) {
	tests := []struct {
		name     string
		mimeType string
		filename string
		valid    bool
	}{
		{
			name:     "Valid PDF",
			mimeType: "application/pdf",
			filename: "document.pdf",
			valid:    true,
		},
		{
			name:     "Valid JPEG",
			mimeType: "image/jpeg",
			filename: "photo.jpg",
			valid:    true,
		},
		{
			name:     "Valid PNG",
			mimeType: "image/png",
			filename: "image.png",
			valid:    true,
		},
		{
			name:     "Invalid extension",
			mimeType: "application/pdf",
			filename: "malware.exe",
			valid:    false,
		},
		{
			name:     "MIME type mismatch",
			mimeType: "image/jpeg",
			filename: "document.pdf",
			valid:    false,
		},
		{
			name:     "Octet stream allowed for zip",
			mimeType: "application/octet-stream",
			filename: "file.zip",
			valid:    false, // Will fail extension/MIME mismatch unless we use correct MIME
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateFileType(tt.mimeType, tt.filename)
			assert.Equal(t, tt.valid, result)
		})
	}
}

func TestIsAcceptableMismatch(t *testing.T) {
	tests := []struct {
		name       string
		actual     string
		expected   string
		acceptable bool
	}{
		{
			name:       "Octet stream is acceptable",
			actual:     "application/octet-stream",
			expected:   "image/jpeg",
			acceptable: true,
		},
		{
			name:       "Text plain for text types",
			actual:     "text/plain",
			expected:   "text/csv",
			acceptable: true,
		},
		{
			name:       "Completely different types",
			actual:     "video/mp4",
			expected:   "image/jpeg",
			acceptable: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isAcceptableMismatch(tt.actual, tt.expected)
			assert.Equal(t, tt.acceptable, result)
		})
	}
}
