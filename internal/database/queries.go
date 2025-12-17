package database

import (
	"database/sql"
	"fmt"
	"time"

	"go-cloud/internal/models"

	"github.com/google/uuid"
)

// GetUserByUsername retrieves a user by username
func GetUserByUsername(username string) (*models.User, error) {
	user := &models.User{}
	query := `SELECT user_id, username, email, password_hash, type, service_api_key, created_at, updated_at 
	          FROM cloudusers WHERE username = $1`

	err := DB.QueryRow(query, username).Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Type,
		&user.ServiceAPIKey,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByID retrieves a user by user ID
func GetUserByID(userID uuid.UUID) (*models.User, error) {
	user := &models.User{}
	query := `SELECT user_id, username, email, password_hash, type, service_api_key, created_at, updated_at 
	          FROM cloudusers WHERE user_id = $1`

	err := DB.QueryRow(query, userID).Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Type,
		&user.ServiceAPIKey,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByAPIKey retrieves a service account by API key
func GetUserByAPIKey(apiKey string) (*models.User, error) {
	user := &models.User{}
	query := `SELECT user_id, username, email, password_hash, type, service_api_key, created_at, updated_at 
	          FROM cloudusers WHERE service_api_key = $1 AND type = 'service'`

	err := DB.QueryRow(query, apiKey).Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Type,
		&user.ServiceAPIKey,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("service account not found")
	}
	if err != nil {
		return nil, err
	}

	return user, nil
}

// CreateUser creates a new user
func CreateUser(username, email, passwordHash string) (*models.User, error) {
	user := &models.User{}
	query := `INSERT INTO cloudusers (username, email, password_hash, type) 
	          VALUES ($1, $2, $3, 'user') 
	          RETURNING user_id, username, email, password_hash, type, service_api_key, created_at, updated_at`

	err := DB.QueryRow(query, username, email, passwordHash).Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Type,
		&user.ServiceAPIKey,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

// CreateServiceAccount creates a new service account with API key
func CreateServiceAccount(username, email, apiKey string) (*models.User, error) {
	user := &models.User{}
	query := `INSERT INTO cloudusers (username, email, password_hash, type, service_api_key) 
	          VALUES ($1, $2, '', 'service', $3) 
	          RETURNING user_id, username, email, password_hash, type, service_api_key, created_at, updated_at`

	err := DB.QueryRow(query, username, email, apiKey).Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Type,
		&user.ServiceAPIKey,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetFilesByUserID retrieves all files for a user
func GetFilesByUserID(userID uuid.UUID) ([]models.File, error) {
	query := `SELECT file_id, user_id, filename, file_path, file_size, mime_type, created_at, updated_at 
	          FROM files WHERE user_id = $1 ORDER BY created_at DESC`

	rows, err := DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := []models.File{}
	for rows.Next() {
		var file models.File
		err := rows.Scan(
			&file.FileID,
			&file.UserID,
			&file.Filename,
			&file.FilePath,
			&file.FileSize,
			&file.MimeType,
			&file.CreatedAt,
			&file.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}

	return files, rows.Err()
}

// GetFileByID retrieves a file by file ID and user ID
func GetFileByID(fileID, userID uuid.UUID) (*models.File, error) {
	file := &models.File{}
	query := `SELECT file_id, user_id, folder_id, filename, file_path, file_size, mime_type, starred, deleted, created_at, updated_at 
	          FROM files WHERE file_id = $1 AND user_id = $2`

	err := DB.QueryRow(query, fileID, userID).Scan(
		&file.FileID,
		&file.UserID,
		&file.FolderID,
		&file.Filename,
		&file.FilePath,
		&file.FileSize,
		&file.MimeType,
		&file.Starred,
		&file.Deleted,
		&file.CreatedAt,
		&file.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("file not found")
	}
	if err != nil {
		return nil, err
	}

	return file, nil
}

// CreateFile creates a new file record
func CreateFile(userID uuid.UUID, filename, filePath string, fileSize int64, mimeType string, folderID *uuid.UUID) (*models.File, error) {
	file := &models.File{}
	query := `INSERT INTO files (user_id, filename, file_path, file_size, mime_type, folder_id) 
	          VALUES ($1, $2, $3, $4, $5, $6) 
	          RETURNING file_id, user_id, filename, file_path, file_size, mime_type, folder_id, starred, deleted, created_at, updated_at`

	err := DB.QueryRow(query, userID, filename, filePath, fileSize, mimeType, folderID).Scan(
		&file.FileID,
		&file.UserID,
		&file.Filename,
		&file.FilePath,
		&file.FileSize,
		&file.MimeType,
		&file.FolderID,
		&file.Starred,
		&file.Deleted,
		&file.CreatedAt,
		&file.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return file, nil
}

// DeleteFile deletes a file record
func DeleteFile(fileID, userID uuid.UUID) error {
	query := `DELETE FROM files WHERE file_id = $1 AND user_id = $2`
	result, err := DB.Exec(query, fileID, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("file not found")
	}

	return nil
}

// SaveRefreshToken saves a refresh token to the database
func SaveRefreshToken(userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	query := `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`
	_, err := DB.Exec(query, userID, tokenHash, expiresAt)
	return err
}

// GetRefreshToken retrieves a refresh token by hash
func GetRefreshToken(tokenHash string) (*models.RefreshToken, error) {
	token := &models.RefreshToken{}
	query := `SELECT token_id, user_id, token_hash, expires_at, created_at, revoked 
	          FROM refresh_tokens WHERE token_hash = $1 AND revoked = false`

	err := DB.QueryRow(query, tokenHash).Scan(
		&token.TokenID,
		&token.UserID,
		&token.TokenHash,
		&token.ExpiresAt,
		&token.CreatedAt,
		&token.Revoked,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("token not found or revoked")
	}
	if err != nil {
		return nil, err
	}

	return token, nil
}

// RevokeRefreshToken revokes a refresh token
func RevokeRefreshToken(tokenHash string) error {
	query := `UPDATE refresh_tokens SET revoked = true WHERE token_hash = $1`
	_, err := DB.Exec(query, tokenHash)
	return err
}
