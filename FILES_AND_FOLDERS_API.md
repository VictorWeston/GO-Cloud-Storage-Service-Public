# Files and Folders API Guide

Complete reference for file and folder operations including database structure, request/response formats, and examples.

---

## Table of Contents
1. [Authentication](#authentication)
2. [Database Structure](#database-structure)
3. [File Endpoints](#file-endpoints)
4. [Folder Endpoints](#folder-endpoints)
5. [Upload & Download](#upload--download)
6. [Virtual Views](#virtual-views)
7. [Trash Management](#trash-management)
8. [Complete Examples](#complete-examples)

---

## Authentication

All endpoints require authentication using one of two methods:

### Regular Users (JWT)
```http
Authorization: Bearer {jwt_token}
```

Regular user accounts authenticate using JWT tokens:
- Obtained via `/api/v1/login` endpoint
- Token expires after 15 minutes
- Can be refreshed using `/api/v1/refresh` endpoint
- Required for creating/managing service accounts

### Service Accounts (API Key)
```http
X-API-Key: {api_key}
```

Service accounts authenticate using API keys:
- Format: `sk_` + base64url(256-bit random) = 44 characters
- **Never expires** - no refresh needed
- Created by regular users via `/api/v1/service-accounts` endpoint
- **Required for all service account requests** - JWT authentication will not work

**Important Notes:**
- Service accounts **MUST** use `X-API-Key` header authentication
- Service accounts **CANNOT** use JWT (`Authorization: Bearer`) - requests will fail with 401 Unauthorized
- Once authenticated, service accounts have the same file/folder permissions as regular users
- Service accounts cannot create other service accounts or manage API keys
- See [SERVICE_ACCOUNTS.md](SERVICE_ACCOUNTS.md) for complete service account documentation

**Example Requests:**

Regular user with JWT:
```bash
curl -X GET http://your-server-ip:8081/api/v1/files \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

Service account with API key:
```bash
curl -X GET http://your-server-ip:8081/api/v1/files \
  -H "X-API-Key: sk_AbCdEf1234567890..."
```

---

## Database Structure

### Files Table (PostgreSQL)

```sql
CREATE TABLE files (
    file_id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES cloudusers(user_id) ON DELETE CASCADE,
    folder_id     UUID REFERENCES folders(folder_id) ON DELETE SET NULL,
    filename      VARCHAR(255) NOT NULL,
    file_path     TEXT NOT NULL,
    file_size     BIGINT NOT NULL,
    mime_type     VARCHAR(100),
    starred       BOOLEAN DEFAULT false,
    deleted       BOOLEAN DEFAULT false,
    created_at    TIMESTAMP DEFAULT NOW(),
    updated_at    TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_files_user_id ON files(user_id);
CREATE INDEX idx_files_folder_id ON files(folder_id);
CREATE INDEX idx_files_deleted ON files(deleted);
CREATE INDEX idx_files_starred ON files(starred);
```

**Column Descriptions:**

| Column | Type | Description | Nullable |
|--------|------|-------------|----------|
| `file_id` | UUID | Unique file identifier (primary key) | No |
| `user_id` | UUID | Owner of the file | No |
| `folder_id` | UUID | Parent folder (NULL = root level) | Yes |
| `filename` | VARCHAR(255) | Original filename | No |
| `file_path` | TEXT | Physical path on disk (not exposed in API) | No |
| `file_size` | BIGINT | File size in bytes | No |
| `mime_type` | VARCHAR(100) | Content type (e.g., "image/jpeg") | Yes |
| `starred` | BOOLEAN | User-marked favorite | No |
| `deleted` | BOOLEAN | Soft delete flag (in trash) | No |
| `created_at` | TIMESTAMP | Upload timestamp | No |
| `updated_at` | TIMESTAMP | Last modification timestamp | No |

**Key Behaviors:**
- `folder_id = NULL` → File is at root level (not in any folder)
- `ON DELETE SET NULL` → If folder is deleted, file becomes orphaned (stays in root)
- `deleted = true` → File is in trash (not permanently deleted)
- User isolation enforced: All queries include `WHERE user_id = $current_user`

---

### Folders Table (PostgreSQL)

```sql
CREATE TABLE folders (
    folder_id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES cloudusers(user_id) ON DELETE CASCADE,
    parent_folder_id UUID REFERENCES folders(folder_id) ON DELETE CASCADE,
    folder_name      VARCHAR(255) NOT NULL,
    deleted          BOOLEAN DEFAULT false,
    created_at       TIMESTAMP DEFAULT NOW(),
    updated_at       TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_folders_user_id ON folders(user_id);
CREATE INDEX idx_folders_parent_folder_id ON folders(parent_folder_id);
CREATE INDEX idx_folders_deleted ON folders(deleted);
```

**Column Descriptions:**

| Column | Type | Description | Nullable |
|--------|------|-------------|----------|
| `folder_id` | UUID | Unique folder identifier (primary key) | No |
| `user_id` | UUID | Owner of the folder | No |
| `parent_folder_id` | UUID | Parent folder (NULL = root level) | Yes |
| `folder_name` | VARCHAR(255) | Folder name | No |
| `deleted` | BOOLEAN | Soft delete flag (in trash) | No |
| `created_at` | TIMESTAMP | Creation timestamp | No |
| `updated_at` | TIMESTAMP | Last modification timestamp | No |

**Key Behaviors:**
- `parent_folder_id = NULL` → Root-level folder
- `ON DELETE CASCADE` → Deleting parent folder deletes all subfolders
- Hierarchy: Unlimited nesting depth supported
- Path traversal: Use recursive CTEs to get full folder path

---

## File Endpoints

### 1. List Files

Get all files for the authenticated user.

**Request:**
```http
GET /api/v1/files
Authorization: Bearer {jwt_token}
```

**Response:** `200 OK`
```json
{
  "files": [
    {
      "file_id": "518d6e0e-95e3-4bba-a6f1-12ee8afb73f7",
      "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
      "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
      "filename": "photo.jpg",
      "file_size": 24315,
      "mime_type": "image/jpeg",
      "starred": false,
      "deleted": false,
      "created_at": "2025-11-26T13:25:23.50864+05:30",
      "updated_at": "2025-11-26T13:28:37.946186+05:30"
    },
    {
      "file_id": "3735e81d-4741-4538-9ef2-b626ffef30d9",
      "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
      "folder_id": null,
      "filename": "document.pdf",
      "file_size": 1048576,
      "mime_type": "application/pdf",
      "starred": true,
      "deleted": false,
      "created_at": "2025-11-25T10:15:30.123456+05:30",
      "updated_at": "2025-11-25T10:15:30.123456+05:30"
    }
  ],
  "count": 2
}
```

**Notes:**
- Returns only non-deleted files (`deleted = false`)
- Files without `folder_id` are at root level
- `file_path` is never included in API responses (security)

---

### 2. Get File Metadata

Retrieve metadata for a specific file.

**Request:**
```http
GET /api/v1/files/{file_id}
Authorization: Bearer {jwt_token}
```

**Path Parameters:**
- `file_id` (UUID): Unique file identifier

**Response:** `200 OK`
```json
{
  "file_id": "518d6e0e-95e3-4bba-a6f1-12ee8afb73f7",
  "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
  "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
  "filename": "photo.jpg",
  "file_size": 24315,
  "mime_type": "image/jpeg",
  "starred": false,
  "deleted": false,
  "created_at": "2025-11-26T13:25:23.50864+05:30",
  "updated_at": "2025-11-26T13:28:37.946186+05:30"
}
```

**Error Responses:**
- `400 Bad Request` - Invalid file_id format
- `404 Not Found` - File doesn't exist or doesn't belong to user

---

### 3. Move File to Folder

Move a file to a different folder or root.

**Request:**
```http
POST /api/v1/files/{id}/move
Authorization: Bearer {jwt_token}
Content-Type: application/json

{
  "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32"
}
```

**Path Parameters:**
- `id` (UUID): File to move

**Request Body:**
```json
{
  "folder_id": "uuid-string-or-null"
}
```

**Body Properties:**
- `folder_id` (UUID | null): Destination folder
  - UUID: Move to specific folder
  - `null`: Move to root level

**Response:** `200 OK`
```json
{
  "file_id": "518d6e0e-95e3-4bba-a6f1-12ee8afb73f7",
  "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
  "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
  "filename": "photo.jpg",
  "file_size": 24315,
  "mime_type": "image/jpeg",
  "starred": false,
  "deleted": false,
  "created_at": "2025-11-26T13:25:23.50864+05:30",
  "updated_at": "2025-11-26T14:30:15.123456+05:30"
}
```

**Notes:**
- Validates destination folder exists and belongs to user
- Updates `updated_at` timestamp
- Cannot move deleted files

---

### 4. Star/Unstar File

Mark file as starred (favorite).

**Request:**
```http
POST /api/v1/files/{id}/star
Authorization: Bearer {jwt_token}
Content-Type: application/json

{
  "starred": true
}
```

**Path Parameters:**
- `id` (UUID): File to star/unstar

**Request Body:**
```json
{
  "starred": true
}
```

**Body Properties:**
- `starred` (boolean): `true` to star, `false` to unstar

**Response:** `200 OK`
```json
{
  "file_id": "518d6e0e-95e3-4bba-a6f1-12ee8afb73f7",
  "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
  "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
  "filename": "photo.jpg",
  "file_size": 24315,
  "mime_type": "image/jpeg",
  "starred": true,
  "deleted": false,
  "created_at": "2025-11-26T13:25:23.50864+05:30",
  "updated_at": "2025-11-26T14:35:20.987654+05:30"
}
```

**Notes:**
- Immediately updates starred status
- Response now includes updated `starred` value (bug fixed)
- Cannot star deleted files

---

### 5. Delete File (Soft Delete)

Move file to trash (recoverable).

**Request:**
```http
DELETE /api/v1/files/{file_id}
Authorization: Bearer {jwt_token}
```

**Path Parameters:**
- `file_id` (UUID): File to delete

**Response:** `204 No Content`

**Database Change:**
```sql
UPDATE files 
SET deleted = true, updated_at = NOW()
WHERE file_id = '...' AND user_id = '...'
```

**Notes:**
- File remains in database with `deleted = true`
- Physical file remains on disk
- File appears in trash (GET /api/v1/trash)
- Can be restored (POST /api/v1/trash/files/{id}/restore)
- Does NOT permanently delete

---

## Folder Endpoints

### 1. Create Folder

Create a new folder at root or within another folder.

**Request:**
```http
POST /api/v1/folders
Authorization: Bearer {jwt_token}
Content-Type: application/json

{
  "folder_name": "Photos",
  "parent_folder_id": null
}
```

**Request Body:**
```json
{
  "folder_name": "string",
  "parent_folder_id": "uuid-or-null"
}
```

**Body Properties:**
- `folder_name` (string, required): Folder name (max 255 chars)
- `parent_folder_id` (UUID | null, optional): Parent folder
  - `null` or omitted: Create at root level
  - UUID: Create inside parent folder

**Response:** `201 Created`
```json
{
  "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
  "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
  "parent_folder_id": null,
  "folder_name": "Photos",
  "deleted": false,
  "created_at": "2025-11-26T15:00:00.123456+05:30",
  "updated_at": "2025-11-26T15:00:00.123456+05:30"
}
```

**Error Responses:**
- `400 Bad Request` - Missing folder_name
- `404 Not Found` - Parent folder doesn't exist or doesn't belong to user

**Examples:**

Root folder:
```json
{
  "folder_name": "Documents"
}
```

Nested folder:
```json
{
  "folder_name": "2024",
  "parent_folder_id": "abc-photos-folder-uuid"
}
```

---

### 2. List Root Folders

Get all root-level folders (no parent).

**Request:**
```http
GET /api/v1/folders
Authorization: Bearer {jwt_token}
```

**Response:** `200 OK`
```json
{
  "folders": [
    {
      "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
      "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
      "parent_folder_id": null,
      "folder_name": "Photos",
      "deleted": false,
      "created_at": "2025-11-26T15:00:00.123456+05:30",
      "updated_at": "2025-11-26T15:00:00.123456+05:30"
    },
    {
      "folder_id": "abc-123-def-456",
      "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
      "parent_folder_id": null,
      "folder_name": "Documents",
      "deleted": false,
      "created_at": "2025-11-25T10:00:00.000000+05:30",
      "updated_at": "2025-11-25T10:00:00.000000+05:30"
    }
  ],
  "count": 2
}
```

**Notes:**
- Returns only folders where `parent_folder_id IS NULL`
- Excludes deleted folders
- Sorted by creation date (newest first)

---

### 3. Get Folder Contents

Get all files and subfolders inside a specific folder.

**Request:**
```http
GET /api/v1/folders/{id}
Authorization: Bearer {jwt_token}
```

**Path Parameters:**
- `id` (UUID): Folder to inspect

**Response:** `200 OK`
```json
{
  "folder": {
    "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
    "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
    "parent_folder_id": null,
    "folder_name": "Photos",
    "deleted": false,
    "created_at": "2025-11-26T15:00:00.123456+05:30",
    "updated_at": "2025-11-26T15:00:00.123456+05:30"
  },
  "subfolders": [
    {
      "folder_id": "sub-folder-uuid-123",
      "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
      "parent_folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
      "folder_name": "2024",
      "deleted": false,
      "created_at": "2025-11-26T15:05:00.000000+05:30",
      "updated_at": "2025-11-26T15:05:00.000000+05:30"
    }
  ],
  "files": [
    {
      "file_id": "518d6e0e-95e3-4bba-a6f1-12ee8afb73f7",
      "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
      "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
      "filename": "photo.jpg",
      "file_size": 24315,
      "mime_type": "image/jpeg",
      "starred": false,
      "deleted": false,
      "created_at": "2025-11-26T13:25:23.50864+05:30",
      "updated_at": "2025-11-26T13:28:37.946186+05:30"
    }
  ]
}
```

**Notes:**
- Returns folder metadata + subfolders + files
- Only direct children (not recursive)
- Both files and subfolders exclude deleted items
- Empty folders return `"subfolders": []` and `"files": []`

---

### 4. Get Folder Path

Get the full hierarchical path of a folder (e.g., `/Photos/2024/Vacation`).

**Request:**
```http
GET /api/v1/folders/{id}/path
Authorization: Bearer {jwt_token}
```

**Path Parameters:**
- `id` (UUID): Folder to get path for

**Response:** `200 OK`
```json
{
  "path": "/Photos/2024/Vacation"
}
```

**Database Query (Recursive CTE):**
```sql
WITH RECURSIVE folder_path AS (
    -- Base case: start with the requested folder
    SELECT folder_id, parent_folder_id, folder_name, 0 as depth
    FROM folders
    WHERE folder_id = $1 AND user_id = $2
    
    UNION
    
    -- Recursive case: walk up to parent folders
    SELECT f.folder_id, f.parent_folder_id, f.folder_name, fp.depth + 1
    FROM folders f
    INNER JOIN folder_path fp ON f.folder_id = fp.parent_folder_id
)
SELECT folder_name FROM folder_path ORDER BY depth DESC;
```

**Result Processing:**
- Root-level folder: `/FolderName`
- Nested folder: `/Parent/Child/GrandChild`
- Each level separated by `/`

**Notes:**
- Useful for breadcrumb navigation
- Shows full ancestry from root to target folder
- Returns 404 if folder doesn't exist or doesn't belong to user

---

### 5. Rename Folder

Change the name of an existing folder.

**Request:**
```http
PUT /api/v1/folders/{id}
Authorization: Bearer {jwt_token}
Content-Type: application/json

{
  "folder_name": "New Name"
}
```

**Path Parameters:**
- `id` (UUID): Folder to rename

**Request Body:**
```json
{
  "folder_name": "string"
}
```

**Body Properties:**
- `folder_name` (string, required): New folder name

**Response:** `200 OK`
```json
{
  "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
  "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
  "parent_folder_id": null,
  "folder_name": "New Name",
  "deleted": false,
  "created_at": "2025-11-26T15:00:00.123456+05:30",
  "updated_at": "2025-11-26T16:30:00.789012+05:30"
}
```

**Notes:**
- Updates `updated_at` timestamp
- Cannot rename deleted folders
- Does not move folder or affect hierarchy

---

### 6. Delete Folder (Soft Delete)

Move folder to trash (recoverable).

**Request:**
```http
DELETE /api/v1/folders/{id}
Authorization: Bearer {jwt_token}
```

**Path Parameters:**
- `id` (UUID): Folder to delete

**Response:** `204 No Content`

**Database Change:**
```sql
UPDATE folders 
SET deleted = true, updated_at = NOW()
WHERE folder_id = '...' AND user_id = '...'
```

**Notes:**
- Only marks folder as deleted (`deleted = true`)
- Files inside folder remain accessible (become orphaned)
- Subfolders are NOT automatically deleted
- Folder appears in trash (GET /api/v1/trash)
- Can be restored (POST /api/v1/trash/folders/{id}/restore)

---

## Upload & Download

### Upload File

Upload a file with optional folder assignment.

**Request:**
```http
POST /api/v1/upload
Authorization: Bearer {jwt_token}
Content-Type: multipart/form-data

------WebKitFormBoundary
Content-Disposition: form-data; name="file"; filename="photo.jpg"
Content-Type: image/jpeg

<binary data>
------WebKitFormBoundary
Content-Disposition: form-data; name="folder_id"

4ea30a93-7659-4143-8906-52cb1fd50a32
------WebKitFormBoundary--
```

**Form Fields:**
- `file` (required): File to upload
- `folder_id` (optional): Destination folder UUID
  - If omitted: File uploaded to root level
  - If provided: Must exist and belong to user

**Response:** `201 Created`
```json
{
  "file_id": "518d6e0e-95e3-4bba-a6f1-12ee8afb73f7",
  "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
  "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
  "filename": "photo.jpg",
  "file_size": 24315,
  "mime_type": "image/jpeg",
  "starred": false,
  "deleted": false,
  "created_at": "2025-11-26T13:25:23.50864+05:30",
  "updated_at": "2025-11-26T13:25:23.50864+05:30"
}
```

**Physical Storage:**
- Path: `uploads/{user_id}/{file_id}_{filename}`
- Example: `uploads/5eb1b215-0692.../518d6e0e-95e3...photo.jpg`
- User isolation: Each user has separate directory

**cURL Example:**
```bash
# Upload to root
curl -X POST http://your-server-ip:8081/api/v1/upload \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@photo.jpg"

# Upload to folder
curl -X POST http://your-server-ip:8081/api/v1/upload \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@photo.jpg" \
  -F "folder_id=4ea30a93-7659-4143-8906-52cb1fd50a32"
```

---

### Download File

Download file content.

**Request:**
```http
GET /api/v1/download/{file_id}
Authorization: Bearer {jwt_token}
```

**Path Parameters:**
- `file_id` (UUID): File to download

**Response:** `200 OK`
```
Content-Type: image/jpeg
Content-Disposition: attachment; filename="photo.jpg"
Content-Length: 24315

<binary file data>
```

**Response Headers:**
- `Content-Type`: File's MIME type
- `Content-Disposition`: Triggers browser download with original filename
- `Content-Length`: File size in bytes

**Notes:**
- Verifies user owns the file before serving
- Cannot download deleted files
- Streams file directly from disk

**cURL Example:**
```bash
curl -X GET http://your-server-ip:8081/api/v1/download/518d6e0e-95e3-4bba-a6f1-12ee8afb73f7 \
  -H "Authorization: Bearer $TOKEN" \
  -o downloaded-photo.jpg
```

---

## Virtual Views

### 1. Recent Files

Get recently modified files (last 50 by default).

**Request:**
```http
GET /api/v1/files/recent
Authorization: Bearer {jwt_token}
```

**Response:** `200 OK`
```json
{
  "files": [
    {
      "file_id": "latest-file-uuid",
      "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
      "folder_id": null,
      "filename": "latest.pdf",
      "file_size": 2048,
      "mime_type": "application/pdf",
      "starred": false,
      "deleted": false,
      "created_at": "2025-11-26T17:00:00.000000+05:30",
      "updated_at": "2025-11-26T17:00:00.000000+05:30"
    }
  ],
  "count": 1
}
```

**Database Query:**
```sql
SELECT * FROM files
WHERE user_id = $1 AND deleted = false
ORDER BY updated_at DESC
LIMIT 50
```

**Notes:**
- Sorted by `updated_at` (most recent first)
- Limit: 50 files
- Excludes deleted files
- Useful for "Recently Modified" view

---

### 2. Starred Files

Get all files marked as starred.

**Request:**
```http
GET /api/v1/files/starred
Authorization: Bearer {jwt_token}
```

**Response:** `200 OK`
```json
{
  "files": [
    {
      "file_id": "starred-file-uuid",
      "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
      "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
      "filename": "important.docx",
      "file_size": 51200,
      "mime_type": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
      "starred": true,
      "deleted": false,
      "created_at": "2025-11-20T10:00:00.000000+05:30",
      "updated_at": "2025-11-26T14:00:00.000000+05:30"
    }
  ],
  "count": 1
}
```

**Database Query:**
```sql
SELECT * FROM files
WHERE user_id = $1 AND starred = true AND deleted = false
ORDER BY created_at DESC
```

**Notes:**
- Only files with `starred = true`
- Excludes deleted files
- Sorted by creation date
- Useful for "Favorites" or "Important Files" view

---

### 3. Search Files

Search files by filename (full-text search).

**Request:**
```http
GET /api/v1/files/search?q=WhatsApp
Authorization: Bearer {jwt_token}
```

**Query Parameters:**
- `q` (string, required): Search term

**Response:** `200 OK`
```json
{
  "files": [
    {
      "file_id": "518d6e0e-95e3-4bba-a6f1-12ee8afb73f7",
      "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
      "folder_id": "4ea30a93-7659-4143-8906-52cb1fd50a32",
      "filename": "WhatsApp Image 2025-10-31.jpeg",
      "file_size": 24315,
      "mime_type": "image/jpeg",
      "starred": true,
      "deleted": false,
      "created_at": "2025-11-26T13:25:23.50864+05:30",
      "updated_at": "2025-11-26T13:29:45.418709+05:30"
    }
  ],
  "count": 1
}
```

**Database Query:**
```sql
SELECT * FROM files
WHERE user_id = $1 
  AND deleted = false
  AND to_tsvector('english', filename) @@ plainto_tsquery('english', $2)
ORDER BY updated_at DESC
LIMIT 50
```

**Search Behavior:**
- Full-text search using PostgreSQL's `tsvector`
- Tokenizes words: "WhatsApp Image" → ["WhatsApp", "Image"]
- Matches complete words only (not partial)
- Case-insensitive
- Examples:
  - `q=WhatsApp` → Matches "WhatsApp Image.jpg" ✓
  - `q=Image` → Matches "WhatsApp Image.jpg" ✓
  - `q=Whats` → Does NOT match "WhatsApp Image.jpg" ✗

**cURL Example:**
```bash
curl -X GET "http://your-server-ip:8081/api/v1/files/search?q=report" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Trash Management

### 1. List Trash Contents

Get all deleted files and folders.

**Request:**
```http
GET /api/v1/trash
Authorization: Bearer {jwt_token}
```

**Response:** `200 OK`
```json
{
  "files": [
    {
      "file_id": "deleted-file-uuid",
      "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
      "folder_id": null,
      "filename": "old-document.pdf",
      "file_size": 10240,
      "mime_type": "application/pdf",
      "starred": false,
      "deleted": true,
      "created_at": "2025-11-20T10:00:00.000000+05:30",
      "updated_at": "2025-11-26T18:00:00.000000+05:30"
    }
  ],
  "folders": [
    {
      "folder_id": "deleted-folder-uuid",
      "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
      "parent_folder_id": null,
      "folder_name": "Old Photos",
      "deleted": true,
      "created_at": "2025-11-15T12:00:00.000000+05:30",
      "updated_at": "2025-11-26T18:05:00.000000+05:30"
    }
  ],
  "count": 2
}
```

**Notes:**
- Returns all items where `deleted = true`
- Includes both files and folders
- `updated_at` shows when item was deleted
- Items remain in database and on disk

---

### 2. Restore File from Trash

Recover a deleted file.

**Request:**
```http
POST /api/v1/trash/files/{id}/restore
Authorization: Bearer {jwt_token}
```

**Path Parameters:**
- `id` (UUID): File to restore

**Response:** `200 OK`
```json
{
  "file_id": "restored-file-uuid",
  "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
  "folder_id": null,
  "filename": "restored-document.pdf",
  "file_size": 10240,
  "mime_type": "application/pdf",
  "starred": false,
  "deleted": false,
  "created_at": "2025-11-20T10:00:00.000000+05:30",
  "updated_at": "2025-11-26T18:30:00.000000+05:30"
}
```

**Database Change:**
```sql
UPDATE files 
SET deleted = false, updated_at = NOW()
WHERE file_id = $1 AND user_id = $2 AND deleted = true
```

**Notes:**
- Sets `deleted = false`
- File reappears in normal file listings
- Restores to original folder (if folder still exists)
- Cannot restore if file is not in trash

---

### 3. Restore Folder from Trash

Recover a deleted folder.

**Request:**
```http
POST /api/v1/trash/folders/{id}/restore
Authorization: Bearer {jwt_token}
```

**Path Parameters:**
- `id` (UUID): Folder to restore

**Response:** `200 OK`
```json
{
  "folder_id": "restored-folder-uuid",
  "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
  "parent_folder_id": null,
  "folder_name": "Restored Photos",
  "deleted": false,
  "created_at": "2025-11-15T12:00:00.000000+05:30",
  "updated_at": "2025-11-26T18:35:00.000000+05:30"
}
```

**Notes:**
- Restores folder but NOT its files (files must be restored separately)
- Subfolders remain deleted

---

### 4. Permanently Delete File

Remove file from database and disk (cannot be undone).

**Request:**
```http
DELETE /api/v1/trash/files/{id}
Authorization: Bearer {jwt_token}
```

**Path Parameters:**
- `id` (UUID): File to permanently delete

**Response:** `204 No Content`

**Actions Performed:**
1. Verify file is in trash (`deleted = true`)
2. Delete database record: `DELETE FROM files WHERE file_id = $1`
3. Delete physical file: `os.Remove(file_path)`

**Notes:**
- File must be in trash first (cannot skip trash)
- Irreversible operation
- Frees up disk space

---

### 5. Permanently Delete Folder

Remove folder and ALL its contents from database (cannot be undone).

**Request:**
```http
DELETE /api/v1/trash/folders/{id}
Authorization: Bearer {jwt_token}
```

**Path Parameters:**
- `id` (UUID): Folder to permanently delete

**Response:** `204 No Content`

**Actions Performed (Recursive):**
```sql
-- Step 1: Get all subfolders recursively
WITH RECURSIVE subfolder_tree AS (
    SELECT folder_id FROM folders WHERE folder_id = $1
    UNION
    SELECT f.folder_id FROM folders f
    INNER JOIN subfolder_tree st ON f.parent_folder_id = st.folder_id
)

-- Step 2: Delete all files in all subfolders
DELETE FROM files WHERE folder_id = ANY(subfolder_ids);

-- Step 3: Delete all subfolders
DELETE FROM folders WHERE folder_id = ANY(subfolder_ids);
```

**Notes:**
- Recursively deletes ALL subfolders and their files
- Folder can be in trash or not (permanent delete from anywhere)
- Physical files are NOT deleted from disk (only database records)
- Irreversible operation

---

## Complete Examples

### Example 1: Organize Files by Year

Create folder structure and move files.

```bash
TOKEN="your-jwt-token"
API="http://your-server-ip:8081/api/v1"

# Step 1: Create root folder
PHOTOS=$(curl -s -X POST "$API/folders" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"folder_name":"Photos"}' | jq -r '.folder_id')

# Step 2: Create year subfolder
YEAR_2024=$(curl -s -X POST "$API/folders" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"folder_name\":\"2024\",\"parent_folder_id\":\"$PHOTOS\"}" | jq -r '.folder_id')

# Step 3: Upload file to 2024 folder
curl -X POST "$API/upload" \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@vacation.jpg" \
  -F "folder_id=$YEAR_2024"

# Step 4: Get folder path
curl -X GET "$API/folders/$YEAR_2024/path" \
  -H "Authorization: Bearer $TOKEN"
# Response: {"path":"/Photos/2024"}
```

**Result Structure:**
```
/Photos/
  └── 2024/
      └── vacation.jpg
```

---

### Example 2: CRM Call Recording Storage

Structure for multi-tenant call recordings.

```javascript
const API_KEY = 'sk_your_service_account_key';
const API_BASE = 'http://your-server-ip:8081/api/v1';

async function storeCallRecording(orgId, agentId, callFile) {
  // Create org folder
  const orgFolder = await fetch(`${API_BASE}/folders`, {
    method: 'POST',
    headers: {
      'X-API-Key': API_KEY,
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({ folder_name: `org-${orgId}` })
  }).then(r => r.json());

  // Create agent folder
  const agentFolder = await fetch(`${API_BASE}/folders`, {
    method: 'POST',
    headers: {
      'X-API-Key': API_KEY,
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      folder_name: `agent-${agentId}`,
      parent_folder_id: orgFolder.folder_id
    })
  }).then(r => r.json());

  // Upload recording
  const formData = new FormData();
  formData.append('file', callFile);
  formData.append('folder_id', agentFolder.folder_id);

  const uploadResult = await fetch(`${API_BASE}/upload`, {
    method: 'POST',
    headers: { 'X-API-Key': API_KEY },
    body: formData
  }).then(r => r.json());

  return uploadResult;
}

// Usage
const recording = new File(['...'], 'call-2025-11-26.mp3');
await storeCallRecording('123', '456', recording);
```

**Result Structure:**
```
/org-123/
  └── agent-456/
      └── call-2025-11-26.mp3
```

---

### Example 3: Smart File Management

Star important files, search, and organize.

```python
import requests

TOKEN = "your-jwt-token"
API = "http://your-server-ip:8081/api/v1"
headers = {"Authorization": f"Bearer {TOKEN}"}

# Search for reports
response = requests.get(f"{API}/files/search?q=report", headers=headers)
reports = response.json()['files']

# Star all reports
for report in reports:
    requests.post(
        f"{API}/files/{report['file_id']}/star",
        headers={**headers, "Content-Type": "application/json"},
        json={"starred": True}
    )

# Get starred files
starred = requests.get(f"{API}/files/starred", headers=headers).json()
print(f"Starred {len(starred['files'])} reports")

# Create archive folder
archive = requests.post(
    f"{API}/folders",
    headers={**headers, "Content-Type": "application/json"},
    json={"folder_name": "Archive"}
).json()

# Move old files to archive
recent = requests.get(f"{API}/files/recent", headers=headers).json()
for file in recent['files']:
    if file['created_at'] < "2025-01-01":
        requests.post(
            f"{API}/files/{file['file_id']}/move",
            headers={**headers, "Content-Type": "application/json"},
            json={"folder_id": archive['folder_id']}
        )
```

---

## Error Responses

All endpoints may return these errors:

### 400 Bad Request
```json
{
  "error": "Bad Request",
  "message": "Invalid request body"
}
```

Common causes:
- Missing required fields
- Invalid UUID format
- Invalid JSON

---

### 401 Unauthorized
```json
{
  "error": "Unauthorized",
  "message": "Invalid or expired token"
}
```

Common causes:
- Missing Authorization header
- Expired JWT token
- Invalid API key

---

### 404 Not Found
```json
{
  "error": "Not Found",
  "message": "File not found"
}
```

Common causes:
- Resource doesn't exist
- Resource belongs to different user
- Resource is deleted (when not querying trash)

---

### 500 Internal Server Error
```json
{
  "error": "Internal Server Error",
  "message": "Failed to create folder"
}
```

Check server logs for details.

---

## Summary Tables

### File Properties

| Property | Type | Nullable | Description |
|----------|------|----------|-------------|
| `file_id` | UUID | No | Unique identifier |
| `user_id` | UUID | No | Owner |
| `folder_id` | UUID | Yes | Parent folder (null = root) |
| `filename` | string | No | Original filename |
| `file_size` | integer | No | Size in bytes |
| `mime_type` | string | Yes | Content type |
| `starred` | boolean | No | Favorite flag |
| `deleted` | boolean | No | In trash flag |
| `created_at` | timestamp | No | Upload time |
| `updated_at` | timestamp | No | Last modification |

### Folder Properties

| Property | Type | Nullable | Description |
|----------|------|----------|-------------|
| `folder_id` | UUID | No | Unique identifier |
| `user_id` | UUID | No | Owner |
| `parent_folder_id` | UUID | Yes | Parent folder (null = root) |
| `folder_name` | string | No | Folder name |
| `deleted` | boolean | No | In trash flag |
| `created_at` | timestamp | No | Creation time |
| `updated_at` | timestamp | No | Last modification |

### Endpoint Quick Reference

| Method | Endpoint | Description |
|--------|----------|-------------|
| **Files** |
| GET | /api/v1/files | List all files |
| GET | /api/v1/files/{id} | Get file metadata |
| DELETE | /api/v1/files/{id} | Soft delete file |
| POST | /api/v1/files/{id}/move | Move file to folder |
| POST | /api/v1/files/{id}/star | Star/unstar file |
| **Folders** |
| POST | /api/v1/folders | Create folder |
| GET | /api/v1/folders | List root folders |
| GET | /api/v1/folders/{id} | Get folder contents |
| GET | /api/v1/folders/{id}/path | Get folder path |
| PUT | /api/v1/folders/{id} | Rename folder |
| DELETE | /api/v1/folders/{id} | Soft delete folder |
| **Upload/Download** |
| POST | /api/v1/upload | Upload file |
| GET | /api/v1/download/{id} | Download file |
| **Virtual Views** |
| GET | /api/v1/files/recent | Recent files |
| GET | /api/v1/files/starred | Starred files |
| GET | /api/v1/files/search?q={term} | Search files |
| **Trash** |
| GET | /api/v1/trash | List trash |
| POST | /api/v1/trash/files/{id}/restore | Restore file |
| POST | /api/v1/trash/folders/{id}/restore | Restore folder |
| DELETE | /api/v1/trash/files/{id} | Permanently delete file |
| DELETE | /api/v1/trash/folders/{id} | Permanently delete folder |
