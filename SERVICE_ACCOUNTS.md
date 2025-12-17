# Service Accounts - API Key Authentication

## Overview

Service accounts allow external services (like your CRM) to authenticate using API keys instead of JWT tokens. This is ideal for machine-to-machine authentication where you don't want to manage user passwords or deal with token refresh logic.

## Key Differences: User vs Service Account

| Feature | Regular User | Service Account |
|---------|-------------|-----------------|
| Authentication | JWT (Bearer token) | API Key (X-API-Key header) |
| Login Required | Yes | No |
| Token Expiry | 15 minutes | Never expires |
| Password | Required | Not used |
| Intended For | Human users | Applications/services |
| Header | `Authorization: Bearer <jwt>` | `X-API-Key: sk_xxx` |

## Database Schema

The `cloudusers` table has been extended with:

```sql
-- User type enum
type: 'user' | 'service'

-- Unhashed API key (stored in plain text)
service_api_key: VARCHAR(255)

-- Constraints:
-- - service accounts MUST have service_api_key
-- - regular users MUST NOT have service_api_key
```

## Creating a Service Account

### Via Frontend UI

1. Login with your regular user account
2. Navigate to **Service Accounts** group
3. Click **Create Service Account**
4. Fill in:
   - `username`: Name for the service account (e.g., "crm-service")
   - `email`: Optional email
5. Click Execute

**Response (save the API key - shown only once!):**
```json
{
  "user_id": "abc-123-...",
  "username": "crm-service",
  "api_key": "sk_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "created_at": "2025-11-26T..."
}
```

### Via API

```bash
curl -X POST http://your-server-ip:8081/api/v1/service-accounts \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "crm-service",
    "email": "crm@example.com"
  }'
```

**⚠️ CRITICAL: Save the API key immediately! It's only shown once and cannot be retrieved later.**

## Using Service Account API Keys

### In Your CRM Service

Instead of logging in and managing JWT tokens, simply include the `X-API-Key` header:

```javascript
// Node.js example
const axios = require('axios');

const API_KEY = 'sk_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx';
const API_BASE_URL = 'http://your-server-ip:8081/api/v1';

async function uploadCallRecording(orgId, agentId, audioFile) {
  // 1. Create folder structure: /org-{orgId}/agent-{agentId}
  const orgFolder = await createFolder(`org-${orgId}`, null);
  const agentFolder = await createFolder(`agent-${agentId}`, orgFolder.folder_id);
  
  // 2. Upload recording to agent folder
  const formData = new FormData();
  formData.append('file', audioFile);
  formData.append('folder_id', agentFolder.folder_id);
  
  const response = await axios.post(`${API_BASE_URL}/upload`, formData, {
    headers: {
      'X-API-Key': API_KEY
    }
  });
  
  return response.data;
}

async function createFolder(name, parentId) {
  const response = await axios.post(`${API_BASE_URL}/folders`, {
    folder_name: name,
    parent_folder_id: parentId
  }, {
    headers: {
      'X-API-Key': API_KEY,
      'Content-Type': 'application/json'
    }
  });
  
  return response.data;
}
```

### Python Example

```python
import requests

API_KEY = 'sk_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx'
API_BASE_URL = 'http://your-server-ip:8081/api/v1'

headers = {
    'X-API-Key': API_KEY
}

# Create folder
def create_folder(name, parent_id=None):
    response = requests.post(
        f'{API_BASE_URL}/folders',
        json={'folder_name': name, 'parent_folder_id': parent_id},
        headers={**headers, 'Content-Type': 'application/json'}
    )
    return response.json()

# Upload file
def upload_recording(file_path, folder_id):
    with open(file_path, 'rb') as f:
        files = {'file': f}
        data = {'folder_id': folder_id}
        response = requests.post(
            f'{API_BASE_URL}/upload',
            files=files,
            data=data,
            headers=headers
        )
    return response.json()

# Example: Upload call recording
org_folder = create_folder('org-acme-corp')
agent_folder = create_folder('agent-john-doe', org_folder['folder_id'])
result = upload_recording('call-2025-11-26.mp3', agent_folder['folder_id'])
print(f"Uploaded: {result['file_id']}")
```

### cURL Examples

