# Go-Cloud Deployment with Frontend

## Quick Deployment on Synology NAS

### Prerequisites
- Synology NAS with Container Manager installed
- Existing PostgreSQL container: `postgres-new` (172.17.0.1:5433)
- SSH access enabled

### Step 1: Upload Project Files

SSH to your NAS and navigate to docker folder:
```bash
ssh admin@your-server-ip
cd /volume1/docker/go-cloud
```

### Step 2: Run Database Migrations

Execute migrations in order:

**Migration 003: Folder Support**
```bash
sudo docker exec -i postgres-new psql -U superadmin -d pgdatabase < migrations/003_add_folders_support.sql
```

**Migration 004: Service Accounts (NEW)**
```bash
sudo docker exec -i postgres-new psql -U superadmin -d pgdatabase < migrations/004_add_service_accounts.sql
```

Verify tables and columns:
```bash
sudo docker exec postgres-new psql -U superadmin -d pgdatabase -c "\dt"
sudo docker exec postgres-new psql -U superadmin -d pgdatabase -c "\d cloudusers"
```

You should see:
- cloudusers (with type and service_api_key columns)
- files
- folders
- refresh_tokens

### Step 3: Deploy Containers

The project now includes two containers:
1. **gocloud_app** - Backend API (port 8081)
2. **gocloud_frontend** - Web UI for testing (port 8084)

Deploy both containers:
```bash
cd /volume1/docker/go-cloud
sudo docker compose down
sudo docker compose up -d --build
```

**Important**: After pulling the latest code with folder routes registered, you must rebuild the backend container to activate all the new endpoints (folders, star, search, trash, etc.).

**Note**: The docker-compose.yml already includes CORS configuration to allow the frontend to communicate with the backend. The backend will accept requests from:
- `http://your-server-ip:8084` (frontend on NAS)
- `http://localhost:8084` (local testing)
- `*` (wildcard for development)

### Step 4: Verify Deployment

Check container status:
```bash
sudo docker ps
```

Expected output:
```
CONTAINER ID   IMAGE                  STATUS          PORTS
xxxxxx         gocloud_frontend       Up 10 seconds   0.0.0.0:8084->80/tcp
xxxxxx         golang:1.25.3          Up 10 seconds   0.0.0.0:8081->8080/tcp
```

Check backend logs:
```bash
sudo docker logs gocloud_app
```

Look for:
```
Database connection established successfully
Application initialized successfully
Server starting on 0.0.0.0:8080
```

Check frontend logs:
```bash
sudo docker logs gocloud_frontend
```

### Step 5: Access the Frontend

Open your browser and navigate to:
```
http://your-server-ip:8084
```

You should see the **Go-Cloud API Tester** interface.

## Using the Frontend

### Login
1. The API Base URL should be pre-filled: `http://your-server-ip:8081`
2. Username: `testuser`
3. Password: `password123`
4. Click **Login**

Once logged in, the JWT token is saved and used for all subsequent API calls.

### Testing Endpoints

The frontend is organized into 5 groups:

1. **Authentication**
   - Login
   - Refresh token

2. **Folder Operations**
   - Create folder
   - List root folders
   - Get folder contents
   - Get folder path (breadcrumbs)
   - Rename folder
   - Delete folder (soft delete)

3. **File Operations**
   - Upload file (with optional folder_id)
   - List all files
   - Download file
   - Move file to folder
   - Star/unstar file
   - Delete file (soft delete)

4. **Virtual Views**
   - Recent files (last 50 modified)
   - Starred files
   - Search files

5. **Trash Management**
   - List trash contents
   - Restore file from trash
   - Restore folder from trash
   - Permanently delete file
   - Permanently delete folder

### Request & Response Loggers

- **Left Logger**: Shows all outgoing requests (method, URL, headers, body)
- **Right Logger**: Shows all responses (status, JSON data)
- Both have **Clear** buttons to reset the logs

## Example Workflow

### 1. Create a Folder Structure

**Create "Photos" folder:**
```
Endpoint: POST /api/v1/folders
Input:
  - folder_name: Photos
```

**Create "2024" subfolder:**
```
Endpoint: POST /api/v1/folders
Input:
  - folder_name: 2024
  - parent_folder_id: <UUID from Photos response>
```

### 2. Upload File to Folder

```
Endpoint: POST /api/v1/upload
Input:
  - file: Select a file from your computer
  - folder_id: <UUID of the 2024 folder>
```

### 3. Navigate Folders

**View root folders:**
```
Endpoint: GET /api/v1/folders
```

**View folder contents:**
```
Endpoint: GET /api/v1/folders/{id}
Input:
  - id: <UUID of Photos folder>
```

**Get breadcrumb path:**
```
Endpoint: GET /api/v1/folders/{id}/path
Input:
  - id: <UUID of 2024 folder>
Response: {"path": "/Photos/2024"}
```

### 4. Star and Search

