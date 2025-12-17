# Go-Cloud Secure File Service

A production-ready, secure file storage API service built with Go. This service provides authenticated users with isolated file storage through a RESTful API, designed to run on a NAS in a Docker container.

## Features

- 🔑 **JWT-based Authentication** - Secure token-based authentication with refresh tokens
- 🛡️ **Authorization Middleware** - Request-level authorization checks
- 💾 **File Upload/Download** - Streaming file operations with user sandboxing
- 🗃️ **Metadata Management** - PostgreSQL-backed file metadata
- 🐳 **Docker Support** - Containerized deployment ready for NAS
- 🔒 **Security First** - Rate limiting, file type validation, never trust the client
- ⚡ **High Performance** - Streaming I/O, connection pooling, efficient routing
- 📊 **Battle-Tested** - Comprehensive unit and integration tests

## Project Structure

```
Go-Cloud/
├── cmd/
│   └── server/           # Main application entry point
├── internal/
│   ├── auth/            # Authentication logic (JWT, password hashing)
│   ├── config/          # Configuration management
│   ├── database/        # Database connection and queries
│   ├── handlers/        # HTTP request handlers
│   ├── middleware/      # HTTP middleware (auth, logging)
│   └── models/          # Data models
├── migrations/          # SQL migration files
├── .env.example         # Environment variables template
├── Dockerfile           # Container definition
├── docker-compose.yml   # Multi-container setup
└── README.md
```

## Dependencies

- **Chi Router** - Lightweight, fast HTTP router
- **JWT** - Token generation and validation
- **PostgreSQL Driver** - Database connectivity
- **bcrypt** - Password hashing
- **UUID** - Unique identifier generation
- **godotenv** - Environment variable management

## Quick Start

### Prerequisites
- Go 1.21 or higher
- Docker & Docker Compose (for containerized deployment)
- PostgreSQL 15+ (if running without Docker)

### 1. Clone and Setup

```bash
git clone https://github.com/VictorWeston/GO-Cloud-Storage-Service.git
cd Go-Cloud

# Copy environment template
cp .env.example .env
```

### 2. Configure Environment

Edit `.env` with your settings:

```bash
# REQUIRED: Change these for production!
JWT_SECRET=your-very-secure-random-secret-key-min-32-chars
DB_PASSWORD=your-secure-database-password

# Optional: Adjust as needed
SERVER_PORT=8080
MAX_FILE_SIZE_MB=100
CORS_ALLOWED_ORIGINS=http://localhost:3000,https://yourdomain.com
```

### 3. Run with Docker Compose (Recommended)

```bash
# Start all services (app + PostgreSQL)
docker-compose up -d

# View logs
docker-compose logs -f app

# Stop services
docker-compose down
```

Access the API at `http://localhost:8080`

### 4. Run Locally (Development)

```bash
# Install dependencies
go mod download

# Start PostgreSQL (if not using Docker)
# psql -U postgres -f migrations/001_init_schema.sql

# Run the server
go run cmd/server/main.go
```

### 5. Test the API

```bash
# Health check
curl http://localhost:8080/health

# Login (using seed user)
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'

# Upload a file (replace YOUR_TOKEN with access_token from login)
curl -X POST http://localhost:8080/api/v1/upload \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -F "file=@path/to/file.pdf"
```

See [API.md](API.md) for complete API documentation.

## API Endpoints (Coming in Future Phases)

### Authentication
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh JWT token

### File Metadata
- `GET /api/v1/files` - List user's files
- `GET /api/v1/files/:file_id` - Get file metadata
- `DELETE /api/v1/files/:file_id` - Delete file

### File Operations
- `POST /api/v1/upload` - Upload file
- `GET /api/v1/download/:file_id` - Download file

## Testing

Run the test suite:

```bash
# All tests
go test ./... -v

# Specific package
go test ./internal/auth -v
go test ./internal/middleware -v
go test ./internal/handlers -v

# With coverage
go test ./... -cover
```

## Production Deployment

### NAS Deployment (Synology/QNAP)

