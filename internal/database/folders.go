package database

import (
	"context"
	"database/sql"
	"fmt"

	"go-cloud/internal/models"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// CreateFolder creates a new folder
func CreateFolder(ctx context.Context, folder *models.Folder) error {
	query := `
		INSERT INTO folders (folder_id, user_id, parent_folder_id, folder_name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING created_at, updated_at`

	return DB.QueryRowContext(
		ctx, query,
		folder.FolderID,
		folder.UserID,
		folder.ParentFolderID,
		folder.FolderName,
	).Scan(&folder.CreatedAt, &folder.UpdatedAt)
}

// GetFolderByID retrieves a folder by ID
func GetFolderByID(ctx context.Context, folderID, userID uuid.UUID) (*models.Folder, error) {
	query := `
		SELECT folder_id, user_id, parent_folder_id, folder_name, deleted, created_at, updated_at
		FROM folders
		WHERE folder_id = $1 AND user_id = $2`

	folder := &models.Folder{}
	err := DB.QueryRowContext(ctx, query, folderID, userID).Scan(
		&folder.FolderID,
		&folder.UserID,
		&folder.ParentFolderID,
		&folder.FolderName,
		&folder.Deleted,
		&folder.CreatedAt,
		&folder.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("folder not found")
	}
	return folder, err
}

// ListRootFolders lists all root folders for a user
func ListRootFolders(ctx context.Context, userID uuid.UUID) ([]models.Folder, error) {
	query := `
		SELECT folder_id, user_id, parent_folder_id, folder_name, deleted, created_at, updated_at
		FROM folders
		WHERE user_id = $1 AND parent_folder_id IS NULL AND deleted = false
		ORDER BY folder_name ASC`

	rows, err := DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []models.Folder
	for rows.Next() {
		var folder models.Folder
		err := rows.Scan(
			&folder.FolderID,
			&folder.UserID,
			&folder.ParentFolderID,
			&folder.FolderName,
			&folder.Deleted,
			&folder.CreatedAt,
			&folder.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		folders = append(folders, folder)
	}

	return folders, rows.Err()
}

// ListSubfolders lists all subfolders within a parent folder
func ListSubfolders(ctx context.Context, userID, parentFolderID uuid.UUID) ([]models.Folder, error) {
	query := `
		SELECT folder_id, user_id, parent_folder_id, folder_name, deleted, created_at, updated_at
		FROM folders
		WHERE user_id = $1 AND parent_folder_id = $2 AND deleted = false
		ORDER BY folder_name ASC`

	rows, err := DB.QueryContext(ctx, query, userID, parentFolderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []models.Folder
	for rows.Next() {
		var folder models.Folder
		err := rows.Scan(
			&folder.FolderID,
			&folder.UserID,
			&folder.ParentFolderID,
			&folder.FolderName,
			&folder.Deleted,
			&folder.CreatedAt,
			&folder.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		folders = append(folders, folder)
	}

	return folders, rows.Err()
}

// GetFolderContents retrieves all subfolders and files in a folder
func GetFolderContents(ctx context.Context, userID uuid.UUID, folderID *uuid.UUID) (*models.FolderContents, error) {
	contents := &models.FolderContents{
		Folders: []models.Folder{},
		Files:   []models.File{},
	}

	// Get folder info if not root
	if folderID != nil {
		folder, err := GetFolderByID(ctx, *folderID, userID)
		if err != nil {
			return nil, err
		}
		if folder.Deleted {
			return nil, fmt.Errorf("folder is in trash")
		}
		contents.Folder = folder
	}

	// Get subfolders
	var folders []models.Folder
	var err error
	if folderID == nil {
		folders, err = ListRootFolders(ctx, userID)
	} else {
		folders, err = ListSubfolders(ctx, userID, *folderID)
	}
	if err != nil {
		return nil, err
	}
	contents.Folders = folders

	// Get files in folder
	files, err := ListFilesInFolder(ctx, userID, folderID)
	if err != nil {
		return nil, err
	}
	contents.Files = files
	contents.FileCount = len(files)

	return contents, nil
}

// ListFilesInFolder lists all files in a specific folder
func ListFilesInFolder(ctx context.Context, userID uuid.UUID, folderID *uuid.UUID) ([]models.File, error) {
	var query string
	var rows *sql.Rows
	var err error

	if folderID == nil {
		// Root folder (folder_id IS NULL)
		query = `
			SELECT file_id, user_id, folder_id, filename, file_size, mime_type, starred, deleted, created_at, updated_at
			FROM files
			WHERE user_id = $1 AND folder_id IS NULL AND deleted = false
			ORDER BY created_at DESC`
		rows, err = DB.QueryContext(ctx, query, userID)
	} else {
		// Specific folder
		query = `
			SELECT file_id, user_id, folder_id, filename, file_size, mime_type, starred, deleted, created_at, updated_at
			FROM files
			WHERE user_id = $1 AND folder_id = $2 AND deleted = false
			ORDER BY created_at DESC`
		rows, err = DB.QueryContext(ctx, query, userID, folderID)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []models.File
	for rows.Next() {
		var file models.File
		err := rows.Scan(
			&file.FileID,
			&file.UserID,
			&file.FolderID,
			&file.Filename,
			&file.FileSize,
			&file.MimeType,
			&file.Starred,
			&file.Deleted,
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

// RenameFolder renames a folder
func RenameFolder(ctx context.Context, folderID, userID uuid.UUID, newName string) error {
	query := `
		UPDATE folders
		SET folder_name = $1, updated_at = NOW()
		WHERE folder_id = $2 AND user_id = $3 AND deleted = false`

	result, err := DB.ExecContext(ctx, query, newName, folderID, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("folder not found or already deleted")
	}

	return nil
}

// SoftDeleteFolder soft deletes a folder (moves to trash)
func SoftDeleteFolder(ctx context.Context, folderID, userID uuid.UUID) error {
	query := `
		UPDATE folders
		SET deleted = true, updated_at = NOW()
		WHERE folder_id = $1 AND user_id = $2 AND deleted = false`

	result, err := DB.ExecContext(ctx, query, folderID, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("folder not found or already deleted")
	}

	return nil
}

// RestoreFolder restores a folder from trash
func RestoreFolder(ctx context.Context, folderID, userID uuid.UUID) error {
	query := `
		UPDATE folders
		SET deleted = false, updated_at = NOW()
		WHERE folder_id = $1 AND user_id = $2 AND deleted = true`

	result, err := DB.ExecContext(ctx, query, folderID, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("folder not found in trash")
	}

	return nil
}

// PermanentlyDeleteFolder permanently deletes a folder and all its contents
func PermanentlyDeleteFolder(ctx context.Context, folderID, userID uuid.UUID) error {
	// Start transaction
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Get all subfolder IDs recursively
	var subfolderIDs []uuid.UUID
	subfolderQuery := `
		WITH RECURSIVE subfolder_tree AS (
			-- Base case: the folder to delete
			SELECT folder_id FROM folders 
			WHERE folder_id = $1 AND user_id = $2
			
			UNION
			
			-- Recursive case: all subfolders
			SELECT f.folder_id FROM folders f
			INNER JOIN subfolder_tree st ON f.parent_folder_id = st.folder_id
			WHERE f.user_id = $2
		)
		SELECT folder_id FROM subfolder_tree`

	rows, err := tx.QueryContext(ctx, subfolderQuery, folderID, userID)
	if err != nil {
		return err
	}

	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		subfolderIDs = append(subfolderIDs, id)
	}
	rows.Close()

	if len(subfolderIDs) == 0 {
		return fmt.Errorf("folder not found")
	}

	// Delete all files in all subfolders (using ANY for array matching)
	_, err = tx.ExecContext(ctx, `
		DELETE FROM files
		WHERE folder_id = ANY($1) AND user_id = $2`,
		pq.Array(subfolderIDs), userID)
	if err != nil {
		return err
	}

	// Delete all subfolders (including the root folder)
	result, err := tx.ExecContext(ctx, `
		DELETE FROM folders
		WHERE folder_id = ANY($1) AND user_id = $2`,
		pq.Array(subfolderIDs), userID)
	if err != nil {
		return err
	}

	rows2, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows2 == 0 {
		return fmt.Errorf("folder not found")
	}

	return tx.Commit()
}

// GetFolderPath returns the full path of a folder (e.g., /Photos/2024/Vacation)
func GetFolderPath(ctx context.Context, folderID, userID uuid.UUID) (string, error) {
	query := `
		WITH RECURSIVE folder_path AS (
			-- Base case: start with the requested folder
			SELECT folder_id, folder_name, parent_folder_id, 1 as depth
			FROM folders
			WHERE folder_id = $1 AND user_id = $2
			
			UNION ALL
			
			-- Recursive case: get parent folders
			SELECT f.folder_id, f.folder_name, f.parent_folder_id, fp.depth + 1
			FROM folders f
			INNER JOIN folder_path fp ON f.folder_id = fp.parent_folder_id
		)
		SELECT folder_name FROM folder_path ORDER BY depth DESC`

	rows, err := DB.QueryContext(ctx, query, folderID, userID)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var pathParts []string
	for rows.Next() {
		var folderName string
		if err := rows.Scan(&folderName); err != nil {
			return "", err
		}
		pathParts = append(pathParts, folderName)
	}

	if len(pathParts) == 0 {
		return "", fmt.Errorf("folder not found")
	}

	// Build path: /Photos/2024/Vacation
	path := "/"
	for i, part := range pathParts {
		path += part
		if i < len(pathParts)-1 {
			path += "/"
		}
	}

	return path, rows.Err()
}

// MoveFile moves a file to a different folder
func MoveFile(ctx context.Context, fileID, userID uuid.UUID, newFolderID *uuid.UUID) error {
	// Verify new folder exists if not NULL
	if newFolderID != nil {
		_, err := GetFolderByID(ctx, *newFolderID, userID)
		if err != nil {
			return fmt.Errorf("destination folder not found: %w", err)
		}
	}

	query := `
		UPDATE files
		SET folder_id = $1, updated_at = NOW()
		WHERE file_id = $2 AND user_id = $3 AND deleted = false`

	result, err := DB.ExecContext(ctx, query, newFolderID, fileID, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("file not found or already deleted")
	}

	return nil
}

// StarFile toggles the starred status of a file
func StarFile(ctx context.Context, fileID, userID uuid.UUID, starred bool) error {
	query := `
		UPDATE files
		SET starred = $1, updated_at = NOW()
		WHERE file_id = $2 AND user_id = $3 AND deleted = false`

	result, err := DB.ExecContext(ctx, query, starred, fileID, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("file not found or already deleted")
	}

	return nil
}

// SoftDeleteFile soft deletes a file (moves to trash)
func SoftDeleteFile(ctx context.Context, fileID, userID uuid.UUID) error {
	query := `
		UPDATE files
		SET deleted = true, updated_at = NOW()
		WHERE file_id = $1 AND user_id = $2 AND deleted = false`

	result, err := DB.ExecContext(ctx, query, fileID, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("file not found or already deleted")
	}

	return nil
}

// RestoreFile restores a file from trash
func RestoreFile(ctx context.Context, fileID, userID uuid.UUID) error {
	query := `
		UPDATE files
		SET deleted = false, updated_at = NOW()
		WHERE file_id = $1 AND user_id = $2 AND deleted = true`

	result, err := DB.ExecContext(ctx, query, fileID, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("file not found in trash")
	}

	return nil
}

// ListRecentFiles lists recently modified files for a user
func ListRecentFiles(ctx context.Context, userID uuid.UUID, limit int) ([]models.File, error) {
	if limit <= 0 {
		limit = 50
	}

	query := `
		SELECT file_id, user_id, folder_id, filename, file_size, mime_type, starred, deleted, created_at, updated_at
		FROM files
		WHERE user_id = $1 AND deleted = false
		ORDER BY updated_at DESC
		LIMIT $2`

	rows, err := DB.QueryContext(ctx, query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanFiles(rows)
}

// ListStarredFiles lists all starred files for a user
func ListStarredFiles(ctx context.Context, userID uuid.UUID) ([]models.File, error) {
	query := `
		SELECT file_id, user_id, folder_id, filename, file_size, mime_type, starred, deleted, created_at, updated_at
		FROM files
		WHERE user_id = $1 AND starred = true AND deleted = false
		ORDER BY created_at DESC`

	rows, err := DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanFiles(rows)
}

// ListDeletedFiles lists all files in trash
func ListDeletedFiles(ctx context.Context, userID uuid.UUID) ([]models.File, error) {
	query := `
		SELECT file_id, user_id, folder_id, filename, file_size, mime_type, starred, deleted, created_at, updated_at
		FROM files
		WHERE user_id = $1 AND deleted = true
		ORDER BY updated_at DESC`

	rows, err := DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanFiles(rows)
}

// ListDeletedFolders lists all folders in trash
func ListDeletedFolders(ctx context.Context, userID uuid.UUID) ([]models.Folder, error) {
	query := `
		SELECT folder_id, user_id, parent_folder_id, folder_name, deleted, created_at, updated_at
		FROM folders
		WHERE user_id = $1 AND deleted = true
		ORDER BY updated_at DESC`

	rows, err := DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []models.Folder
	for rows.Next() {
		var folder models.Folder
		err := rows.Scan(
			&folder.FolderID,
			&folder.UserID,
			&folder.ParentFolderID,
			&folder.FolderName,
			&folder.Deleted,
			&folder.CreatedAt,
			&folder.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		folders = append(folders, folder)
	}

	return folders, rows.Err()
}

// SearchFiles searches files by filename
func SearchFiles(ctx context.Context, userID uuid.UUID, searchTerm string, limit, offset int) ([]models.File, error) {
	if limit <= 0 {
		limit = 50
	}

	query := `
		SELECT file_id, user_id, folder_id, filename, file_size, mime_type, starred, deleted, created_at, updated_at
		FROM files
		WHERE user_id = $1 
			AND deleted = false
			AND to_tsvector('english', filename) @@ plainto_tsquery('english', $2)
		ORDER BY updated_at DESC
		LIMIT $3 OFFSET $4`

	rows, err := DB.QueryContext(ctx, query, userID, searchTerm, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanFiles(rows)
}

// Helper function to scan file rows
func scanFiles(rows *sql.Rows) ([]models.File, error) {
	var files []models.File
	for rows.Next() {
		var file models.File
		err := rows.Scan(
			&file.FileID,
			&file.UserID,
			&file.FolderID,
			&file.Filename,
			&file.FileSize,
			&file.MimeType,
			&file.Starred,
			&file.Deleted,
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
