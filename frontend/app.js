// Global state
let apiBaseUrl = '';
let jwtToken = '';

// Endpoint definitions grouped by functionality
const endpoints = {
    'Authentication': [
        {
            method: 'POST',
            path: '/api/v1/auth/login',
            description: 'Login user',
            inputs: [
                { name: 'username', type: 'text', placeholder: 'testuser' },
                { name: 'password', type: 'password', placeholder: 'password123' }
            ]
        },
        {
            method: 'POST',
            path: '/api/v1/auth/refresh',
            description: 'Refresh access token',
            inputs: [
                { name: 'refresh_token', type: 'text', placeholder: 'Refresh token from login' }
            ]
        }
    ],
    'Folder Operations': [
        {
            method: 'POST',
            path: '/api/v1/folders',
            description: 'Create new folder',
            inputs: [
                { name: 'folder_name', type: 'text', placeholder: 'Photos' },
                { name: 'parent_folder_id', type: 'text', placeholder: 'Optional: UUID of parent folder' }
            ]
        },
        {
            method: 'GET',
            path: '/api/v1/folders',
            description: 'List root folders',
            inputs: []
        },
        {
            method: 'GET',
            path: '/api/v1/folders/{id}',
            description: 'Get folder contents',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'Folder UUID or "root"' }
            ]
        },
        {
            method: 'GET',
            path: '/api/v1/folders/{id}/path',
            description: 'Get folder breadcrumb path',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'Folder UUID' }
            ]
        },
        {
            method: 'PUT',
            path: '/api/v1/folders/{id}',
            description: 'Rename folder',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'Folder UUID' },
                { name: 'folder_name', type: 'text', placeholder: 'New folder name' }
            ]
        },
        {
            method: 'DELETE',
            path: '/api/v1/folders/{id}',
            description: 'Delete folder (move to trash)',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'Folder UUID' }
            ]
        }
    ],
    'File Operations': [
        {
            method: 'POST',
            path: '/api/v1/upload',
            description: 'Upload file',
            inputs: [
                { name: 'file', type: 'file', placeholder: 'Select file' },
                { name: 'folder_id', type: 'text', placeholder: 'Optional: Folder UUID' }
            ]
        },
        {
            method: 'GET',
            path: '/api/v1/files',
            description: 'List all files',
            inputs: []
        },
        {
            method: 'GET',
            path: '/api/v1/download/{file_id}',
            description: 'Download file',
            inputs: [
                { name: 'file_id', type: 'text', placeholder: 'File UUID' }
            ]
        },
        {
            method: 'POST',
            path: '/api/v1/files/{id}/move',
            description: 'Move file to folder',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'File UUID' },
                { name: 'folder_id', type: 'text', placeholder: 'Destination folder UUID (null for root)' }
            ]
        },
        {
            method: 'POST',
            path: '/api/v1/files/{id}/star',
            description: 'Star/unstar file',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'File UUID' },
                { name: 'starred', type: 'checkbox', placeholder: 'true/false' }
            ]
        },
        {
            method: 'DELETE',
            path: '/api/v1/files/{file_id}',
            description: 'Delete file (move to trash)',
            inputs: [
                { name: 'file_id', type: 'text', placeholder: 'File UUID' }
            ]
        }
    ],
    'Virtual Views': [
        {
            method: 'GET',
            path: '/api/v1/files/recent',
            description: 'List recent files (last 50)',
            inputs: []
        },
        {
            method: 'GET',
            path: '/api/v1/files/starred',
            description: 'List starred files',
            inputs: []
        },
        {
            method: 'GET',
            path: '/api/v1/files/search',
            description: 'Search files',
            inputs: [
                { name: 'q', type: 'text', placeholder: 'Search query' }
            ]
        }
    ],
    'Trash Management': [
        {
            method: 'GET',
            path: '/api/v1/trash',
            description: 'List trash contents',
            inputs: []
        },
        {
            method: 'POST',
            path: '/api/v1/trash/files/{id}/restore',
            description: 'Restore file from trash',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'File UUID' }
            ]
        },
        {
            method: 'POST',
            path: '/api/v1/trash/folders/{id}/restore',
            description: 'Restore folder from trash',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'Folder UUID' }
            ]
        },
        {
            method: 'DELETE',
            path: '/api/v1/trash/files/{id}',
            description: 'Permanently delete file',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'File UUID' }
            ]
        },
        {
            method: 'DELETE',
            path: '/api/v1/trash/folders/{id}',
            description: 'Permanently delete folder',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'Folder UUID' }
            ]
        }
    ],
    'Service Accounts': [
        {
            method: 'POST',
            path: '/api/v1/service-accounts',
            description: 'Create service account (returns API key once)',
            inputs: [
                { name: 'username', type: 'text', placeholder: 'Service account name' },
                { name: 'email', type: 'text', placeholder: 'Email (optional)' }
            ]
        },
        {
            method: 'GET',
            path: '/api/v1/service-accounts',
            description: 'List all service accounts',
            inputs: []
        },
        {
            method: 'DELETE',
            path: '/api/v1/service-accounts/{id}',
            description: 'Delete service account',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'Service account UUID' }
            ]
        },
        {
            method: 'POST',
            path: '/api/v1/service-accounts/{id}/regenerate',
            description: 'Regenerate API key (returns new key once)',
            inputs: [
                { name: 'id', type: 'text', placeholder: 'Service account UUID' }
            ]
        }
    ]
};