**Star a file:**
```
Endpoint: POST /api/v1/files/{id}/star
Input:
  - id: <File UUID>
  - starred: ☑ (checked)
```

**View starred files:**
```
Endpoint: GET /api/v1/files/starred
```

**Search files:**
```
Endpoint: GET /api/v1/files/search
Input:
  - q: vacation
```

### 5. Trash Management

**Delete a folder:**
```
Endpoint: DELETE /api/v1/folders/{id}
Input:
  - id: <Folder UUID>
```

**View trash:**
```
Endpoint: GET /api/v1/trash
```

**Restore from trash:**
```
Endpoint: POST /api/v1/trash/folders/{id}/restore
Input:
  - id: <Folder UUID>
```

**Permanently delete:**
```
Endpoint: DELETE /api/v1/trash/folders/{id}
Input:
  - id: <Folder UUID>
```

## Ports Summary

| Service | Port | URL |
|---------|------|-----|
| Backend API | 8081 | http://your-server-ip:8081 |
| Frontend UI | 8084 | http://your-server-ip:8084 |
| PostgreSQL | 5433 | 172.17.0.1:5433 (internal) |

## Troubleshooting

### CORS Error (Access-Control-Allow-Origin)
If you see CORS errors in the browser console:

1. **Check if backend is running properly**:
   ```bash
   sudo docker logs gocloud_app | grep -i cors
   ```

2. **Verify CORS origins are set**:
   ```bash
   sudo docker exec gocloud_app env | grep CORS
   ```
   Should show: `CORS_ALLOWED_ORIGINS=http://your-server-ip:8084,...`

3. **Rebuild backend with updated CORS**:
   ```bash
   cd /volume1/docker/go-cloud
   sudo docker compose down
   sudo docker compose up -d --build app
   ```

4. **Test CORS with curl**:
   ```bash
   curl -H "Origin: http://your-server-ip:8084" \
        -H "Access-Control-Request-Method: POST" \
        -H "Access-Control-Request-Headers: Content-Type" \
        -X OPTIONS \
        http://your-server-ip:8081/api/v1/auth/login -v
   ```
   Look for `Access-Control-Allow-Origin` in the response headers.

### Frontend can't connect to API
- Check if backend is running: `sudo docker ps`
- Verify backend logs: `sudo docker logs gocloud_app`
- Check if port 8081 is accessible: `curl http://your-server-ip:8081/health`

### Login fails
- Verify test user exists in database:
  ```bash
  sudo docker exec postgres-new psql -U superadmin -d pgdatabase -c "SELECT username FROM cloudusers;"
  ```
- Check backend logs for authentication errors

### Folder operations fail
- **404 errors on all folder endpoints**: The routes weren't registered in main.go. This has been fixed.
- Pull latest code and rebuild:
  ```bash
  cd /volume1/docker/go-cloud
  git pull
  sudo docker compose down
  sudo docker compose up -d --build
  ```
- Ensure migration 003 was executed successfully
- Verify folders table exists:
  ```bash
  sudo docker exec postgres-new psql -U superadmin -d pgdatabase -c "\d folders"
  ```

### 404 Not Found on new endpoints
If you get 404 errors on `/api/v1/folders/*`, `/api/v1/files/recent`, `/api/v1/files/*/star`, etc.:
- The backend needs to be rebuilt with the updated routes
- Run: `sudo docker compose up -d --build app`
- Check logs: `sudo docker logs gocloud_app | grep "Server starting"`

### Frontend not loading
- Check frontend container status: `sudo docker logs gocloud_frontend`
- Rebuild frontend: `sudo docker compose up -d --build frontend`
- Clear browser cache and refresh (Ctrl+F5 or Cmd+Shift+R)

### Layout issues (horizontal scrolling, weird sizing)
- The frontend has been updated with fixed-width containers
- Rebuild the frontend container to get the latest version:
  ```bash
  sudo docker compose up -d --build frontend
  ```
- Clear browser cache completely (Ctrl+Shift+Delete)

## Updating the Application

To update with new code changes:

```bash
cd /volume1/docker/go-cloud
git pull  # If using Git
sudo docker compose down
sudo docker compose up -d --build
```

## Stopping the Services

```bash
cd /volume1/docker/go-cloud
sudo docker compose down
```

## Complete Restart

```bash
cd /volume1/docker/go-cloud
sudo docker compose down
sudo docker compose up -d --build
```

## Monitoring

### View real-time logs

Backend:
```bash
sudo docker logs -f gocloud_app
```

Frontend:
```bash
sudo docker logs -f gocloud_frontend
```

Both:
```bash
sudo docker compose logs -f
```

### Check resource usage

```bash
sudo docker stats
```

## Security Notes

- The frontend is a **testing tool** - not production-ready
- JWT tokens are stored in localStorage
- No rate limiting implemented
- Change default test user credentials in production
- Consider adding firewall rules to restrict port 8084 access
- Use HTTPS in production (configure reverse proxy)
