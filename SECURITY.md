# Security Best Practices

This document outlines the security measures implemented in Go-Cloud.

## Authentication & Authorization

### JWT Security
- **Secret Key**: Must be strong and kept secret (min 32 characters recommended)
- **Token Expiration**: Access tokens expire in 24 hours (configurable)
- **Refresh Tokens**: Expire in 7 days, stored hashed in database
- **Token Revocation**: Refresh tokens can be revoked and are marked as such in DB

### Password Security
- **Hashing**: bcrypt with cost factor 10
- **Storage**: Only hashed passwords stored in database
- **Transmission**: Passwords only accepted over HTTPS in production

## Request Security

### Rate Limiting
- **Global Limit**: 10 requests/second per IP with burst of 20
- **Purpose**: Prevents brute force attacks and DoS
- **Implementation**: Token bucket algorithm with automatic cleanup

### Input Validation
- **Request Size**: Non-upload requests limited to 10MB
- **Content-Type**: Validated for all POST/PUT requests
- **File Size**: Upload size enforced (default 100MB, configurable)
- **File Types**: Whitelist-based validation for allowed MIME types and extensions

### Sanitization
- **Filenames**: Path separators and null bytes removed
- **SQL Injection**: Prevented via parameterized queries
- **Path Traversal**: Prevented via sandboxing and validation

## File Security

### Sandboxing
- **User Isolation**: Each user's files stored in separate directory (`/data/{user_id}/`)
- **Path Validation**: Download endpoint verifies file path is within user's directory
- **Authorization**: All file operations require valid JWT and ownership check

### File Type Validation
- **MIME Type**: Checked against whitelist
- **Extension**: Validated against allowed extensions
- **Double Check**: MIME type must match file extension

### Allowed File Types
- Documents: PDF, TXT, CSV, JSON, XML, Office files
- Images: JPEG, PNG, GIF, WebP, SVG, BMP
- Archives: ZIP, RAR, TAR, GZ, 7Z
- Audio: MP3, WAV, OGG
- Video: MP4, MPEG, WebM, AVI
- Code: HTML, CSS, JS, Python, Go, Java, C/C++

## HTTP Security Headers

### Implemented Headers
```
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
X-XSS-Protection: 1; mode=block
Strict-Transport-Security: max-age=31536000; includeSubDomains
Referrer-Policy: strict-origin-when-cross-origin
Content-Security-Policy: default-src 'self'
```

## CORS Configuration

### Settings
- **Allowed Origins**: Configurable via `CORS_ALLOWED_ORIGINS` env var
- **Allowed Methods**: GET, POST, PUT, DELETE, OPTIONS
- **Credentials**: Allowed for authenticated requests
- **Max Age**: 5 minutes (300 seconds)

## Error Handling

### Secure Logging
- **No Sensitive Data**: Passwords, tokens never logged
- **Stack Traces**: Only logged server-side, never sent to client
- **Error Messages**: Generic messages to client, detailed logs server-side
- **Panic Recovery**: Graceful recovery with secure error response

## Database Security

### Connection Security
- **SSL Mode**: Configurable (use 'require' or 'verify-full' in production)
- **Credentials**: Stored in environment variables, never in code
- **Connection Pool**: Limited connections to prevent resource exhaustion

### Query Security
- **Parameterized Queries**: All queries use placeholders
- **Input Validation**: Data validated before database operations
- **Transactions**: Used for multi-step operations (delete file)

## Deployment Recommendations

### Production Checklist
- [ ] Change default `JWT_SECRET` to strong random value (32+ chars)
- [ ] Change default `DB_PASSWORD` to strong password
- [ ] Set `DB_SSLMODE=require` or `verify-full`
- [ ] Use HTTPS (TLS/SSL) for all connections
- [ ] Configure `CORS_ALLOWED_ORIGINS` to specific domains
- [ ] Review and adjust rate limits based on usage
- [ ] Set up monitoring and alerting
- [ ] Regular security audits and updates
- [ ] Backup strategy for database and files
- [ ] Firewall rules (only expose necessary ports)

### Environment Variables
Never commit `.env` file to version control. Use `.env.example` as template.

### Container Security
- Run container with non-root user
- Limit container resources (CPU, memory)
- Use read-only filesystem where possible
- Scan container images for vulnerabilities
- Keep base images updated

## Incident Response

### If Compromised
1. Rotate JWT secret immediately (invalidates all tokens)
2. Force password reset for all users
3. Revoke all refresh tokens
4. Review access logs
5. Patch vulnerability
6. Notify affected users

## Regular Maintenance

### Security Updates
- Update Go and dependencies monthly
- Monitor security advisories
- Test updates in staging before production
- Keep database and OS updated

### Monitoring
- Failed login attempts
- Rate limit violations
- Unusual file access patterns
- Error rates and types
- Resource usage anomalies