// Initialize app
function initApp() {
    loadEndpoints();
    
    // Check for saved session
    const savedUrl = localStorage.getItem('apiBaseUrl');
    const savedToken = localStorage.getItem('jwtToken');
    
    if (savedUrl) {
        document.getElementById('apiBaseUrl').value = savedUrl;
    }
    
    if (savedToken) {
        apiBaseUrl = savedUrl;
        jwtToken = savedToken;
        showMainApp();
    }
}

// Login function
async function login() {
    const url = document.getElementById('apiBaseUrl').value;
    const username = document.getElementById('loginUsername').value;
    const password = document.getElementById('loginPassword').value;
    
    if (!url || !username || !password) {
        alert('Please fill in all fields');
        return;
    }
    
    try {
        const response = await fetch(`${url}/api/v1/auth/login`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ username, password })
        });
        
        const data = await response.json();
        
        if (response.ok && data.access_token) {
            apiBaseUrl = url;
            jwtToken = data.access_token;
            
            // Save to localStorage
            localStorage.setItem('apiBaseUrl', url);
            localStorage.setItem('jwtToken', data.access_token);
            
            showMainApp();
            logResponse('Login successful', data);
        } else {
            alert(`Login failed: ${data.message || 'Unknown error'}`);
            logResponse('Login failed', data);
        }
    } catch (error) {
        alert(`Login error: ${error.message}`);
        logResponse('Login error', { error: error.message });
    }
}

// Logout function
function logout() {
    jwtToken = '';
    apiBaseUrl = '';
    localStorage.removeItem('jwtToken');
    
    document.getElementById('mainApp').classList.add('hidden');
    document.getElementById('loginForm').classList.remove('hidden');
    updateAuthStatus();
}

// Show main app
function showMainApp() {
    document.getElementById('loginForm').classList.add('hidden');
    document.getElementById('mainApp').classList.remove('hidden');
    updateAuthStatus();
}

// Update auth status
function updateAuthStatus() {
    const statusEl = document.getElementById('authStatus');
    const statusText = document.getElementById('statusText');
    const logoutBtn = document.getElementById('logoutBtn');
    
    if (jwtToken) {
        statusEl.className = 'auth-status logged-in';
        statusText.textContent = `✓ Authenticated (${apiBaseUrl})`;
        logoutBtn.classList.remove('hidden');
    } else {
        statusEl.className = 'auth-status logged-out';
        statusText.textContent = 'Not Authenticated';
        logoutBtn.classList.add('hidden');
    }
}

// Load endpoints into UI
function loadEndpoints() {
    const panel = document.getElementById('endpointsPanel');
    panel.innerHTML = '';
    
    Object.keys(endpoints).forEach(groupName => {
        const groupDiv = document.createElement('div');
        groupDiv.className = 'endpoint-group';
        
        const groupTitle = document.createElement('h3');
        groupTitle.textContent = groupName;
        groupDiv.appendChild(groupTitle);
        
        endpoints[groupName].forEach((endpoint, index) => {
            const endpointDiv = createEndpointUI(endpoint, `${groupName}-${index}`);
            groupDiv.appendChild(endpointDiv);
        });
        
        panel.appendChild(groupDiv);
    });
}

// Create endpoint UI
function createEndpointUI(endpoint, id) {
    const div = document.createElement('div');
    div.className = 'endpoint-item';
    
    const header = document.createElement('div');
    header.className = 'endpoint-header';
    
    const methodBadge = document.createElement('span');
    methodBadge.className = `endpoint-method method-${endpoint.method}`;
    methodBadge.textContent = endpoint.method;
    
    const path = document.createElement('span');
    path.className = 'endpoint-path';
    path.textContent = endpoint.path;
    
    header.appendChild(methodBadge);
    header.appendChild(path);
    div.appendChild(header);
    
    const description = document.createElement('div');
    description.textContent = endpoint.description;
    description.style.fontSize = '0.85rem';
    description.style.color = '#6b7280';
    description.style.marginBottom = '0.5rem';
    div.appendChild(description);
    
    // Create inputs
    const inputsDiv = document.createElement('div');
    endpoint.inputs.forEach(input => {
        const inputGroup = document.createElement('div');
        inputGroup.className = 'input-group';
        
        const label = document.createElement('label');
        label.textContent = input.name;
        inputGroup.appendChild(label);
        
        let inputEl;
        if (input.type === 'checkbox') {
            inputEl = document.createElement('input');
            inputEl.type = 'checkbox';
            inputEl.id = `${id}-${input.name}`;
        } else {
            inputEl = document.createElement('input');
            inputEl.type = input.type;
            inputEl.id = `${id}-${input.name}`;
            inputEl.placeholder = input.placeholder;
        }
        
        inputGroup.appendChild(inputEl);
        inputsDiv.appendChild(inputGroup);
    });
    div.appendChild(inputsDiv);
    
    // Execute button
    const btn = document.createElement('button');
    btn.textContent = `Execute ${endpoint.method}`;
    btn.onclick = () => executeEndpoint(endpoint, id);
    div.appendChild(btn);
    
    return div;
}

