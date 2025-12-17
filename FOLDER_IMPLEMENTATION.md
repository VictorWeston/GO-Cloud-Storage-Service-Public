# Google Drive-Style Folder Implementation

## Implementation Status

### ✅ Phase 1: Database Foundation (COMPLETE)

#### 1. Migration File: `migrations/003_add_folders_support.sql`
- **folders table**: Hierarchical structure with `parent_folder_id`
- **files table updates**: Added `folder_id`, `starred`, `deleted` columns
- **10+ optimized indexes**: 
  - B-tree for navigation (`idx_files_user_folder`, `idx_folders_user_parent`)
  - GIN for full-text search (`idx_files_filename_search`)
  - Partial indexes for virtual views (`idx_files_user_starred WHERE starred=true`)
- **Triggers**: Auto-update `updated_at` timestamp
- **Constraints**: UNIQUE(user_id, parent_folder_id, folder_name) prevents duplicates

#### 2. Models: `internal/models/models.go`
- Updated `File` struct: Added `FolderID *uuid.UUID`, `Starred bool`, `Deleted bool`
- New structs:
  - `Folder`: Core folder model with hierarchy support
  - `FolderWithPath`: Folder + breadcrumb path
  - `FolderContents`: Combined folders + files response
  - `CreateFolderRequest`, `RenameFolderRequest`, `MoveFileRequest`, `FileSearchRequest`

#### 3. Database Layer: `internal/database/folders.go` (~500 lines)
- **Folder CRUD**:
  - `CreateFolder`, `GetFolderByID`, `RenameFolder` (with UNIQUE validation)
  - `SoftDeleteFolder`, `RestoreFolder`, `PermanentlyDeleteFolder`
- **Navigation**:
  - `ListRootFolders` (WHERE parent_folder_id IS NULL)
  - `ListSubfolders`, `GetFolderContents` (combined view)
  - `GetFolderPath` (recursive CTE for "/Photos/2024/Vacation" breadcrumbs)
- **File Operations**:
  - `MoveFile`, `StarFile`, `SoftDeleteFile`, `RestoreFile`
- **Virtual Views**:
  - `ListRecentFiles` (ORDER BY updated_at DESC)
  - `ListStarredFiles` (WHERE starred=true)
  - `ListDeletedFiles`, `ListDeletedFolders` (trash view)
- **Search**: `SearchFiles` with PostgreSQL full-text search (GIN index)

### ✅ Phase 2: HTTP Handlers (COMPLETE)

#### Folder Handlers: `internal/handlers/folders.go`
All endpoints return proper HTTP status codes and JSON responses:

**Core Folder Operations:**
- `POST /api/v1/folders` - Create folder (validates parent exists)
- `GET /api/v1/folders` - List root folders
- `GET /api/v1/folders/{id}` - Get folder contents (special "root" ID supported)
- `PUT /api/v1/folders/{id}` - Rename folder
- `DELETE /api/v1/folders/{id}` - Soft delete (move to trash)
- `GET /api/v1/folders/{id}/path` - Get breadcrumb path

**File Enhancement Operations:**
- `POST /api/v1/files/{id}/move` - Move file to different folder
- `POST /api/v1/files/{id}/star` - Toggle starred status

**Virtual View Endpoints:**
- `GET /api/v1/files/recent` - Recently modified files (limit 50)
- `GET /api/v1/files/starred` - Starred files
- `GET /api/v1/files/search?q=term` - Full-text search

**Trash Management:**
- `GET /api/v1/trash` - List deleted files + folders
- `POST /api/v1/trash/files/{id}/restore` - Restore file from trash
- `POST /api/v1/trash/folders/{id}/restore` - Restore folder from trash
- `DELETE /api/v1/trash/files/{id}` - Permanently delete file
- `DELETE /api/v1/trash/folders/{id}` - Permanently delete folder (cascades)

#### Upload Handler Updated: `internal/handlers/upload.go`
- Now accepts optional `folder_id` form parameter
- Updated `database.CreateFile()` signature to include `folderID *uuid.UUID`
- Files default to root if no folder_id provided

### 🔄 Phase 3: Routes Integration (PENDING)

Need to update `cmd/api/main.go` to register all new routes:

```go
folderHandler := handlers.NewFolderHandler()

// Folder routes
r.Route("/api/v1/folders", func(r chi.Router) {
    r.Use(middleware.RequireAuth)
    r.Post("/", folderHandler.CreateFolder)
    r.Get("/", folderHandler.ListFolders)
    r.Get("/{id}", folderHandler.GetFolderContents)
    r.Put("/{id}", folderHandler.RenameFolder)
    r.Delete("/{id}", folderHandler.DeleteFolder)
    r.Get("/{id}/path", folderHandler.GetFolderPath)
})

// File enhancement routes
r.Route("/api/v1/files", func(r chi.Router) {
    r.Use(middleware.RequireAuth)
    // ... existing routes ...
    r.Post("/{id}/move", folderHandler.MoveFile)
    r.Post("/{id}/star", folderHandler.StarFile)
    r.Get("/recent", folderHandler.ListRecentFiles)
    r.Get("/starred", folderHandler.ListStarredFiles)
    r.Get("/search", folderHandler.SearchFiles)
})

// Trash routes
r.Route("/api/v1/trash", func(r chi.Router) {
    r.Use(middleware.RequireAuth)
    r.Get("/", folderHandler.ListTrash)
    r.Post("/files/{id}/restore", folderHandler.RestoreFile)
    r.Post("/folders/{id}/restore", folderHandler.RestoreFolder)
    r.Delete("/files/{id}", folderHandler.PermanentlyDeleteFile)
    r.Delete("/folders/{id}", folderHandler.PermanentlyDeleteFolder)
})
```

