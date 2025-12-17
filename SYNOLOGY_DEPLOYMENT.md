# Synology NAS Deployment Guide

Complete guide to deploy Go-Cloud File Service on Synology NAS using Container Manager.

## Table of Contents
1. [Prerequisites](#prerequisites)
2. [Prepare Your NAS](#prepare-your-nas)
3. [Deployment Methods](#deployment-methods)
4. [Configuration](#configuration)
5. [Testing](#testing)
6. [Monitoring & Maintenance](#monitoring--maintenance)
7. [Troubleshooting](#troubleshooting)

---

## Prerequisites

### Required NAS Setup
- **Synology DSM**: 7.0 or higher
- **Package**: Container Manager installed from Package Center
- **Storage**: Minimum 2GB free space for containers
- **Memory**: Minimum 1GB RAM available
- **Network**: Static IP or DHCP reservation recommended

### Required Files
- `docker-compose.yml`
- `.env` file (configured)
- Migration SQL files (in `migrations/` directory)

---

## Prepare Your NAS

### Step 1: Install Container Manager

1. Open **Package Center**
2. Search for **Container Manager** (formerly Docker)
3. Click **Install**
4. Wait for installation to complete
5. Open Container Manager from the main menu

### Step 2: Create Shared Folders

1. Open **Control Panel** → **Shared Folder**
2. Create a new folder: `docker`
   - Location: Choose your main volume (e.g., `volume1`)
   - Enable: Recycle Bin (optional)
3. Create subfolder structure:
   ```
   /docker/
   ├── go-cloud/
   │   ├── data/          # File storage
   │   ├── postgres/      # Database data (optional)
   │   ├── migrations/    # SQL files
   │   └── config/        # Configuration files
   ```

4. Set permissions:
   - Right-click folder → **Properties** → **Permissions**
   - Grant read/write access to your user account

### Step 3: Upload Project Files

**Option A: Using File Station**

1. Open **File Station**
2. Navigate to `/docker/go-cloud/`
3. Upload files:
   - `docker-compose.yml`
   - `.env` (configured with your settings)
   - `migrations/001_init_schema.sql`
   - `migrations/002_seed_data.sql`

**Option B: Using Git (Recommended)**

1. Enable SSH: **Control Panel** → **Terminal & SNMP** → Enable SSH
2. Connect via SSH:
   ```bash
   ssh admin@your-nas-ip
   ```
3. Install Git (if not already installed):
   ```bash
   # Check if git is installed
   which git
   
   # If not installed, install via opkg or Community packages
   # For DSM 7.x, Git is usually available in Package Center
   ```
4. Clone the repository:
   ```bash
   cd /volume1/docker
   git clone https://github.com/VictorWeston/GO-Cloud-Storage-Service.git go-cloud
   cd go-cloud
   ```
5. Configure environment:
   ```bash
   # Copy example env file
   cp .env.example .env
   
   # Edit with your settings
   nano .env
   # Or use vi .env
   ```

**Option C: Using SCP to Upload Files**

From your local machine (Windows PowerShell):
```powershell
# Upload entire project directory
scp -r C:\mainwork\Go-Cloud admin@your-nas-ip:/volume1/docker/

# Or upload specific files
scp C:\mainwork\Go-Cloud\docker-compose.yml admin@your-nas-ip:/volume1/docker/go-cloud/
scp C:\mainwork\Go-Cloud\.env admin@your-nas-ip:/volume1/docker/go-cloud/
scp -r C:\mainwork\Go-Cloud\migrations admin@your-nas-ip:/volume1/docker/go-cloud/
```

**Option D: Using File Station**

For manual upload without command line:
1. Open **File Station**
2. Navigate to `/docker/go-cloud/`
3. Upload files via drag-and-drop

---

## Deployment Methods

### Method 1: Using Existing PostgreSQL Container (Recommended for Synology)

If you already have a PostgreSQL container running (e.g., `postgres-new`), you can connect to it directly.

#### Step 1: Prepare Database

First, create the database and schema in your existing PostgreSQL container:

```bash
# SSH into your NAS
ssh admin@your-nas-ip

# Switch to root or use sudo for Docker commands
sudo -i

# Access PostgreSQL (interactive)
docker exec -it postgres-new psql -U your_db_user -d pgdatabase

# Create new database for go-cloud (or use existing pgdatabase)
CREATE DATABASE gocloud_db;

# Connect to the database
\c gocloud_db

# Run the migration script (copy/paste content from migrations/001_init_schema.sql)
# Or exit psql (\q) and run:
```

Upload `migrations/001_init_schema.sql` to your NAS, then run migrations:

**Option 1: Create new database for go-cloud**
```bash
# Create new database
sudo docker exec -i postgres-new psql -U your_db_user -d postgres -c "CREATE DATABASE gocloud_db;"

# Run migrations
sudo docker exec -i postgres-new psql -U your_db_user -d gocloud_db < /volume1/docker/go-cloud/migrations/001_init_schema.sql
```

**Option 2: Use existing pgdatabase (share with other apps)**
```bash
# Run migrations in existing database
sudo docker exec -i postgres-new psql -U your_db_user -d pgdatabase < /volume1/docker/go-cloud/migrations/001_init_schema.sql
```

**Verify tables were created:**
```bash
sudo docker exec -it postgres-new psql -U your_db_user -d pgdatabase -c "\dt"
# Should show: cloudusers, files, refresh_tokens
```

#### Step 2: Prepare docker-compose.yml (Existing PostgreSQL)

Create `/volume1/docker/go-cloud/docker-compose.yml`:

```yaml
version: '3.8'

services:
  app:
    image: golang:1.21-alpine
    container_name: gocloud_app
    working_dir: /app
    command: sh -c "go mod download && go run cmd/server/main.go"
    environment:
      - DB_HOST=172.17.0.1
      - DB_PORT=5432
      - DB_USER=${DB_USER}
      - DB_PASSWORD=${DB_PASSWORD}
      - DB_NAME=${DB_NAME}
      - DB_SSLMODE=disable
      - JWT_SECRET=${JWT_SECRET}
      - JWT_EXPIRATION_HOURS=24
      - JWT_REFRESH_EXPIRATION_HOURS=168
      - FILE_STORAGE_PATH=/data
      - MAX_FILE_SIZE_MB=100
      - SERVER_PORT=8080
      - SERVER_HOST=0.0.0.0
      - CORS_ALLOWED_ORIGINS=${CORS_ALLOWED_ORIGINS}
    ports:
      - "8080:8080"
    volumes:
      - /volume1/docker/go-cloud/data:/data
      - ./:/app:ro
    network_mode: bridge
    restart: unless-stopped
```

**Note**: Using `network_mode: bridge` allows the container to access the Docker gateway (172.17.0.1) where your PostgreSQL container is accessible.

#### Alternative: Use Docker Network (If both containers share a network)

If your `postgres-new` container is on a custom Docker network, you can join it:

```yaml
version: '3.8'

services:
  app:
    image: golang:1.21-alpine
    container_name: gocloud_app
    working_dir: /app
    command: sh -c "go mod download && go run cmd/server/main.go"
    environment:
      - DB_HOST=postgres-new
      - DB_PORT=5432
      - DB_USER=${DB_USER}
      - DB_PASSWORD=${DB_PASSWORD}
      - DB_NAME=${DB_NAME}
      - DB_SSLMODE=disable
      - JWT_SECRET=${JWT_SECRET}
      - JWT_EXPIRATION_HOURS=24
      - JWT_REFRESH_EXPIRATION_HOURS=168
      - FILE_STORAGE_PATH=/data
      - MAX_FILE_SIZE_MB=100
      - SERVER_PORT=8080
      - SERVER_HOST=0.0.0.0
      - CORS_ALLOWED_ORIGINS=${CORS_ALLOWED_ORIGINS}
    ports:
      - "8080:8080"
    volumes:
      - /volume1/docker/go-cloud/data:/data
      - ./:/app:ro
    networks:
      - your_existing_network_name
    restart: unless-stopped

networks:
  your_existing_network_name:
    external: true
```

To find the network name:
```bash
sudo docker inspect postgres-new | grep NetworkMode
# Or
sudo docker network ls
```

---

### Method 2: Docker Compose with New PostgreSQL Container

If you prefer to create a dedicated PostgreSQL instance for this project:

#### Step 1: Prepare docker-compose.yml

Create or upload this file to `/volume1/docker/go-cloud/docker-compose.yml`:

```yaml
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    container_name: gocloud_postgres
    environment:
      POSTGRES_USER: gocloud
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_DB: gocloud_db
    volumes:
      - /volume1/docker/go-cloud/postgres:/var/lib/postgresql/data
      - /volume1/docker/go-cloud/migrations:/docker-entrypoint-initdb.d:ro
    networks:
      - gocloud_network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U gocloud"]
      interval: 10s
      timeout: 5s
      retries: 5
    restart: unless-stopped

  app:
    image: golang:1.21-alpine
    container_name: gocloud_app
    working_dir: /app
    command: sh -c "go mod download && go run cmd/server/main.go"
    environment:
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_USER=gocloud
      - DB_PASSWORD=${DB_PASSWORD}
      - DB_NAME=gocloud_db
      - DB_SSLMODE=disable
      - JWT_SECRET=${JWT_SECRET}
      - JWT_EXPIRATION_HOURS=24
      - JWT_REFRESH_EXPIRATION_HOURS=168
      - FILE_STORAGE_PATH=/data
      - MAX_FILE_SIZE_MB=100
      - SERVER_PORT=8080
      - SERVER_HOST=0.0.0.0
      - CORS_ALLOWED_ORIGINS=${CORS_ALLOWED_ORIGINS}
    ports:
      - "8080:8080"
    volumes:
      - /volume1/docker/go-cloud/data:/data
      - ./:/app:ro
    depends_on:
      postgres:
        condition: service_healthy
    networks:
      - gocloud_network
    restart: unless-stopped

networks:
  gocloud_network:
    driver: bridge
```

#### Step 3: Create .env File

Create `/volume1/docker/go-cloud/.env`:

**For Existing PostgreSQL (postgres-new):**
```bash
# JWT Configuration (REQUIRED - Generate a strong secret)
JWT_SECRET=your_jwt_secret_key_minimum_32_characters_long

# CORS Configuration
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://your-server-ip:3000,http://YOUR_PUBLIC_IP:3000,http://your-server-ip:8080,http://YOUR_PUBLIC_IP:8080

# Optional: Adjust as needed
MAX_FILE_SIZE_MB=100
```

**For New PostgreSQL Container:**
```bash
# Database Configuration
DB_PASSWORD=your_secure_database_password_here

# JWT Configuration
JWT_SECRET=your_jwt_secret_key_minimum_32_characters_long

# CORS Configuration
CORS_ALLOWED_ORIGINS=http://your-nas-ip:8080,http://localhost:8080

# Optional: Adjust as needed
MAX_FILE_SIZE_MB=100
```

**Security Note**: Generate strong JWT secret:
```bash
# For JWT_SECRET (REQUIRED)
openssl rand -base64 48

# Example output: 8K3mN9pQ2rS5tU7vW0xY1zA3bC5dE7fG9hI1jK3lM5nO7pQ9rS
```

#### Step 4: Deploy via Container Manager

1. Open **Container Manager**
2. Go to **Project** tab
3. Click **Create**
4. Configure project:
   - **Project Name**: `go-cloud`
   - **Path**: `/docker/go-cloud`
   - **Source**: Select `docker-compose.yml`
5. Click **Next**
6. Review services
   - If using existing PostgreSQL: Only `app` service
   - If creating new PostgreSQL: Both `postgres` and `app` services
7. Click **Done**

Container Manager will:
- Pull required Docker images (golang:1.21-alpine)
- Create network (if using Method 2)
- Start the application
- Connect to your PostgreSQL database

#### Step 5: Verify Deployment

1. In Container Manager → **Project** → `go-cloud`
2. Check container status:
   - `gocloud_app`: Running (green)
3. View logs:
   - Click on `gocloud_app`
   - Check for: "Database connected successfully"
   - Check for: "Application initialized successfully"
   - Check for: "Server starting on 0.0.0.0:8080"

**If you see database connection errors:**
```bash
# Check if app can reach PostgreSQL
sudo docker exec gocloud_app ping -c 3 172.17.0.1

# Test PostgreSQL connection from app container
sudo docker exec gocloud_app nc -zv 172.17.0.1 5433

# View detailed logs
sudo docker logs gocloud_app
```

---

### Method 3: Manual Container Creation via Container Manager UI

If you prefer to use the Container Manager UI directly without Docker Compose:

#### Step 1: Create Application Container

1. Container Manager → **Container** tab → **Create**
2. Search: `golang:1.21-alpine`
3. Download the image
4. After download completes, click **Create** on the image
5. Configure **General Settings**:
   - **Container Name**: `gocloud_app`
   - **Command**: `sh -c "cd /app && go mod download && go run cmd/server/main.go"`
   
6. Configure **Port Settings**:
   - Local Port: `8080` → Container Port: `8080`

7. Configure **Volume Settings**:
   - Add Folder: `/volume1/docker/go-cloud/data` → Mount path: `/data`
   - Add Folder: `/volume1/docker/go-cloud` → Mount path: `/app` (Read-only)

8. Configure **Network**:
   - Network: `bridge` (default)
   - Or select your existing network if `postgres-new` is on a custom network

9. Configure **Environment Variables**:
   - `DB_HOST`: `172.17.0.1` (or `postgres-new` if on same network)
   - `DB_PORT`: `5433`
   - `DB_USER`: `your_db_user`
   - `DB_PASSWORD`: `YOUR_SECURE_PASSWORD_HERE`
   - `DB_NAME`: `pgdatabase`
   - `DB_SSLMODE`: `disable`
   - `JWT_SECRET`: `your-generated-secret-here`
   - `JWT_EXPIRATION_HOURS`: `24`
   - `JWT_REFRESH_EXPIRATION_HOURS`: `168`
   - `FILE_STORAGE_PATH`: `/data`
   - `MAX_FILE_SIZE_MB`: `100`
   - `SERVER_PORT`: `8080`
   - `SERVER_HOST`: `0.0.0.0`
   - `CORS_ALLOWED_ORIGINS`: `http://localhost:3000,http://your-server-ip:3000,http://your-server-ip:8080`

10. Click **Apply** and **Start**

#### Step 2: Verify Container

1. Check container is running (green status)
2. Click on container → **Logs**
3. Look for successful database connection and server start messages

---

## Configuration

### Network Access

#### Access from LAN
1. Find your NAS IP: `192.168.1.x`
2. Access API: `http://192.168.1.x:8080`

#### Port Forwarding (Internet Access)
1. **Control Panel** → **External Access** → **Router Configuration**
2. Create rule:
   - Service: Custom
   - Protocol: TCP
   - External Port: 8080 (or custom)
   - Internal Port: 8080
   - Internal IP: Your NAS IP

**Security Warning**: Always use HTTPS for internet access!

#### Reverse Proxy with SSL (Recommended)

1. **Control Panel** → **Login Portal** → **Advanced** → **Reverse Proxy**
2. Click **Create**
3. Configure:
   - **Description**: Go-Cloud API
   - **Source**:
     - Protocol: HTTPS
     - Hostname: `api.yourdomain.com`
     - Port: 443
   - **Destination**:
     - Protocol: HTTP
     - Hostname: localhost
     - Port: 8080
4. **Custom Header**: Add WebSocket support (if needed)
5. Enable **HSTS** and **HTTP/2**
6. Click **Save**

### Environment Variables

#### For Existing PostgreSQL Container (postgres-new)

Update environment variables in Container Manager or `.env` file:

```bash
# Server Configuration
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Database Configuration (Existing PostgreSQL)
DB_HOST=172.17.0.1
DB_PORT=5433
DB_USER=your_db_user
DB_PASSWORD=YOUR_SECURE_PASSWORD_HERE
DB_NAME=pgdatabase
DB_SSLMODE=disable

# JWT Configuration
JWT_SECRET=CHANGE_THIS_TO_RANDOM_STRING_MIN_32_CHARS
JWT_EXPIRATION_HOURS=24
JWT_REFRESH_EXPIRATION_HOURS=168

# File Storage Configuration
FILE_STORAGE_PATH=/data
MAX_FILE_SIZE_MB=100

# CORS Configuration (Based on your Node app settings)
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://your-server-ip:3000,http://YOUR_PUBLIC_IP:3000,http://your-server-ip:8080,http://YOUR_PUBLIC_IP:8080
```

#### For New PostgreSQL Container

```bash
# Server Configuration
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Database Configuration
DB_HOST=postgres
DB_PORT=5432
DB_USER=gocloud
DB_PASSWORD=CHANGE_THIS_SECURE_PASSWORD
DB_NAME=gocloud_db
DB_SSLMODE=disable

# JWT Configuration
JWT_SECRET=CHANGE_THIS_TO_RANDOM_STRING_MIN_32_CHARS
JWT_EXPIRATION_HOURS=24
JWT_REFRESH_EXPIRATION_HOURS=168

# File Storage Configuration
FILE_STORAGE_PATH=/data
MAX_FILE_SIZE_MB=100

# CORS Configuration
CORS_ALLOWED_ORIGINS=http://your-server-ip:8080,https://yourdomain.com
```

#### Update Environment Variables

**Via Container Manager UI:**
1. Container Manager → **Container** → `gocloud_app`
2. Stop container
3. Click **Edit**
4. Go to **Environment** tab
5. Update variables
6. Click **Save**
7. Start container

**Via Docker Compose:**
1. Edit `.env` file in `/volume1/docker/go-cloud/.env`
2. Restart: Container Manager → **Project** → `go-cloud` → **Action** → **Stop** → **Start**

---

## Testing

### Test 1: Health Check

Open web browser or use curl:

```bash
# From NAS SSH
curl http://localhost:8080/health

# From your computer
curl http://YOUR_NAS_IP:8080/health

# Expected response: OK
```

### Test 2: Login (Using Seed User)

```bash
curl -X POST http://YOUR_NAS_IP:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

**Expected Response**:
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "expires_in": 86400,
  "token_type": "Bearer"
}
```

### Test 3: Upload File

```bash
# Save the access_token from login
TOKEN="your_access_token_here"

# Upload a file
curl -X POST http://YOUR_NAS_IP:8080/api/v1/upload \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/path/to/test.pdf"
```

**Expected Response**:
```json
{
  "file_id": "123e4567-e89b-12d3-a456-426614174000",
  "filename": "test.pdf",
  "file_size": 12345,
  "mime_type": "application/pdf",
  "created_at": "2025-11-21T10:00:00Z"
}
```

### Test 4: List Files

```bash
curl -X GET http://YOUR_NAS_IP:8080/api/v1/files \
  -H "Authorization: Bearer $TOKEN"
```

### Test 5: Download File

```bash
# Use file_id from upload response
FILE_ID="123e4567-e89b-12d3-a456-426614174000"

curl -X GET http://YOUR_NAS_IP:8080/api/v1/download/$FILE_ID \
  -H "Authorization: Bearer $TOKEN" \
  -o downloaded_file.pdf
```

### Test 6: Delete File

```bash
curl -X DELETE http://YOUR_NAS_IP:8080/api/v1/files/$FILE_ID \
  -H "Authorization: Bearer $TOKEN"
```

### Test Suite Script

Create a test script `/volume1/docker/go-cloud/test.sh`:

```bash
#!/bin/bash

API_URL="http://localhost:8080"

echo "=== Go-Cloud API Test Suite ==="

# Test 1: Health Check
echo -e "\n1. Health Check..."
curl -s $API_URL/health
echo ""

# Test 2: Login
echo -e "\n2. Login..."
LOGIN_RESPONSE=$(curl -s -X POST $API_URL/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}')

echo $LOGIN_RESPONSE | jq '.'

# Extract token
TOKEN=$(echo $LOGIN_RESPONSE | jq -r '.access_token')

if [ "$TOKEN" == "null" ] || [ -z "$TOKEN" ]; then
  echo "Login failed!"
  exit 1
fi

echo "Token obtained: ${TOKEN:0:20}..."

# Test 3: List Files
echo -e "\n3. List Files..."
curl -s -X GET $API_URL/api/v1/files \
  -H "Authorization: Bearer $TOKEN" | jq '.'

# Test 4: Upload File
echo -e "\n4. Upload File..."
echo "Test file content" > /tmp/test.txt
UPLOAD_RESPONSE=$(curl -s -X POST $API_URL/api/v1/upload \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/tmp/test.txt")

echo $UPLOAD_RESPONSE | jq '.'

# Extract file ID
FILE_ID=$(echo $UPLOAD_RESPONSE | jq -r '.file_id')

# Test 5: Download File
echo -e "\n5. Download File..."
curl -s -X GET $API_URL/api/v1/download/$FILE_ID \
  -H "Authorization: Bearer $TOKEN" \
  -o /tmp/downloaded.txt

echo "Downloaded content:"
cat /tmp/downloaded.txt
echo ""

# Test 6: Delete File
echo -e "\n6. Delete File..."
curl -s -X DELETE $API_URL/api/v1/files/$FILE_ID \
  -H "Authorization: Bearer $TOKEN"
echo "File deleted"

# Cleanup
rm -f /tmp/test.txt /tmp/downloaded.txt

echo -e "\n=== All Tests Complete ==="
```

Make it executable and run:
```bash
chmod +x /volume1/docker/go-cloud/test.sh
cd /volume1/docker/go-cloud
./test.sh
```

---

## Monitoring & Maintenance

### View Container Logs

**Via Container Manager UI**:
1. Container Manager → **Container**
2. Select `gocloud_app`
3. Click **Logs** (top right)
4. View real-time logs

**Via SSH**:
```bash
# Application logs
sudo docker logs gocloud_app

# Follow logs
sudo docker logs -f gocloud_app

# Last 100 lines
sudo docker logs --tail 100 gocloud_app

# Database logs (if using dedicated postgres)
sudo docker logs gocloud_postgres

# Existing postgres-new logs
sudo docker logs postgres-new
```

### Check Container Resource Usage

1. Container Manager → **Container**
2. Select container
3. View **Resource** tab
   - CPU usage
   - Memory usage
   - Network I/O

### Backup Data

**Backup Files**:
```bash
# Via File Station or SSH
tar -czf /volume1/backups/gocloud-data-$(date +%Y%m%d).tar.gz \
  /volume1/docker/go-cloud/data
```

**Backup Database**:

If using existing PostgreSQL (postgres-new):
```bash
# Export go-cloud data from existing database
sudo docker exec postgres-new pg_dump -U your_db_user pgdatabase \
  -t cloudusers -t files -t refresh_tokens > \
  /volume1/backups/gocloud-db-$(date +%Y%m%d).sql
```

If using dedicated PostgreSQL:
```bash
# Export database
sudo docker exec gocloud_postgres pg_dump -U gocloud gocloud_db > \
  /volume1/backups/gocloud-db-$(date +%Y%m%d).sql
```

**Automated Backup (Task Scheduler)**:
1. **Control Panel** → **Task Scheduler**
2. **Create** → **Scheduled Task** → **User-defined script**
3. Schedule: Daily at 2:00 AM
4. Script (for existing PostgreSQL):
   ```bash
   #!/bin/bash
   BACKUP_DIR="/volume1/backups/gocloud"
   DATE=$(date +%Y%m%d)
   
   # Create backup directory if not exists
   mkdir -p $BACKUP_DIR
   
   # Backup database (go-cloud tables only)
   /usr/local/bin/docker exec postgres-new pg_dump -U your_db_user pgdatabase \
     -t cloudusers -t files -t refresh_tokens > \
     $BACKUP_DIR/db-$DATE.sql
   
   # Backup files
   tar -czf $BACKUP_DIR/data-$DATE.tar.gz \
     /volume1/docker/go-cloud/data
   
   # Delete backups older than 30 days
   find $BACKUP_DIR -type f -mtime +30 -delete
   ```

### Update Application

1. **Stop containers**:
   - Container Manager → **Project** → `go-cloud` → **Action** → **Stop**

2. **Pull new code** (if using git):
   ```bash
   cd /volume1/docker/go-cloud
   git pull
   ```

3. **Rebuild and start**:
   - Container Manager → **Project** → `go-cloud` → **Action** → **Build** → **Start**

### Monitor Storage

Check file storage usage:
```bash
du -sh /volume1/docker/go-cloud/data
```

Set quota alerts:
1. **Storage Manager** → **Volume** → **Volume 1**
2. Set quota for `/docker` folder

---

## Troubleshooting

### Container Won't Start

**Check logs**:
```bash
sudo docker logs gocloud_app
```

**Common issues**:
- Port 8080 already in use → Change in docker-compose.yml
- Database not ready → Wait for postgres health check
- Permission denied → Check folder permissions
- Docker permission denied → Use `sudo` or `sudo -i` for Docker commands

### Can't Connect to API

1. **Verify containers are running**:
   ```bash
   sudo docker ps | grep gocloud
   ```

2. **Check firewall**:
   - Control Panel → **Security** → **Firewall**
   - Ensure port 8080 is allowed

3. **Test from NAS itself**:
   ```bash
   curl http://localhost:8080/health
   ```

4. **Check network**:
   ```bash
   sudo docker network inspect bridge
   # Or if using custom network
   sudo docker network inspect gocloud_network
   ```

### Database Connection Failed

#### For Existing PostgreSQL (postgres-new)

1. **Verify postgres-new is running**:
   ```bash
   sudo docker ps | grep postgres-new
   ```

2. **Test connection from app container**:
   ```bash
   # Check network connectivity
   sudo docker exec gocloud_app ping -c 3 172.17.0.1
   
   # Check port accessibility
   sudo docker exec gocloud_app nc -zv 172.17.0.1 5433
   ```

3. **Test database credentials**:
   ```bash
   sudo docker exec -it postgres-new psql -U your_db_user -d pgdatabase -c "SELECT 1;"
   ```

4. **Check if schema exists**:
   ```bash
   sudo docker exec -it postgres-new psql -U your_db_user -d pgdatabase -c "\dt"
   ```
   
   If no tables exist, run migrations:
   ```bash
   sudo docker exec -i postgres-new psql -U your_db_user -d pgdatabase < /volume1/docker/go-cloud/migrations/001_init_schema.sql
   ```

5. **Check app logs for specific error**:
   ```bash
   sudo docker logs gocloud_app | grep -i "database\|connection\|error"
   ```

6. **Common fixes**:
   - Ensure `DB_HOST=172.17.0.1` (Docker gateway)
   - Verify `DB_PORT=5433` matches your PostgreSQL container
   - Check `DB_NAME=pgdatabase` exists
   - Confirm `DB_USER=your_db_user` has permissions

#### For New PostgreSQL Container

1. **Check postgres is running**:
   ```bash
   sudo docker logs gocloud_postgres
   ```

2. **Verify credentials in .env**

3. **Test database connection**:
   ```bash
   sudo docker exec -it gocloud_postgres psql -U gocloud -d gocloud_db -c "SELECT 1;"
   ```

### Files Not Uploading

1. **Check storage space**:
   ```bash
   df -h /volume1/docker/go-cloud/data
   ```

2. **Check permissions**:
   ```bash
   ls -la /volume1/docker/go-cloud/data
   ```

3. **Check file size limit** in `.env`:
   ```bash
   MAX_FILE_SIZE_MB=100
   ```

4. **Check logs for errors**:
   ```bash
   sudo docker logs gocloud_app | grep -i error
   ```

### Reset Everything

If you need to start fresh:

```bash
# Stop and remove containers
cd /volume1/docker/go-cloud
sudo docker-compose down -v

# Remove data (WARNING: Deletes all files and database)
sudo rm -rf /volume1/docker/go-cloud/data/*
sudo rm -rf /volume1/docker/go-cloud/postgres/*

# Restart
sudo docker-compose up -d
```

### Enable Debug Logging

Add to docker-compose.yml under app environment:
```yaml
environment:
  - LOG_LEVEL=debug
```

---

## Performance Tuning

### Increase Container Resources

1. Container Manager → **Container** → Select container
2. **Edit** → **Resource Limitation**
3. Adjust:
   - CPU Priority: Medium or High
   - Memory Limit: 512MB - 1GB for app, 256MB for postgres

### Optimize PostgreSQL

Create `/volume1/docker/go-cloud/postgres-config/postgresql.conf`:
```
# Memory Settings
shared_buffers = 128MB
effective_cache_size = 512MB
maintenance_work_mem = 64MB
work_mem = 8MB

# Connection Settings
max_connections = 50

# Performance
random_page_cost = 1.1
effective_io_concurrency = 200
```

Mount in docker-compose.yml:
```yaml
postgres:
  volumes:
    - /volume1/docker/go-cloud/postgres-config/postgresql.conf:/etc/postgresql/postgresql.conf
  command: postgres -c config_file=/etc/postgresql/postgresql.conf
```

---

## Security Recommendations

1. **Change default test user password** or disable:
   ```sql
   # For existing postgres-new
   sudo docker exec -it postgres-new psql -U your_db_user -d pgdatabase -c "DELETE FROM cloudusers WHERE username = 'testuser';"
   
   # For dedicated postgres
   sudo docker exec -it gocloud_postgres psql -U gocloud -d gocloud_db -c "DELETE FROM cloudusers WHERE username = 'testuser';"
   ```

2. **Use strong passwords** for DB_PASSWORD and JWT_SECRET

3. **Enable firewall** rules to limit access

4. **Use reverse proxy with HTTPS** for external access

5. **Regular updates**:
   ```bash
   sudo docker pull postgres:15-alpine
   sudo docker pull golang:1.21-alpine
   ```

6. **Monitor logs** for suspicious activity

7. **Set up fail2ban** (if accessing from internet)

---

## Additional Resources

- **Container Manager Documentation**: DSM Help → Container Manager
- **API Documentation**: See `API.md` in project
- **Security Guide**: See `SECURITY.md` in project

## Support

If you encounter issues:
1. Check logs: `sudo docker logs gocloud_app`
2. Review this guide's troubleshooting section
3. **Common Synology issues**:
   - Docker permission denied → Use `sudo` or switch to root: `sudo -i`
   - Task Scheduler needs full Docker path: `/usr/local/bin/docker`
4. Check GitHub Issues: https://github.com/VictorWeston/GO-Cloud-Storage-Service/issues
