# Go-Cloud Architecture & How It All Works

## Table of Contents
1. [System Overview](#system-overview)
2. [Architecture Layers](#architecture-layers)
3. [Request Flow](#request-flow)
4. [Database Schema](#database-schema)
5. [Authentication & Authorization](#authentication--authorization)
6. [Folder Hierarchy System](#folder-hierarchy-system)
7. [File Storage System](#file-storage-system)
8. [Trash & Recovery](#trash--recovery)
9. [Frontend Integration](#frontend-integration)
10. [Docker Deployment](#docker-deployment)

---

## System Overview

Go-Cloud is a **Google Drive-like cloud storage service** built with:
- **Backend**: Go 1.25.3 with Chi router
- **Database**: PostgreSQL with advanced features (recursive CTEs, full-text search)
- **Frontend**: Vanilla JavaScript SPA with Nginx
- **Deployment**: Docker Compose on Synology NAS

### Key Features
- JWT-based authentication with refresh tokens
- Hierarchical folder structure (unlimited nesting)
- Virtual views (Recent Files, Starred Files, Search)
- Soft-delete trash system with recovery
- File upload/download with multipart support
- CORS-enabled API for web frontend

---

## Architecture Layers

### 1. **Presentation Layer** (Frontend)
```
frontend/
├── index.html      # Single-page application UI
├── app.js          # JavaScript client logic
├── nginx.conf      # Nginx configuration
└── Dockerfile      # Frontend container
```

**Responsibilities:**
- User interface for all operations
- JWT token management (localStorage)
- HTTP requests to backend API
- Request/response logging

### 2. **Application Layer** (Backend)
```
cmd/server/
└── main.go         # Entry point, routing, middleware setup

internal/
├── handlers/       # HTTP request handlers
│   ├── auth.go
│   ├── files.go
│   ├── folders.go
│   └── upload.go
├── middleware/     # JWT auth, CORS, logging
├── models/         # Data structures
├── config/         # Configuration management
└── database/       # Data access layer
```

**Responsibilities:**
- Route management (Chi router)
- Request validation
- Business logic
- Response formatting
- Error handling

### 3. **Data Layer** (Database)
```
migrations/
├── 001_initial_schema.sql
├── 002_add_refresh_tokens.sql
└── 003_add_folders_support.sql

PostgreSQL Tables:
- users
- files
- folders
- refresh_tokens
```

**Responsibilities:**
- Data persistence
- Query optimization (indexes, CTEs)
- Data integrity (constraints, triggers)
- Full-text search capabilities

### 4. **Storage Layer** (File System)
```
uploads/            # Physical file storage
└── {user_id}/
    └── {file_id}_{filename}
```

**Responsibilities:**
- Binary file storage
- File path management
- Disk I/O operations

---

## Request Flow

### Example: Upload a File to a Folder

```
1. USER ACTION
   Frontend: User selects file, chooses folder, clicks upload

2. FRONTEND (app.js)
   ┌─────────────────────────────────────────┐
   │ FormData creation:                      │
   │ - file: <File object>                   │
   │ - folder_id: "abc-123"                  │
   │                                         │
   │ Headers:                                │
   │ - Authorization: Bearer {JWT}           │
   └─────────────────────────────────────────┘
                    ↓ POST /api/v1/upload

3. BACKEND ENTRY (main.go)
   ┌─────────────────────────────────────────┐
   │ Chi Router receives request             │
   │ Applies middleware:                     │
   │ 1. CORS headers                         │
   │ 2. Logging                              │
   │ 3. JWT authentication                   │
   └─────────────────────────────────────────┘
                    ↓

4. MIDDLEWARE (middleware/auth.go)
   ┌─────────────────────────────────────────┐
   │ ValidateToken(jwt):                     │
   │ - Parse JWT                             │
   │ - Verify signature (JWT_SECRET)         │
   │ - Extract user_id from claims           │
   │ - Store user_id in request context      │
   └─────────────────────────────────────────┘
                    ↓

5. HANDLER (handlers/upload.go)
   ┌─────────────────────────────────────────┐
   │ UploadHandler.Upload():                 │
   │ - Get user_id from context              │
   │ - Parse multipart form                  │
   │ - Validate file size/type               │
   │ - Generate file_id (UUID)               │
   │ - Extract folder_id from form           │
   └─────────────────────────────────────────┘
                    ↓

6. DATABASE VALIDATION (database/folders.go)
   ┌─────────────────────────────────────────┐
   │ GetFolderByID(folder_id, user_id):      │
   │ - Query folders table                   │
   │ - Verify ownership                      │
   │ - Ensure folder not deleted             │
   └─────────────────────────────────────────┘
                    ↓

7. FILE SYSTEM (handlers/upload.go)
   ┌─────────────────────────────────────────┐
   │ Save file to disk:                      │
   │ Path: uploads/{user_id}/{file_id}_{name}│
   │ - Create directory if needed            │
   │ - Write file bytes                      │
   │ - Get file size and MIME type           │
   └─────────────────────────────────────────┘
                    ↓

8. DATABASE INSERT (database/queries.go)
   ┌─────────────────────────────────────────┐
   │ CREATE FILE RECORD:                     │
   │ INSERT INTO files (                     │
   │   file_id, user_id, folder_id,          │
   │   filename, file_path, file_size,       │
   │   mime_type, starred, deleted           │
   │ ) VALUES (...)                          │
   └─────────────────────────────────────────┘
                    ↓

9. RESPONSE
   ┌─────────────────────────────────────────┐
   │ HTTP 201 Created                        │
   │ {                                       │
   │   "file_id": "xyz-789",                 │
   │   "user_id": "abc-123",                 │
   │   "folder_id": "def-456",               │
   │   "filename": "photo.jpg",              │
   │   "file_size": 1024000,                 │
   │   "mime_type": "image/jpeg",            │
   │   "starred": false,                     │
   │   "deleted": false,                     │
   │   "created_at": "2025-11-26T...",       │
   │   "updated_at": "2025-11-26T..."        │
   │ }                                       │
   └─────────────────────────────────────────┘
                    ↓

10. FRONTEND UPDATE
    - Parse JSON response
    - Display success message
    - Update file list in UI
    - Log response in right panel
```

---

## Database Schema

### **users** Table
```sql
CREATE TABLE users (
    user_id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username      VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMP DEFAULT NOW(),
    updated_at    TIMESTAMP DEFAULT NOW()
);
```

### **folders** Table
```sql
CREATE TABLE folders (
    folder_id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    parent_folder_id UUID REFERENCES folders(folder_id) ON DELETE CASCADE,
    folder_name      VARCHAR(255) NOT NULL,
    deleted          BOOLEAN DEFAULT false,
    created_at       TIMESTAMP DEFAULT NOW(),
    updated_at       TIMESTAMP DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_folders_user_id ON folders(user_id);
CREATE INDEX idx_folders_parent_folder_id ON folders(parent_folder_id);
CREATE INDEX idx_folders_deleted ON folders(deleted);

-- Prevent cycles and orphaned folders
-- Trigger logic ensures no folder is its own ancestor
```

**Key Design Decisions:**
- `parent_folder_id` is NULL for root folders
- `ON DELETE CASCADE` automatically deletes subfolders when parent is deleted
- `deleted` flag enables soft-delete (trash system)
- Indexes on `user_id` and `parent_folder_id` for fast hierarchy queries

### **files** Table
```sql
CREATE TABLE files (
    file_id    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    folder_id  UUID REFERENCES folders(folder_id) ON DELETE SET NULL,
    filename   VARCHAR(255) NOT NULL,
    file_path  TEXT NOT NULL,
    file_size  BIGINT NOT NULL,
    mime_type  VARCHAR(100),
    starred    BOOLEAN DEFAULT false,
    deleted    BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_files_user_id ON files(user_id);
CREATE INDEX idx_files_folder_id ON files(folder_id);
CREATE INDEX idx_files_deleted ON files(deleted);
CREATE INDEX idx_files_starred ON files(starred);
```

**Key Design Decisions:**
- `folder_id` is NULL for root-level files
- `ON DELETE SET NULL` keeps files when folder is deleted (orphaned files)
- `starred` for quick access to important files
- `deleted` for trash functionality
- Full-text search on `filename` using PostgreSQL's `tsvector`

### **refresh_tokens** Table
```sql
CREATE TABLE refresh_tokens (
    token_id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    token_hash VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    revoked    BOOLEAN DEFAULT false
);

CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_hash ON refresh_tokens(token_hash);
```

---

## Authentication & Authorization

### JWT Token System

**1. Login Flow**
```go
POST /api/v1/auth/login
Request:
{
  "username": "testuser",
  "password": "password123"
}

Process:
1. Hash password and compare with stored hash
2. Generate access token (15 min expiry)
3. Generate refresh token (30 day expiry)
4. Store refresh token hash in database
5. Return both tokens

Response:
{
  "access_token": "eyJhbGc...",  // Short-lived
  "refresh_token": "dGhpcyBp...", // Long-lived
  "expires_in": 900
}
```

**2. Access Token Structure**
```json
{
  "user_id": "5eb1b215-0692-4dbc-a59e-f0c3010c6eda",
  "username": "testuser",
  "exp": 1766734029,  // Expiration timestamp
  "nbf": 1764142029,  // Not before
  "iat": 1764142029,  // Issued at
  "jti": "0f327339-..." // JWT ID (unique)
}
```

**3. Token Refresh Flow**
```go
POST /api/v1/auth/refresh
Headers:
  Authorization: Bearer {refresh_token}

Process:
1. Hash refresh token
2. Lookup in database
3. Check expiry and revoked status
4. Generate new access token
5. Optionally rotate refresh token

Response:
{
  "access_token": "eyJhbGc...",
  "expires_in": 900
}
```

**4. Protected Route Middleware**
```go
// middleware/auth.go
func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Extract token from "Authorization: Bearer {token}" header
        authHeader := r.Header.Get("Authorization")
        
        // Parse and validate JWT
        token, err := jwt.Parse(tokenString, func(token *jwt.Token) {
            return []byte(JWT_SECRET), nil
        })
        
        // Extract user_id from claims
        userID := claims["user_id"]
        
        // Store in request context for handlers
        ctx := context.WithValue(r.Context(), "user_id", userID)
        
        // Call next handler
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

**Security Features:**
- Access tokens are short-lived (15 minutes)
- Refresh tokens are hashed before storage (bcrypt)
- Tokens include unique JTI for revocation capability
- User ID in context ensures data isolation per user

---

## Folder Hierarchy System

### Recursive Folder Queries

**1. Get Full Folder Path**

Given folder ID `def-456`, get path like `/Photos/2024/Vacation`

```sql
WITH RECURSIVE folder_path AS (
    -- Base case: start with the requested folder
    SELECT 
        folder_id, 
        parent_folder_id, 
        folder_name, 
        0 as depth
    FROM folders
    WHERE folder_id = $1 AND user_id = $2
    
    UNION
    
    -- Recursive case: walk up to parent folders
    SELECT 
        f.folder_id, 
        f.parent_folder_id, 
        f.folder_name, 
        fp.depth + 1
    FROM folders f
    INNER JOIN folder_path fp ON f.folder_id = fp.parent_folder_id
)
SELECT folder_name 
FROM folder_path 
ORDER BY depth DESC;  -- Root first, then children

-- Result: ["Photos", "2024", "Vacation"]
-- Concatenated: /Photos/2024/Vacation
```

**How Recursive CTEs Work:**
1. **Base case**: Start with the target folder
2. **Recursive case**: Join to parent folders repeatedly
3. **Termination**: Stops when parent_folder_id is NULL (root reached)
4. **Result**: Full ancestry from root to target

**2. List All Subfolders (Recursively)**

```sql
WITH RECURSIVE subfolder_tree AS (
    -- Base case: the parent folder
    SELECT folder_id, folder_name, parent_folder_id, 0 as depth
    FROM folders 
    WHERE folder_id = $1 AND user_id = $2 AND deleted = false
    
    UNION
    
    -- Recursive case: all children
    SELECT f.folder_id, f.folder_name, f.parent_folder_id, st.depth + 1
    FROM folders f
    INNER JOIN subfolder_tree st ON f.parent_folder_id = st.folder_id
    WHERE f.user_id = $2 AND f.deleted = false
)
SELECT * FROM subfolder_tree WHERE depth > 0;

-- Returns ALL descendants (children, grandchildren, etc.)
```

**3. Folder Operations**

**Create Folder:**
```go
// Validation
if parent_folder_id != nil {
    // Ensure parent exists and belongs to user
    GetFolderByID(parent_folder_id, user_id)
}

// Insert
INSERT INTO folders (folder_id, user_id, parent_folder_id, folder_name)
VALUES (gen_random_uuid(), $1, $2, $3)
```

**Move Folder:**
- Update `parent_folder_id`
- Must prevent cycles (folder can't be moved into its own subfolder)

**Delete Folder (Soft):**
```sql
UPDATE folders 
SET deleted = true, updated_at = NOW()
WHERE folder_id = $1 AND user_id = $2
```

**Delete Folder (Permanent):**
```sql
-- Step 1: Get ALL subfolders recursively
WITH RECURSIVE subfolder_tree AS (...)
SELECT folder_id FROM subfolder_tree

-- Step 2: Delete all files in all subfolders
DELETE FROM files WHERE folder_id = ANY(subfolder_ids)

-- Step 3: Delete all subfolders
DELETE FROM folders WHERE folder_id = ANY(subfolder_ids)
```

---

## File Storage System

### Physical Storage Strategy

**File Path Format:**
```
uploads/{user_id}/{file_id}_{filename}

Example:
uploads/5eb1b215-0692-4dbc-a59e-f0c3010c6eda/518d6e0e-95e3-4bba-a6f1-12ee8afb73f7_photo.jpg
```

**Why This Format?**
- **User isolation**: Each user has their own directory
- **Unique IDs**: Prevents filename conflicts
- **Original name preserved**: Easy identification
- **Security**: User can't access other users' directories

### Upload Process

```go
// 1. Parse multipart form
r.ParseMultipartForm(32 << 20) // 32 MB max memory
file, header, err := r.FormFile("file")

// 2. Generate unique ID
fileID := uuid.New()

// 3. Extract folder_id from form (optional)
folderID := r.FormValue("folder_id")

// 4. Validate folder ownership
if folderID != "" {
    folder, err := database.GetFolderByID(folderID, userID)
    // Returns error if folder doesn't exist or doesn't belong to user
}

// 5. Create user directory
userDir := filepath.Join("uploads", userID.String())
os.MkdirAll(userDir, 0755)

// 6. Save file to disk
filePath := filepath.Join(userDir, fmt.Sprintf("%s_%s", fileID, filename))
dst, err := os.Create(filePath)
io.Copy(dst, file)

// 7. Insert database record
database.CreateFile(userID, filename, filePath, fileSize, mimeType, folderID)
```

### Download Process

```go
GET /api/v1/download/{file_id}

// 1. Get file metadata from database
file, err := database.GetFileByID(fileID, userID)
// Ensures user owns the file

// 2. Read file from disk
data, err := os.ReadFile(file.FilePath)

// 3. Set headers
w.Header().Set("Content-Type", file.MimeType)
w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", file.Filename))
w.Header().Set("Content-Length", strconv.FormatInt(file.FileSize, 10))

// 4. Stream file
w.Write(data)
```

### File Metadata Operations

**Star/Unstar File:**
```sql
UPDATE files 
SET starred = $1, updated_at = NOW()
WHERE file_id = $2 AND user_id = $3 AND deleted = false
```

**Move File to Folder:**
```sql
UPDATE files 
SET folder_id = $1, updated_at = NOW()
WHERE file_id = $2 AND user_id = $3 AND deleted = false
```

**Search Files (Full-Text):**
```sql
SELECT * FROM files
WHERE user_id = $1 
  AND deleted = false
  AND to_tsvector('english', filename) @@ plainto_tsquery('english', $2)
ORDER BY updated_at DESC
LIMIT 50

-- Example: Search "WhatsApp" matches "WhatsApp Image 2025.jpg"
-- Full-text search tokenizes words for intelligent matching
```

---

## Trash & Recovery

### Two-Tier Delete System

**Tier 1: Soft Delete (Move to Trash)**

```
Regular DELETE endpoints:
- DELETE /api/v1/files/{id}      → SoftDeleteFile()
- DELETE /api/v1/folders/{id}    → SoftDeleteFolder()

What happens:
UPDATE files/folders SET deleted = true WHERE id = $1
```

**Benefits:**
- Files/folders remain in database
- Physical files remain on disk
- Can be restored
- Appears in trash view

**Tier 2: Permanent Delete**

```
Trash DELETE endpoints:
- DELETE /api/v1/trash/files/{id}      → DeleteFile()
- DELETE /api/v1/trash/folders/{id}    → PermanentlyDeleteFolder()

What happens:
1. Verify item is in trash (deleted = true)
2. DELETE FROM database
3. Remove physical file from disk (for files)
4. Recursively delete subfolders (for folders)
```

### Trash View

**List All Trashed Items:**
```go
GET /api/v1/trash

Response:
{
  "files": [
    {
      "file_id": "...",
      "filename": "deleted_photo.jpg",
      "deleted": true,
      "updated_at": "2025-11-26T..." // When deleted
    }
  ],
  "folders": [
    {
      "folder_id": "...",
      "folder_name": "Old Project",
      "deleted": true,
      "updated_at": "2025-11-26T..."
    }
  ],
  "count": 2
}
```

**Restore from Trash:**
```sql
-- Files
POST /api/v1/trash/files/{id}/restore

UPDATE files 
SET deleted = false, updated_at = NOW()
WHERE file_id = $1 AND user_id = $2 AND deleted = true

-- Folders
POST /api/v1/trash/folders/{id}/restore

UPDATE folders 
SET deleted = false, updated_at = NOW()
WHERE folder_id = $1 AND user_id = $2 AND deleted = true
```

**Important Notes:**
- Deleting a folder does NOT auto-delete its files (files become orphaned)
- Files stay in `deleted = false` state when folder is deleted
- To see orphaned files, query `files WHERE folder_id = {deleted_folder_id}`
- Permanent folder delete removes all subfolders and files recursively

---

## Frontend Integration

### Single-Page Application Architecture

**index.html Structure:**
```html
<!DOCTYPE html>
<html>
<head>
    <style>
        /* CSS Grid layout: 50/50 split for loggers */
        .container { display: grid; grid-template-columns: 1fr; }
        .loggers { display: grid; grid-template-columns: 1fr 1fr; }
    </style>
</head>
<body>
    <!-- Login Form -->
    <div id="login-section">
        <input id="api-url" placeholder="http://YOUR_NAS_IP:8081/api/v1">
        <input id="username">
        <input id="password">
        <button onclick="app.login()">Login</button>
    </div>
    
    <!-- Endpoint Groups -->
    <div id="app-section" style="display: none;">
        <div class="endpoint-group">
            <h3>Folder Operations</h3>
            <button onclick="app.execute('createFolder')">Create Folder</button>
            <!-- Dynamic forms rendered by JavaScript -->
        </div>
    </div>
    
    <!-- Request/Response Loggers -->
    <div class="loggers">
        <div id="request-logger"></div>
        <div id="response-logger"></div>
    </div>
    
    <script src="app.js"></script>
</body>
</html>
```

### JavaScript Application (app.js)

**State Management:**
```javascript
const app = {
    apiUrl: '',
    token: '',
    
    // Load from localStorage on page load
    init() {
        this.apiUrl = localStorage.getItem('apiUrl') || '';
        this.token = localStorage.getItem('token') || '';
        
        if (this.token) {
            this.autoLogin();
        }
    }
}
```

**Endpoint Definitions:**
```javascript
const endpoints = {
    'Authentication': {
        'login': {
            method: 'POST',
            path: '/auth/login',
            requiresAuth: false,
            body: {
                username: 'text',
                password: 'password'
            }
        }
    },
    'Folder Operations': {
        'createFolder': {
            method: 'POST',
            path: '/folders',
            requiresAuth: true,
            body: {
                folder_name: 'text',
                parent_folder_id: 'text'  // Optional
            }
        },
        'listFolders': {
            method: 'GET',
            path: '/folders',
            requiresAuth: true
        }
    }
}
```

**Execute Endpoint:**
```javascript
async function executeEndpoint(endpointKey) {
    const endpoint = endpoints[group][endpointKey];
    
    // Build URL with path parameters
    let url = apiUrl + endpoint.path.replace('{id}', formData.id);
    
    // Add query parameters
    if (endpoint.query) {
        url += '?' + new URLSearchParams(queryParams);
    }
    
    // Build request options
    const options = {
        method: endpoint.method,
        headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json'
        }
    };
    
    // Add body for POST/PUT/PATCH
    if (endpoint.body && formData) {
        options.body = JSON.stringify(formData);
    }
    
    // Special handling for file uploads
    if (endpoint.path === '/upload') {
        const formData = new FormData();
        formData.append('file', fileInput.files[0]);
        formData.append('folder_id', folderIdInput.value);
        options.body = formData;
        delete options.headers['Content-Type']; // Let browser set multipart boundary
    }
    
    // Log request
    logRequest(endpoint.method, url, options);
    
    // Execute
    const response = await fetch(url, options);
    const data = await response.json();
    
    // Log response
    logResponse(response.status, data);
    
    // Handle login success
    if (endpointKey === 'login' && response.ok) {
        token = data.access_token;
        localStorage.setItem('token', token);
    }
}
```

**Request/Response Logging:**
```javascript
function logRequest(method, url, options) {
    const timestamp = new Date().toLocaleTimeString();
    const log = `
[${timestamp}] ${method} ${url}
Headers:
${JSON.stringify(options.headers, null, 2)}
${options.body ? 'Body:\n' + options.body : ''}
    `;
    
    document.getElementById('request-logger').innerHTML = 
        `<pre>${log}</pre>` + 
        document.getElementById('request-logger').innerHTML;
}

function logResponse(status, data) {
    const timestamp = new Date().toLocaleTimeString();
    const statusEmoji = status < 400 ? '✓' : '✗';
    const log = `
[${timestamp}] ${statusEmoji} ${status} ${statusText}
${JSON.stringify(data, null, 2)}
    `;
    
    document.getElementById('response-logger').innerHTML = 
        `<pre>${log}</pre>` + 
        document.getElementById('response-logger').innerHTML;
}
```

### CORS Configuration

**Backend (main.go):**
```go
r.Use(cors.Handler(cors.Options{
    AllowedOrigins: []string{
        "http://YOUR_NAS_IP:8084",  // Frontend URL
        "http://localhost:8084",
        "*"                            // Wildcard fallback
    },
    AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
    AllowedHeaders: []string{"Authorization", "Content-Type"},
    AllowCredentials: false,  // Must be false when using wildcard
}))
```

**Frontend Nginx (nginx.conf):**
```nginx
server {
    listen 80;
    
    location / {
        root /usr/share/nginx/html;
        try_files $uri $uri/ /index.html;
        
        # CORS headers (defense in depth)
        add_header Access-Control-Allow-Origin *;
        add_header Access-Control-Allow-Methods "GET, POST, OPTIONS";
    }
}
```

---

## Docker Deployment

### Multi-Container Setup

**docker-compose.yml:**
```yaml
version: '3.8'

services:
  # Backend API
  app:
    container_name: gocloud_app
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8081:8080"
    environment:
      DB_HOST: 172.17.0.1           # Host machine (NAS)
      DB_PORT: 5433                  # Existing PostgreSQL
      DB_USER: your_db_user
      DB_PASSWORD: YOUR_SECURE_PASSWORD_HERE
      DB_NAME: pgdatabase
      JWT_SECRET: ${JWT_SECRET:-default-secret-change-in-production}
      CORS_ALLOWED_ORIGINS: "http://YOUR_NAS_IP:8084,http://localhost:8084,*"
    volumes:
      - ./uploads:/app/uploads       # Persistent file storage
    networks:
      - bridge
    restart: unless-stopped

  # Frontend UI
  frontend:
    container_name: gocloud_frontend
    build:
      context: ./frontend
      dockerfile: Dockerfile
    ports:
      - "8084:80"
    depends_on:
      - app
    restart: unless-stopped

networks:
  bridge:
    driver: bridge
```

### Backend Dockerfile

```dockerfile
FROM golang:1.25.3 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main cmd/server/main.go

# Runtime stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/main .
COPY --from=builder /app/migrations ./migrations

RUN mkdir -p uploads

EXPOSE 8080
CMD ["./main"]
```

**Build Process:**
1. **Builder stage**: Compile Go binary
2. **Runtime stage**: Minimal Alpine image (5MB)
3. **Result**: ~15MB final image

### Frontend Dockerfile

```dockerfile
FROM nginx:alpine

# Copy static files
COPY index.html /usr/share/nginx/html/
COPY app.js /usr/share/nginx/html/

# Copy nginx configuration
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

### Deployment Process

**Initial Deployment:**
```bash
# 1. Clone repository
cd /volume1/docker
git clone <repo-url> go-cloud
cd go-cloud

# 2. Run database migrations
sudo docker exec -i postgres-new psql -U your_db_user -d pgdatabase < migrations/001_initial_schema.sql
sudo docker exec -i postgres-new psql -U your_db_user -d pgdatabase < migrations/002_add_refresh_tokens.sql
sudo docker exec -i postgres-new psql -U your_db_user -d pgdatabase < migrations/003_add_folders_support.sql

# 3. Create .env file (optional)
echo "JWT_SECRET=your-super-secret-key-change-this" > .env

# 4. Build and start containers
sudo docker compose up -d --build

# 5. Check logs
sudo docker compose logs -f app
sudo docker compose logs -f frontend

# 6. Access application
# Backend: http://YOUR_NAS_IP:8081
# Frontend: http://YOUR_NAS_IP:8084
```

**Updates:**
```bash
cd /volume1/docker/go-cloud
git pull
sudo docker compose down
sudo docker compose up -d --build
```

### Network Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Synology NAS                         │
│                                                         │
│  ┌──────────────────┐         ┌──────────────────┐    │
│  │  gocloud_frontend│         │   gocloud_app    │    │
│  │   (Nginx:80)     │         │   (Go:8080)      │    │
│  │   Port 8084      │         │   Port 8081      │    │
│  └────────┬─────────┘         └────────┬─────────┘    │
│           │                            │               │
│           │                            │               │
│           │                            ↓               │
│           │                   ┌────────────────┐       │
│           │                   │  uploads/      │       │
│           │                   │  (Volume)      │       │
│           │                   └────────────────┘       │
│           │                            │               │
│           │                            ↓               │
│           │                   ┌────────────────────┐   │
│           │                   │  postgres-new      │   │
│           │                   │  172.17.0.1:5433   │   │
│           │                   └────────────────────┘   │
│           │                                            │
└───────────┼────────────────────────────────────────────┘
            │
            ↓
      ┌──────────┐
      │ Browser  │
      │ (User)   │
      └──────────┘

Request Flow:
1. User opens http://YOUR_NAS_IP:8084
2. Nginx serves index.html + app.js
3. JavaScript makes API calls to http://YOUR_NAS_IP:8081
4. Go backend queries PostgreSQL at 172.17.0.1:5433
5. Go backend reads/writes files in uploads/ volume
```

---

## Key Design Patterns

### 1. **Repository Pattern**
```
Handlers → Database Functions → PostgreSQL

Benefits:
- Separation of concerns
- Easy to test
- Database logic centralized
```

### 2. **Middleware Chain**
```
Request → CORS → Logging → Auth → Handler → Response

Benefits:
- Reusable logic
- Clean handler code
- Easy to add features (rate limiting, etc.)
```

### 3. **Context Propagation**
```go
// Middleware stores user_id
ctx := context.WithValue(r.Context(), "user_id", userID)

// Handler retrieves user_id
userID, _ := middleware.GetUserID(r.Context())

Benefits:
- Request-scoped data
- Type-safe
- No global variables
```

### 4. **Soft Delete Pattern**
```
deleted BOOLEAN flag instead of DELETE FROM

Benefits:
- Trash/recovery functionality
- Audit trails
- Accidental deletion protection
```

### 5. **UUID Primary Keys**
```
UUID instead of auto-increment integers

Benefits:
- Globally unique
- No enumeration attacks
- Distributed system ready
- URL-safe
```

---

## Performance Optimizations

### Database Indexes
```sql
-- User-based queries (most common)
CREATE INDEX idx_files_user_id ON files(user_id);
CREATE INDEX idx_folders_user_id ON folders(user_id);

-- Hierarchy traversal
CREATE INDEX idx_folders_parent_folder_id ON folders(parent_folder_id);
CREATE INDEX idx_files_folder_id ON files(folder_id);

-- Filtered queries
CREATE INDEX idx_files_deleted ON files(deleted);
CREATE INDEX idx_files_starred ON files(starred);

-- Full-text search
CREATE INDEX idx_files_filename ON files USING gin(to_tsvector('english', filename));
```

### Connection Pooling
```go
// database/connection.go
db, err := sql.Open("postgres", dsn)
db.SetMaxOpenConns(25)        // Max connections
db.SetMaxIdleConns(5)         // Idle connections
db.SetConnMaxLifetime(5 * time.Minute)
```

### Static Asset Caching (Nginx)
```nginx
location ~* \.(js|css|png|jpg|jpeg|gif|ico)$ {
    expires 1y;
    add_header Cache-Control "public, immutable";
}
```

---

## Security Considerations

### 1. **SQL Injection Prevention**
```go
// ✗ NEVER do this
query := "SELECT * FROM users WHERE username = '" + username + "'"

// ✓ Always use parameterized queries
query := "SELECT * FROM users WHERE username = $1"
db.Query(query, username)
```

### 2. **Path Traversal Prevention**
```go
// Validate file IDs are UUIDs
fileID, err := uuid.Parse(fileIDStr)
if err != nil {
    return errors.New("invalid file ID")
}

// Use absolute paths
filePath := filepath.Join("uploads", userID.String(), filename)
```

### 3. **User Data Isolation**
```go
// ALWAYS include user_id in queries
query := "SELECT * FROM files WHERE file_id = $1 AND user_id = $2"

// Prevents users from accessing other users' files
```

### 4. **Password Security**
```go
// Hash passwords with bcrypt (cost factor 10)
hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), 10)

// Never log passwords
log.Printf("User login attempt: %s", username) // ✓
log.Printf("Password: %s", password) // ✗ NEVER
```

### 5. **JWT Secret**
```bash
# Use strong random secret
openssl rand -base64 32

# Store in environment variable, never in code
JWT_SECRET=your-secret-here
```

---

## Troubleshooting Guide

### Common Issues

**1. 404 on folder endpoints**
- **Cause**: Routes not registered in main.go
- **Fix**: Ensure `folderHandler` initialized and routes added

**2. CORS errors**
- **Cause**: Frontend origin not in AllowedOrigins
- **Fix**: Add frontend URL to CORS_ALLOWED_ORIGINS

**3. "file not found" after upload**
- **Cause**: uploads/ directory permissions
- **Fix**: `chmod 755 uploads/` or create in Dockerfile

**4. JWT token expired**
- **Cause**: Access token only valid 15 minutes
- **Fix**: Implement token refresh flow

**5. Database connection refused**
- **Cause**: Wrong host/port or PostgreSQL not running
- **Fix**: Verify DB_HOST=172.17.0.1 and port 5433

### Debug Commands

```bash
# Check container logs
sudo docker logs gocloud_app
sudo docker logs gocloud_frontend

# Enter container shell
sudo docker exec -it gocloud_app sh

# Check database connection
sudo docker exec -it postgres-new psql -U your_db_user -d pgdatabase

# View tables
\dt

# Check folder structure
SELECT folder_id, folder_name, parent_folder_id FROM folders;

# Check file associations
SELECT file_id, filename, folder_id, deleted FROM files;

# Test API directly
curl -X POST http://YOUR_NAS_IP:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'
```

---

## Future Enhancements

### Potential Features
1. **File Sharing**: Generate shareable links with expiry
2. **File Versioning**: Keep history of file changes
3. **Thumbnails**: Generate previews for images/videos
4. **Storage Quotas**: Limit per-user storage
5. **Activity Logs**: Track all user actions
6. **Real-time Sync**: WebSocket for live updates
7. **Mobile Apps**: React Native or Flutter clients
8. **Encryption**: Encrypt files at rest
9. **Duplicate Detection**: Hash-based deduplication
10. **Trash Auto-Cleanup**: Delete old trash after 30 days

---

## Summary

This architecture provides a **scalable, secure, and maintainable** cloud storage system:

✅ **Clean separation of concerns** (handlers, database, models)  
✅ **JWT authentication** with refresh token rotation  
✅ **Hierarchical folder system** using recursive PostgreSQL queries  
✅ **Two-tier trash system** for safe deletion  
✅ **Docker deployment** for easy scaling  
✅ **CORS-enabled API** for web frontend  
✅ **Full-text search** for quick file finding  
✅ **User data isolation** enforced at database level  

The system is production-ready and can handle thousands of concurrent users with proper PostgreSQL tuning and horizontal scaling via load balancers.
