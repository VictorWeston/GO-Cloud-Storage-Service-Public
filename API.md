# Go-Cloud API Documentation

Complete API reference for the Go-Cloud Secure File Service.

**Base URL**: `http://localhost:8080` (development)

**Authentication**: Bearer JWT token (except for login/refresh endpoints)

---

## Table of Contents
1. [Authentication](#authentication)
2. [File Metadata Operations](#file-metadata-operations)
3. [File Upload & Download](#file-upload--download)
4. [Error Responses](#error-responses)
5. [Rate Limiting](#rate-limiting)

---

## Authentication

### Login

Authenticate a user and receive access and refresh tokens.

**Endpoint**: `POST /api/v1/auth/login`

**Headers**:
```
Content-Type: application/json
```

**Request Body**:
```json
{
  "username": "testuser",
  "password": "password123"
}
```

**Response** (`200 OK`):
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "expires_in": 86400,
  "token_type": "Bearer"
}
```

**Error Responses**:
- `400 Bad Request`: Missing or invalid credentials
- `401 Unauthorized`: Invalid username or password

---

### Refresh Token

Get a new access token using a refresh token.

**Endpoint**: `POST /api/v1/auth/refresh`

**Headers**:
```
Content-Type: application/json
```

**Request Body**:
```json
{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Response** (`200 OK`):
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "660e8400-e29b-41d4-a716-446655440000",
  "expires_in": 86400,
  "token_type": "Bearer"
}
```

**Error Responses**:
- `400 Bad Request`: Missing refresh token
- `401 Unauthorized`: Invalid or expired refresh token

---

## File Metadata Operations

All file metadata endpoints require authentication.

### List Files

Get all files owned by the authenticated user.

**Endpoint**: `GET /api/v1/files`

**Headers**:
```
Authorization: Bearer <access_token>
```

**Response** (`200 OK`):
```json
{
  "files": [
    {
      "file_id": "123e4567-e89b-12d3-a456-426614174000",
      "user_id": "550e8400-e29b-41d4-a716-446655440000",
      "filename": "document.pdf",
      "file_size": 1048576,
      "mime_type": "application/pdf",
      "created_at": "2025-11-18T10:30:00Z",
      "updated_at": "2025-11-18T10:30:00Z"
    },
    {
      "file_id": "223e4567-e89b-12d3-a456-426614174001",
      "user_id": "550e8400-e29b-41d4-a716-446655440000",
      "filename": "photo.jpg",
      "file_size": 2097152,
      "mime_type": "image/jpeg",
      "created_at": "2025-11-18T11:00:00Z",
      "updated_at": "2025-11-18T11:00:00Z"
    }
  ],
  "count": 2
}
```

**Error Responses**:
- `401 Unauthorized`: Missing or invalid token

---

### Get File Metadata

Get metadata for a specific file.

**Endpoint**: `GET /api/v1/files/{file_id}`

**Headers**:
```
Authorization: Bearer <access_token>
```

**URL Parameters**:
- `file_id` (UUID): The file's unique identifier

**Response** (`200 OK`):
```json
{
  "file_id": "123e4567-e89b-12d3-a456-426614174000",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "filename": "document.pdf",
  "file_size": 1048576,
  "mime_type": "application/pdf",
  "created_at": "2025-11-18T10:30:00Z",
  "updated_at": "2025-11-18T10:30:00Z"
}
```

**Error Responses**:
- `400 Bad Request`: Invalid file ID format
- `401 Unauthorized`: Missing or invalid token
- `404 Not Found`: File not found or not owned by user

---

### Delete File

Delete a file and its metadata.

**Endpoint**: `DELETE /api/v1/files/{file_id}`

**Headers**:
```
Authorization: Bearer <access_token>
```

**URL Parameters**:
- `file_id` (UUID): The file's unique identifier

**Response** (`204 No Content`):
No body returned.

**Error Responses**:
- `400 Bad Request`: Invalid file ID format
- `401 Unauthorized`: Missing or invalid token
- `404 Not Found`: File not found or not owned by user

---

## File Upload & Download

### Upload File

Upload a file to the server.

**Endpoint**: `POST /api/v1/upload`

**Headers**:
```
Authorization: Bearer <access_token>
Content-Type: multipart/form-data
```

**Form Data**:
- `file` (required): The file to upload

**Response** (`201 Created`):
```json
{
  "file_id": "123e4567-e89b-12d3-a456-426614174000",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "filename": "document.pdf",
  "file_size": 1048576,
  "mime_type": "application/pdf",
  "created_at": "2025-11-18T10:30:00Z",
  "updated_at": "2025-11-18T10:30:00Z"
}
```

**File Type Restrictions**:
- **Allowed Types**: Documents (PDF, TXT, Office), Images (JPEG, PNG, GIF, etc.), Archives (ZIP, RAR, etc.), Audio, Video, Code files
- **Prohibited Types**: Executables (.exe, .bat, .dll, .sh, etc.)
- **Max Size**: 100MB (default, configurable)

**Error Responses**:
- `400 Bad Request`: File too large, invalid file type, missing file, or invalid form data
- `401 Unauthorized`: Missing or invalid token
- `500 Internal Server Error`: Server error during file save

**Example (curl)**:
```bash
curl -X POST http://localhost:8080/api/v1/upload \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -F "file=@/path/to/document.pdf"
```

---

### Download File

Download a file from the server.

**Endpoint**: `GET /api/v1/download/{file_id}`

**Headers**:
```
Authorization: Bearer <access_token>
```

**URL Parameters**:
- `file_id` (UUID): The file's unique identifier

**Response** (`200 OK`):
Binary file stream with headers:
```
Content-Disposition: attachment; filename="document.pdf"
Content-Type: application/pdf
Content-Length: 1048576
```

**Error Responses**:
- `400 Bad Request`: Invalid file ID format
- `401 Unauthorized`: Missing or invalid token
- `403 Forbidden`: Access denied (security violation)
- `404 Not Found`: File not found or not owned by user

**Example (curl)**:
```bash
curl -X GET http://localhost:8080/api/v1/download/123e4567-e89b-12d3-a456-426614174000 \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -o downloaded_file.pdf
```

---

## Error Responses

All errors follow a consistent format:

```json
{
  "error": "Bad Request",
  "message": "Detailed error message"
}
```

### Common HTTP Status Codes

| Code | Meaning | Description |
|------|---------|-------------|
| 200 | OK | Request successful |
| 201 | Created | Resource created successfully |
| 204 | No Content | Success with no response body |
| 400 | Bad Request | Invalid request format or parameters |
| 401 | Unauthorized | Missing or invalid authentication |
| 403 | Forbidden | Valid auth but insufficient permissions |
| 404 | Not Found | Resource doesn't exist |
| 429 | Too Many Requests | Rate limit exceeded |
| 500 | Internal Server Error | Server error |

---

## Rate Limiting

**Limits**: 10 requests per second per IP address, with burst of 20

**Response when exceeded** (`429 Too Many Requests`):
```
Rate limit exceeded. Please try again later.
```

**Headers**: None (limits are IP-based)

**Recommendation**: Implement exponential backoff when receiving 429 responses.

---

## Health Check

Check if the service and database are operational.

**Endpoint**: `GET /health`

**Headers**: None required

**Response** (`200 OK`):
```
OK
```

**Response** (`503 Service Unavailable`):
```
Database unavailable
```

---

## Security Notes

1. **HTTPS Required**: Use HTTPS in production (all examples show HTTP for development)
2. **Token Storage**: Store tokens securely (never in localStorage for web apps, prefer httpOnly cookies)
3. **Token Expiration**: Access tokens expire in 24 hours (configurable)
4. **File Isolation**: Users can only access their own files
5. **Path Security**: All file operations are sandboxed to user directories

---

## Complete Request Flow Example

### 1. Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'
```

### 2. Upload File
```bash
curl -X POST http://localhost:8080/api/v1/upload \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -F "file=@document.pdf"
```

### 3. List Files
```bash
curl -X GET http://localhost:8080/api/v1/files \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### 4. Download File
```bash
curl -X GET http://localhost:8080/api/v1/download/FILE_ID \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -o downloaded.pdf
```

### 5. Delete File
```bash
curl -X DELETE http://localhost:8080/api/v1/files/FILE_ID \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

---

## Support

For issues or questions, refer to the main README.md or SECURITY.md documentation.