1. **Install Container Manager** on your NAS

2. **Create Volume Mappings**:
   - App data: `/volume1/org-storage` → `/data` (in container)
   - Database: Named volume for PostgreSQL

3. **Upload `docker-compose.yml`** to your NAS

4. **Set Environment Variables** in Container Manager:
   - `JWT_SECRET` - Strong random string (min 32 chars)
   - `DB_PASSWORD` - Strong database password
   - `CORS_ALLOWED_ORIGINS` - Your allowed domains

5. **Deploy Stack** using Container Manager

6. **Configure Reverse Proxy** (optional):
   - Point your domain to the container
   - Enable HTTPS/SSL
   - Example for Nginx: see deployment guide below

### Security Checklist

Before deploying to production:

- [ ] Change `JWT_SECRET` to a strong random value
- [ ] Change `DB_PASSWORD` to a strong password
- [ ] Set `DB_SSLMODE=require` or `verify-full`
- [ ] Configure `CORS_ALLOWED_ORIGINS` to specific domains
- [ ] Enable HTTPS (use reverse proxy)
- [ ] Review file size limits (`MAX_FILE_SIZE_MB`)
- [ ] Set up regular database backups
- [ ] Configure log rotation
- [ ] Set up monitoring/alerting

See [SECURITY.md](SECURITY.md) for comprehensive security guide.

### Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `SERVER_PORT` | No | 8080 | HTTP server port |
| `SERVER_HOST` | No | 0.0.0.0 | Server bind address |
| `DB_HOST` | Yes | postgres | PostgreSQL host |
| `DB_PORT` | No | 5432 | PostgreSQL port |
| `DB_USER` | Yes | gocloud | Database user |
| `DB_PASSWORD` | **Yes** | - | Database password |
| `DB_NAME` | Yes | gocloud_db | Database name |
| `DB_SSLMODE` | No | disable | SSL mode (require in prod) |
| `JWT_SECRET` | **Yes** | - | JWT signing secret |
| `JWT_EXPIRATION_HOURS` | No | 24 | Access token expiration |
| `JWT_REFRESH_EXPIRATION_HOURS` | No | 168 | Refresh token expiration |
| `FILE_STORAGE_PATH` | No | /data | File storage directory |
| `MAX_FILE_SIZE_MB` | No | 100 | Max upload size (MB) |
| `CORS_ALLOWED_ORIGINS` | No | * | Comma-separated origins |

## Documentation

- **[API.md](API.md)** - Complete API reference with examples
- **[SECURITY.md](SECURITY.md)** - Security best practices and guidelines
- **[docker-compose.yml](docker-compose.yml)** - Container orchestration config

## Development Roadmap

- [x] Phase 1: Project Setup & Dependencies
- [x] Phase 2: Database Schema & Configuration
- [x] Phase 3: Authentication System
- [x] Phase 4: Authorization Middleware
- [x] Phase 5: File Metadata Operations
- [x] Phase 6: File Upload & Download
- [x] Phase 7: Security Hardening
- [x] Phase 8: Testing & Documentation

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Troubleshooting

### Database Connection Failed
- Verify PostgreSQL is running: `docker-compose ps`
- Check credentials in `.env`
- Ensure database is initialized: `docker-compose logs postgres`

### Rate Limit Errors
- Default: 10 req/sec per IP
- Adjust in `cmd/server/main.go`: `NewRateLimiter(10, 20)`

### File Upload Fails
- Check file type is allowed (see `internal/handlers/validation.go`)
- Verify file size is under limit
- Ensure storage directory has write permissions

### Cannot Access Files
- Verify JWT token is valid and not expired
- Ensure user owns the file (users can only access own files)
- Check file exists on disk

## License

MIT License - see [LICENSE](LICENSE) file for details

## Support

- **Issues**: [GitHub Issues](https://github.com/VictorWeston/GO-Cloud-Storage-Service/issues)
- **Documentation**: See API.md and SECURITY.md
- **Security**: Report vulnerabilities privately via GitHub Security tab