```bash
# Create folder
curl -X POST http://your-server-ip:8081/api/v1/folders \
  -H "X-API-Key: sk_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{"folder_name": "org-123"}'

# Upload file to folder
curl -X POST http://your-server-ip:8081/api/v1/upload \
  -H "X-API-Key: sk_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx" \
  -F "file=@recording.mp3" \
  -F "folder_id=abc-folder-uuid"

# List files in folder
curl -X GET http://your-server-ip:8081/api/v1/folders/abc-folder-uuid \
  -H "X-API-Key: sk_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"

# Download file
curl -X GET http://your-server-ip:8081/api/v1/download/file-uuid \
  -H "X-API-Key: sk_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx" \
  -o downloaded-recording.mp3
```

## CRM Integration Example

Your CRM can structure call recordings like this:

```
/
├── org-123/                    # Organization folder
│   ├── agent-456/             # Agent folder
│   │   ├── call-2025-11-26-10-30.mp3
│   │   ├── call-2025-11-26-14-15.mp3
│   │   └── ...
│   └── agent-789/
│       └── ...
└── org-456/
    └── ...
```

### Full CRM Integration Flow

```javascript
class CloudStorageService {
  constructor(apiKey, baseUrl) {
    this.apiKey = apiKey;
    this.baseUrl = baseUrl;
    this.headers = {
      'X-API-Key': apiKey
    };
  }

  async ensureFolderStructure(orgId, agentId) {
    // Get or create org folder
    const orgFolderName = `org-${orgId}`;
    let orgFolder = await this.findFolder(orgFolderName, null);
    
    if (!orgFolder) {
      orgFolder = await this.createFolder(orgFolderName, null);
    }
    
    // Get or create agent folder
    const agentFolderName = `agent-${agentId}`;
    let agentFolder = await this.findFolder(agentFolderName, orgFolder.folder_id);
    
    if (!agentFolder) {
      agentFolder = await this.createFolder(agentFolderName, orgFolder.folder_id);
    }
    
    return agentFolder;
  }

  async findFolder(name, parentId) {
    const response = await fetch(`${this.baseUrl}/folders`, {
      headers: this.headers
    });
    const folders = await response.json();
    
    return folders.find(f => 
      f.folder_name === name && 
      f.parent_folder_id === parentId
    );
  }

  async createFolder(name, parentId) {
    const response = await fetch(`${this.baseUrl}/folders`, {
      method: 'POST',
      headers: {
        ...this.headers,
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        folder_name: name,
        parent_folder_id: parentId
      })
    });
    return response.json();
  }

  async uploadCallRecording(orgId, agentId, callId, audioBlob) {
    // Ensure folder structure exists
    const agentFolder = await this.ensureFolderStructure(orgId, agentId);
    
    // Upload recording
    const formData = new FormData();
    formData.append('file', audioBlob, `call-${callId}.mp3`);
    formData.append('folder_id', agentFolder.folder_id);
    
    const response = await fetch(`${this.baseUrl}/upload`, {
      method: 'POST',
      headers: this.headers,
      body: formData
    });
    
    return response.json();
  }
}

// Usage in your CRM
const storage = new CloudStorageService(
  'sk_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx',
  'http://your-server-ip:8081/api/v1'
);

// When call ends, upload recording
await storage.uploadCallRecording(
  '123',              // org_id
  '456',              // agent_id
  'call-001',         // call_id
  recordingBlob       // audio file
);
```

## Managing Service Accounts

### List All Service Accounts

```bash
curl -X GET http://your-server-ip:8081/api/v1/service-accounts \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

Response:
```json
{
  "service_accounts": [
    {
      "user_id": "abc-123",
      "username": "crm-service",
      "email": "crm@example.com",
      "type": "service",
      "created_at": "2025-11-26T...",
      "updated_at": "2025-11-26T..."
    }
  ],
  "count": 1
}
```

**Note:** API keys are never shown in list responses (only on creation).

### Regenerate API Key

If an API key is compromised:

```bash
curl -X POST http://your-server-ip:8081/api/v1/service-accounts/{id}/regenerate \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

Response (save the new key!):
```json
{
  "user_id": "abc-123",
  "username": "crm-service",
  "api_key": "sk_NEW_KEY_HERE",
  "created_at": "2025-11-26T..."
}
```

