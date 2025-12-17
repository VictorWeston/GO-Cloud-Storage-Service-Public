# Bug Fixes - November 26, 2025

## Issues Identified and Fixed

### 1. ✅ DELETE /api/v1/files/{id} - Permanent Delete Instead of Trash
**Problem**: When deleting a file, it was permanently removed from database and disk instead of being moved to trash (soft delete).

**Root Cause**: `FileHandler.DeleteFile()` was executing hard delete with `DELETE FROM files` SQL and `os.Remove()` for physical file.

**Fix**: Changed to call `database.SoftDeleteFile()` which sets `deleted = true` flag.

**Files Changed**:
- `internal/handlers/files.go`: Replaced permanent delete logic with `SoftDeleteFile()` call
- Removed unused `os` import

**Impact**: Files now appear in trash after deletion and can be restored via `/api/v1/trash/files/{id}/restore`

---

### 2. ✅ Search Not Supporting Partial Matches
**Problem**: 
- `GET /api/v1/files/search?q=Whats` returned 0 results
- `GET /api/v1/files/search?q=WhatsApp` returned 2 results  
- Only full words or complete filenames worked

**Root Cause**: Using PostgreSQL full-text search (`to_tsvector` and `plainto_tsquery`) which only matches complete words, not partial strings.

**Fix**: Changed to `ILIKE` pattern matching with `%` wildcards for substring search.

**Query Before**:
```sql
WHERE to_tsvector('english', filename) @@ plainto_tsquery('english', $2)
```

**Query After**:
```sql
WHERE filename ILIKE $2  -- with searchPattern = "%" + searchTerm + "%"
```

**Files Changed**:
- `internal/database/folders.go`: Updated `SearchFiles()` function

**Impact**: Partial queries now work (e.g., "Whats" matches "WhatsApp Image 2025.jpeg")

---

### 3. ✅ POST /api/v1/files/{id}/star - Response Shows Wrong Status
**Problem**: 
- Request: `{"starred": true}`
- Response: `{"starred": false, ...}` but file was actually starred
- Next GET /api/v1/files/starred correctly showed the file

**Root Cause**: `GetFileByID()` was not selecting `starred`, `deleted`, or `folder_id` columns from database, so these fields always returned zero values.

**Fix**: Updated `GetFileByID()` to select all file columns including `starred`, `deleted`, `folder_id`.

**Files Changed**:
- `internal/database/queries.go`: Added missing columns to SELECT and Scan

**Impact**: StarFile endpoint now returns correct updated status immediately

---

### 4. ✅ DELETE /api/v1/trash/folders/{id} - Not Cascading to Subfolders
**Problem**: When permanently deleting a folder, only files in immediate folder were deleted, not files in subfolders or the subfolders themselves.

**Root Cause**: `PermanentlyDeleteFolder()` only deleted:
```sql
DELETE FROM files WHERE folder_id = $1  -- only immediate folder
DELETE FROM folders WHERE folder_id = $1  -- only the folder itself
```

**Fix**: Used recursive CTE to find all subfolders, then delete all files and folders using `ANY()` array matching.

**New Logic**:
1. Recursive query finds all subfolder IDs (including root folder)
2. Delete all files in ALL subfolders: `DELETE FROM files WHERE folder_id = ANY($subfolderIDs)`
3. Delete all subfolders: `DELETE FROM folders WHERE folder_id = ANY($subfolderIDs)`

**Files Changed**:
- `internal/database/folders.go`: Rewrote `PermanentlyDeleteFolder()` with recursive CTE
- Added import for `github.com/lib/pq` (for `pq.Array()`)

**Impact**: Permanent folder deletion now properly removes entire folder tree including all nested subfolders and their files

---

## Testing Instructions

After pulling these changes and rebuilding containers:

### Test 1: Soft Delete Files
```bash
# Delete a file
DELETE /api/v1/files/{file_id}

# Verify it appears in trash
GET /api/v1/trash
# Should show file in "files" array

# Restore it
POST /api/v1/trash/files/{file_id}/restore

# Verify it's back
GET /api/v1/files
```

### Test 2: Partial Search
```bash
# Upload "WhatsApp Image 2025.jpeg"
# Search with partial term
GET /api/v1/files/search?q=Whats
GET /api/v1/files/search?q=Image
GET /api/v1/files/search?q=2025

# All should return the file
```

### Test 3: Star Status
```bash
# Star a file
POST /api/v1/files/{id}/star
Body: {"starred": true}

# Response should immediately show "starred": true

# Verify in starred list
GET /api/v1/files/starred
```

### Test 4: Cascade Folder Delete
```bash
# Create folder tree: Photos -> 2024 -> Vacation
POST /api/v1/folders  # Photos
POST /api/v1/folders  # 2024 (parent: Photos)
POST /api/v1/folders  # Vacation (parent: 2024)

# Upload files to each folder
POST /api/v1/upload (folder_id: Photos)
POST /api/v1/upload (folder_id: 2024)
POST /api/v1/upload (folder_id: Vacation)

# Permanently delete root folder
DELETE /api/v1/trash/folders/{Photos_id}

# Verify all subfolders and files are gone
GET /api/v1/folders  # Should not show any of the 3 folders
GET /api/v1/files    # Should not show any of the 3 files
```

---

## Deployment

```bash
cd /volume1/docker/go-cloud
git pull
sudo docker compose down
sudo docker compose up -d --build
```

All fixes verified with `go build` - no compilation errors.