// Execute endpoint
async function executeEndpoint(endpoint, id) {
    if (!jwtToken && !endpoint.path.includes('/auth/login')) {
        alert('Please login first');
        return;
    }
    
    // Collect input values
    const inputs = {};
    endpoint.inputs.forEach(input => {
        const el = document.getElementById(`${id}-${input.name}`);
        if (el) {
            if (input.type === 'checkbox') {
                inputs[input.name] = el.checked;
            } else if (input.type === 'file') {
                inputs[input.name] = el.files[0];
            } else {
                inputs[input.name] = el.value;
            }
        }
    });
    
    // Build URL
    let url = apiBaseUrl + endpoint.path;
    const pathParams = endpoint.path.match(/{([^}]+)}/g);
    if (pathParams) {
        pathParams.forEach(param => {
            const paramName = param.slice(1, -1);
            if (inputs[paramName]) {
                url = url.replace(param, inputs[paramName]);
                delete inputs[paramName];
            }
        });
    }
    
    // Add query params for GET requests
    if (endpoint.method === 'GET' && Object.keys(inputs).length > 0) {
        const queryParams = new URLSearchParams();
        Object.keys(inputs).forEach(key => {
            if (inputs[key]) queryParams.append(key, inputs[key]);
        });
        if (queryParams.toString()) {
            url += '?' + queryParams.toString();
        }
    }
    
    // Prepare request
    const options = {
        method: endpoint.method,
        headers: {}
    };
    
    if (jwtToken && !endpoint.path.includes('/auth/login')) {
        options.headers['Authorization'] = `Bearer ${jwtToken}`;
    }
    
    // Handle body
    if (['POST', 'PUT'].includes(endpoint.method)) {
        if (inputs.file) {
            // File upload
            const formData = new FormData();
            formData.append('file', inputs.file);
            delete inputs.file;
            Object.keys(inputs).forEach(key => {
                if (inputs[key]) formData.append(key, inputs[key]);
            });
            options.body = formData;
        } else {
            // JSON body
            options.headers['Content-Type'] = 'application/json';
            const bodyData = {};
            Object.keys(inputs).forEach(key => {
                if (inputs[key] !== '' && inputs[key] !== null) {
                    bodyData[key] = inputs[key];
                }
            });
            options.body = JSON.stringify(bodyData);
        }
    }
    
    logRequest(endpoint.method, url, options);
    
    try {
        const response = await fetch(url, options);
        
        // Handle download
        if (endpoint.path.includes('/download/')) {
            if (response.ok) {
                const blob = await response.blob();
                const downloadUrl = window.URL.createObjectURL(blob);
                const a = document.createElement('a');
                a.href = downloadUrl;
                a.download = 'downloaded-file';
                document.body.appendChild(a);
                a.click();
                a.remove();
                logResponse('File downloaded successfully', { status: response.status });
            } else {
                const error = await response.text();
                logResponse('Download failed', { status: response.status, error });
            }
            return;
        }
        
        const data = await response.json().catch(() => ({}));
        
        if (response.ok) {
            logResponse(`✓ ${response.status} ${response.statusText}`, data);
        } else {
            logResponse(`✗ ${response.status} ${response.statusText}`, data);
        }
        
        // Update token if login
        if (endpoint.path.includes('/auth/login') && data.access_token) {
            jwtToken = data.access_token;
            localStorage.setItem('jwtToken', data.access_token);
            updateAuthStatus();
        }
    } catch (error) {
        logResponse('Request failed', { error: error.message });
    }
}

// Logging functions
function logRequest(method, url, options) {
    const log = document.getElementById('requestLog');
    const timestamp = new Date().toLocaleTimeString();
    
    let logText = `[${timestamp}] ${method} ${url}\n`;
    
    if (options.headers) {
        logText += 'Headers:\n' + JSON.stringify(options.headers, null, 2) + '\n';
    }
    
    if (options.body && typeof options.body === 'string') {
        logText += 'Body:\n' + options.body + '\n';
    } else if (options.body instanceof FormData) {
        logText += 'Body: FormData (file upload)\n';
    }
    
    logText += '\n' + '='.repeat(50) + '\n\n';
    
    log.textContent = logText + log.textContent;
}

function logResponse(title, data) {
    const log = document.getElementById('responseLog');
    const timestamp = new Date().toLocaleTimeString();
    
    let logText = `[${timestamp}] ${title}\n`;
    logText += JSON.stringify(data, null, 2) + '\n';
    logText += '\n' + '='.repeat(50) + '\n\n';
    
    log.textContent = logText + log.textContent;
}

function clearRequestLog() {
    document.getElementById('requestLog').textContent = 'Waiting for requests...';
}

function clearResponseLog() {
    document.getElementById('responseLog').textContent = 'Waiting for responses...';
}

// Initialize on load
window.addEventListener('DOMContentLoaded', initApp);