**⚠️ The old API key is immediately invalidated!**

### Delete Service Account

```bash
curl -X DELETE http://your-server-ip:8081/api/v1/service-accounts/{id} \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**⚠️ This permanently deletes the service account. All API keys for this account will stop working.**

## Security Best Practices

### 1. **Store API Keys Securely**

❌ **DON'T:**
```javascript
const API_KEY = 'sk_xxx'; // Hardcoded in source code
```

✅ **DO:**
```javascript
// Use environment variables
const API_KEY = process.env.CLOUD_STORAGE_API_KEY;

// Or secure configuration management
const API_KEY = await secretsManager.get('cloud-storage-api-key');
```

### 2. **Rotate API Keys Regularly**

- Regenerate API keys every 90 days
- Immediately regenerate if compromised
- Update all services using the old key

### 3. **Use Dedicated Service Accounts**

Each service should have its own account:
- `crm-service` for CRM
- `analytics-service` for analytics
- `backup-service` for backups

This allows you to:
- Track which service is making requests
- Revoke access for specific services
- Set different permissions (future feature)

### 4. **Monitor API Key Usage**

Check logs for suspicious activity:
```bash
# On your NAS
sudo docker logs gocloud_app | grep "Service account"
```

### 5. **Never Expose API Keys**

- Don't commit to Git
- Don't send via email/Slack
- Don't log in application logs
- Don't include in client-side code

## Troubleshooting

### "Invalid API key"

**Causes:**
- API key is incorrect
- API key was regenerated or deleted
- Using API key with `Authorization: Bearer` (should use `X-API-Key`)

**Fix:**
```bash
# Verify service account exists
curl http://your-server-ip:8081/api/v1/service-accounts \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"

# If needed, regenerate key
curl -X POST http://your-server-ip:8081/api/v1/service-accounts/{id}/regenerate \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### "Missing authorization header or API key"

**Cause:** Neither `Authorization` nor `X-API-Key` header provided

**Fix:**
```bash
# Ensure X-API-Key header is set
curl -H "X-API-Key: sk_xxx" http://your-server-ip:8081/api/v1/folders
```

### Service account can't access files

**Cause:** Data isolation - service accounts can only see their own files

**Solution:** Each service account has its own namespace. Files uploaded by `crm-service` are only visible to `crm-service`, not to other service accounts or regular users.

If you need shared access, use the same service account across all parts of your CRM.

## API Endpoint Reference

All service account management endpoints require JWT authentication (regular user login):

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| POST | `/api/v1/service-accounts` | Create service account | JWT |
| GET | `/api/v1/service-accounts` | List service accounts | JWT |
| DELETE | `/api/v1/service-accounts/{id}` | Delete service account | JWT |
| POST | `/api/v1/service-accounts/{id}/regenerate` | Regenerate API key | JWT |

All other endpoints (files, folders, upload, etc.) support both JWT and API key authentication:

| Method | Endpoint | Auth Options |
|--------|----------|--------------|
| POST | `/api/v1/upload` | JWT or X-API-Key |
| GET | `/api/v1/files` | JWT or X-API-Key |
| POST | `/api/v1/folders` | JWT or X-API-Key |
| GET | `/api/v1/download/{id}` | JWT or X-API-Key |
| ... | (all protected routes) | JWT or X-API-Key |

## Migration Guide

To add service account support to existing deployment:

```bash
# 1. Pull latest code
cd /volume1/docker/go-cloud
git pull

# 2. Run migration
sudo docker exec -i postgres-new psql -U superadmin -d pgdatabase < migrations/004_add_service_accounts.sql

# 3. Rebuild containers
sudo docker compose down
sudo docker compose up -d --build

# 4. Create service account via frontend or API
# 5. Update your CRM to use X-API-Key authentication
```

## Example: Complete CRM Integration

See the full example code above for a production-ready integration pattern that handles:
- Automatic folder structure creation
- Folder caching to avoid duplicate creates
- Error handling
- Retry logic
- Idempotent operations

This allows your CRM to:
1. **Store recordings**: Upload call recordings organized by org/agent
2. **Retrieve recordings**: Download recordings for playback
3. **Search recordings**: Find recordings by filename/date
4. **Clean up**: Delete old recordings after retention period

All without managing user passwords or JWT refresh tokens!
