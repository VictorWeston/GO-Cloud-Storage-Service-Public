-- Migration: Add Google Drive-style folder structure and virtual views
-- This adds folder hierarchy, starred files, soft deletes, and search capabilities

-- Create folders table
CREATE TABLE IF NOT EXISTS folders (
    folder_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES cloudusers(user_id) ON DELETE CASCADE,
    parent_folder_id UUID REFERENCES folders(folder_id) ON DELETE CASCADE,
    folder_name VARCHAR(255) NOT NULL,
    deleted BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    -- Prevent duplicate folder names in same parent
    UNIQUE(user_id, parent_folder_id, folder_name)
);

-- Add new columns to files table
ALTER TABLE files ADD COLUMN IF NOT EXISTS folder_id UUID REFERENCES folders(folder_id) ON DELETE SET NULL;
ALTER TABLE files ADD COLUMN IF NOT EXISTS starred BOOLEAN DEFAULT false;
ALTER TABLE files ADD COLUMN IF NOT EXISTS deleted BOOLEAN DEFAULT false;

-- Update trigger for folders
CREATE OR REPLACE FUNCTION update_folder_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_folders_updated_at BEFORE UPDATE ON folders
    FOR EACH ROW EXECUTE FUNCTION update_folder_updated_at_column();

-- Indexes for optimal performance

-- Files: List files in a folder for a user (most common query)
CREATE INDEX IF NOT EXISTS idx_files_user_folder 
    ON files(user_id, folder_id) 
    WHERE deleted = false;

-- Files: Recent files view (sorted by date)
CREATE INDEX IF NOT EXISTS idx_files_user_recent 
    ON files(user_id, updated_at DESC) 
    WHERE deleted = false;

-- Files: Starred files (partial index, very small)
CREATE INDEX IF NOT EXISTS idx_files_user_starred 
    ON files(user_id, created_at DESC) 
    WHERE starred = true AND deleted = false;

-- Files: Trash view
CREATE INDEX IF NOT EXISTS idx_files_deleted 
    ON files(user_id, updated_at DESC) 
    WHERE deleted = true;

-- Files: Search by filename (GIN index for full-text search)
CREATE INDEX IF NOT EXISTS idx_files_filename_search 
    ON files USING gin(to_tsvector('english', filename));

-- Files: Search by MIME type (for filtering by type)
CREATE INDEX IF NOT EXISTS idx_files_user_type 
    ON files(user_id, mime_type) 
    WHERE deleted = false;

-- Folders: List root folders for a user
CREATE INDEX IF NOT EXISTS idx_folders_user_root 
    ON folders(user_id, created_at DESC) 
    WHERE parent_folder_id IS NULL AND deleted = false;

-- Folders: List subfolders in a folder
CREATE INDEX IF NOT EXISTS idx_folders_user_parent 
    ON folders(user_id, parent_folder_id, created_at DESC) 
    WHERE deleted = false;

-- Folders: Trash view
CREATE INDEX IF NOT EXISTS idx_folders_deleted 
    ON folders(user_id, updated_at DESC) 
    WHERE deleted = true;

-- Comments for documentation
COMMENT ON TABLE folders IS 'Hierarchical folder structure for organizing files';
COMMENT ON COLUMN folders.parent_folder_id IS 'NULL = root folder, otherwise points to parent';
COMMENT ON COLUMN files.folder_id IS 'NULL = root/My Drive, otherwise file is in folder';
COMMENT ON COLUMN files.starred IS 'User-starred files for quick access';
COMMENT ON COLUMN files.deleted IS 'Soft delete - file in trash, can be restored';
COMMENT ON COLUMN folders.deleted IS 'Soft delete - folder in trash, can be restored';
