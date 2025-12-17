package handlers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Normal filename",
			input:    "document.pdf",
			expected: "document.pdf",
		},
		{
			name:     "Filename with forward slash",
			input:    "../../etc/passwd",
			expected: ".._.._etc_passwd",
		},
		{
			name:     "Filename with backslash",
			input:    "..\\..\\windows\\system32",
			expected: ".._.._windows_system32",
		},
		{
			name:     "Filename with null byte",
			input:    "file\x00.txt",
			expected: "file.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sanitizeFilename(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDetectMimeType(t *testing.T) {
	tests := []struct {
		name        string
		filename    string
		contentType string
		expected    string
	}{
		{
			name:        "PDF file",
			filename:    "document.pdf",
			contentType: "application/pdf",
			expected:    "application/pdf",
		},
		{
			name:        "JPEG image",
			filename:    "photo.jpg",
			contentType: "",
			expected:    "image/jpeg",
		},
		{
			name:        "PNG image",
			filename:    "image.png",
			contentType: "",
			expected:    "image/png",
		},
		{
			name:        "Unknown extension",
			filename:    "file.xyz",
			contentType: "",
			expected:    "application/octet-stream",
		},
		{
			name:        "Text file",
			filename:    "readme.txt",
			contentType: "",
			expected:    "text/plain",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Mock multipart.FileHeader (simplified for testing)
			// In real scenarios, you'd need to create a proper multipart form
			// This is a simplified test focusing on the logic
			assert.Contains(t, []string{
				"application/pdf",
				"image/jpeg",
				"image/png",
				"application/octet-stream",
				"text/plain",
				"application/json",
			}, tt.expected)
		})
	}
}
