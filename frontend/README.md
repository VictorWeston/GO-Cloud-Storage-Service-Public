# Go-Cloud Frontend API Tester

A comprehensive web-based testing interface for the Go-Cloud Storage API.

## Features

- 🔐 **Authentication**: Login with JWT token management
- 📁 **Folder Management**: Create, navigate, rename, and delete folders
- 📄 **File Operations**: Upload, download, move, star, and delete files
- 🔍 **Search & Filter**: Full-text search and virtual views (Recent, Starred)
- 🗑️ **Trash Management**: Soft delete with restore functionality
- 📊 **Request/Response Logging**: Real-time monitoring of API calls

## Quick Start

### Local Development

Run with any static file server:

```bash
# Python
python -m http.server 8084

# Node.js (http-server)
npx http-server -p 8084

# PHP
php -S localhost:8084
```

Then open http://localhost:8084

### Docker Deployment

Included in the main docker-compose.yml:

```bash
docker compose up -d frontend
```

Access at http://your-nas-ip:8084

## Structure

```
frontend/
├── index.html      # Main HTML structure
├── app.js          # JavaScript application logic
├── nginx.conf      # Nginx configuration
├── Dockerfile      # Container build file
└── README.md       # This file
```

## Configuration

The frontend auto-saves:
- API Base URL (default: http://your-server-ip:8081)
- JWT access token

These are stored in browser localStorage for persistence.

## API Endpoints Covered

### Authentication
- POST /api/v1/auth/login
- POST /api/v1/auth/refresh

### Folders
- POST /api/v1/folders (create)
- GET /api/v1/folders (list root)
- GET /api/v1/folders/{id} (get contents)
- GET /api/v1/folders/{id}/path (breadcrumbs)
- PUT /api/v1/folders/{id} (rename)
- DELETE /api/v1/folders/{id} (soft delete)

### Files
- POST /api/v1/upload
- GET /api/v1/files
- GET /api/v1/download/{file_id}
- POST /api/v1/files/{id}/move
- POST /api/v1/files/{id}/star
- DELETE /api/v1/files/{file_id}

### Virtual Views
- GET /api/v1/files/recent
- GET /api/v1/files/starred
- GET /api/v1/files/search?q={query}

### Trash
- GET /api/v1/trash
- POST /api/v1/trash/files/{id}/restore
- POST /api/v1/trash/folders/{id}/restore
- DELETE /api/v1/trash/files/{id}
- DELETE /api/v1/trash/folders/{id}

## Usage Tips

1. **Login First**: Most endpoints require authentication
2. **Copy UUIDs**: Use response logger to copy folder/file IDs for subsequent calls
3. **Clear Logs**: Use Clear buttons to declutter loggers
4. **Test Sequentially**: Create folders → Upload files → Test operations
5. **Check Responses**: Response logger shows JSON with proper formatting

## Browser Compatibility

Tested on:
- Chrome 90+
- Firefox 88+
- Safari 14+
- Edge 90+

## Security Warning

⚠️ This is a **development/testing tool** only!

- No rate limiting
- JWT tokens stored in localStorage (vulnerable to XSS)
- No CSRF protection
- Minimal input validation

**Do not expose to the internet without additional security measures!**

## Customization

### Change API URL Default

Edit `app.js`:
```javascript
// Line ~150
if (savedUrl) {
    document.getElementById('apiBaseUrl').value = savedUrl;
} else {
    document.getElementById('apiBaseUrl').value = 'http://YOUR-IP:8081';
}
```

### Add Custom Endpoints

Edit `app.js` endpoints object:
```javascript
const endpoints = {
    'Your Group': [
        {
            method: 'GET',
            path: '/api/v1/your/endpoint',
            description: 'Your description',
            inputs: [
                { name: 'param', type: 'text', placeholder: 'Value' }
            ]
        }
    ]
};
```

### Styling

All styles are inline in `index.html` for easy customization. Modify the `<style>` section.

## License

Same as parent project (Go-Cloud Storage Service)