### 🔄 Phase 4: Database Migration (PENDING)

Run migration on NAS:
```bash
# SSH to Synology NAS
ssh admin@your-server-ip

# Execute migration
sudo docker exec -i postgres-new psql -U superadmin -d pgdatabase < /volume1/docker/go-cloud/migrations/003_add_folders_support.sql

# Verify tables created
sudo docker exec postgres-new psql -U superadmin -d pgdatabase -c "\dt"
```

### 🔄 Phase 5: Rebuild & Test (PENDING)

```bash
# Rebuild container with new code
sudo docker compose down
sudo docker compose up -d

# Test folder creation
curl -X POST http://your-server-ip:8081/api/v1/folders \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"folder_name":"Photos"}'

# Test file upload to folder
curl -X POST http://your-server-ip:8081/api/v1/upload \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -F "file=@test.jpg" \
  -F "folder_id=FOLDER_UUID"

# Test virtual views
curl http://your-server-ip:8081/api/v1/files/recent \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## Architecture Highlights

### Google Drive Hybrid Approach
- **Hierarchical folders**: Real folder structure with parent_folder_id
- **Virtual views**: Recent, Starred, Trash don't duplicate data
- **Soft deletes**: Files/folders marked `deleted=true` for recovery
- **Full-text search**: PostgreSQL GIN indexes on filename

### Performance Optimizations
- **10+ specialized indexes**: B-tree for navigation, GIN for search, partial for filters
- **Recursive CTEs**: Efficient breadcrumb path queries (`GetFolderPath`)
- **Single query folder contents**: Combines folders + files in one SELECT
- **Parameterized queries**: SQL injection prevention + query plan caching

### NAS-Optimized Design
- **Estimated performance** (1M files on 4GB RAM NAS):
  - Database size: ~200MB data + ~150MB indexes = ~350MB total
  - Query time: <50ms for folder navigation
  - Memory usage: ~1GB for active queries
  - Supports 5-10M files before optimization needed

## Next Steps

1. **Update main.go**: Register all folder routes
2. **Run migration 003**: Add folder tables and indexes
3. **Rebuild container**: Deploy updated code
4. **Test endpoints**: Verify folder creation, navigation, virtual views
5. **Frontend integration**: Update UI to support folder hierarchy
6. **Documentation**: Update API docs with new endpoints

## API Examples

### Create Folder Hierarchy
```bash
# Create root folder "Photos"
POST /api/v1/folders
{"folder_name": "Photos"}
# Response: {"folder_id": "abc-123", ...}

# Create subfolder "2024" inside "Photos"
POST /api/v1/folders
{"folder_name": "2024", "parent_folder_id": "abc-123"}
# Response: {"folder_id": "def-456", ...}
```

### Upload File to Folder
```bash
POST /api/v1/upload
multipart/form-data:
  - file: binary
  - folder_id: "def-456"
```

### Navigate & Search
```bash
# Get folder contents
GET /api/v1/folders/abc-123

# Get breadcrumb path
GET /api/v1/folders/def-456/path
# Response: {"path": "/Photos/2024"}

# Search files
GET /api/v1/files/search?q=vacation

# Recent files
GET /api/v1/files/recent
```

### Trash Management
```bash
# Delete folder (soft)
DELETE /api/v1/folders/abc-123

# View trash
GET /api/v1/trash

# Restore from trash
POST /api/v1/trash/folders/abc-123/restore

# Permanent delete
DELETE /api/v1/trash/folders/abc-123
```

## Database Schema

```sql
-- folders table
CREATE TABLE folders (
    folder_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES cloudusers(user_id) ON DELETE CASCADE,
    parent_folder_id UUID REFERENCES folders(folder_id) ON DELETE CASCADE,
    folder_name TEXT NOT NULL,
    deleted BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, parent_folder_id, folder_name)
);

-- files table updates
ALTER TABLE files ADD COLUMN folder_id UUID REFERENCES folders(folder_id) ON DELETE SET NULL;
ALTER TABLE files ADD COLUMN starred BOOLEAN DEFAULT FALSE;
ALTER TABLE files ADD COLUMN deleted BOOLEAN DEFAULT FALSE;
```

## Completed Files

- ✅ `migrations/003_add_folders_support.sql` - Database schema
- ✅ `internal/models/models.go` - Updated models
- ✅ `internal/database/folders.go` - Database operations
- ✅ `internal/database/queries.go` - Updated CreateFile signature
- ✅ `internal/handlers/folders.go` - HTTP handlers
- ✅ `internal/handlers/upload.go` - Updated for folder support

## Pending Tasks

- ⏳ Update `cmd/api/main.go` - Register routes
- ⏳ Run migration 003 on NAS database
- ⏳ Rebuild Docker container
- ⏳ Test all endpoints
- ⏳ Update API documentation
- ⏳ Frontend integration
