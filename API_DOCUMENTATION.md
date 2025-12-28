# 🌐 TODO App REST API Documentation

## Base URL
```
http://localhost:8080
```

## API Overview
This REST API provides programmatic access to the TODO application. All responses are in JSON format with CORS enabled for cross-origin requests.

---

## 📋 Response Format

All API endpoints return a standard response structure:

```json
{
  "success": true,           // Boolean indicating success/failure
  "message": "...",           // Optional success/error message
  "data": {...},              // Response data (varies by endpoint)
  "error": "..."              // Error message (only when success is false)
}
```

---

## 🔌 API Endpoints

### 1. Health Check

**Check if API is running**

```http
GET /api/health
```

**Response Example:**
```json
{
  "success": true,
  "message": "API is healthy",
  "data": {
    "status": "ok",
    "timestamp": "2025-12-28T14:29:25+06:00",
    "version": "1.0.0"
  }
}
```

**Use Case:** Monitoring, load balancer health checks

---

### 2. Get All Todos

**Retrieve all todos**

```http
GET /api/todos
```

**Response Example:**
```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "title": "Learn Go basics",
      "completed": false,
      "created_at": "2025-12-28T14:29:09+06:00"
    },
    {
      "id": 2,
      "title": "Build a web application",
      "completed": true,
      "created_at": "2025-12-28T14:29:09+06:00"
    }
  ]
}
```

**cURL Example:**
```bash
curl http://localhost:8080/api/todos
```

---

### 3. Get Single Todo

**Retrieve a specific todo by ID**

```http
GET /api/todos/{id}
```

**Parameters:**
- `id` (path) - Todo ID (integer)

**Response Example:**
```json
{
  "success": true,
  "data": {
    "id": 1,
    "title": "Learn Go basics",
    "completed": false,
    "created_at": "2025-12-28T14:29:09+06:00"
  }
}
```

**cURL Example:**
```bash
curl http://localhost:8080/api/todos/1
```

**Error Response (404):**
```json
{
  "success": false,
  "error": "Todo not found"
}
```

---

### 4. Create Todo

**Create a new todo**

```http
POST /api/todos
Content-Type: application/json
```

**Request Body:**
```json
{
  "title": "Your todo title here"
}
```

**Response Example (201 Created):**
```json
{
  "success": true,
  "message": "Todo created successfully",
  "data": {
    "id": 4,
    "title": "Your todo title here",
    "completed": false,
    "created_at": "2025-12-28T14:30:00+06:00"
  }
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:8080/api/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn REST APIs"}'
```

**Validation:**
- Title cannot be empty
- Title is automatically trimmed

**Error Response (400):**
```json
{
  "success": false,
  "error": "Title cannot be empty"
}
```

---

### 5. Toggle Todo Status

**Mark todo as complete/incomplete**

```http
PUT /api/todos/{id}/toggle
```

**Parameters:**
- `id` (path) - Todo ID (integer)

**Response Example:**
```json
{
  "success": true,
  "message": "Todo toggled successfully",
  "data": {
    "id": 1,
    "title": "Learn Go basics",
    "completed": true,
    "created_at": "2025-12-28T14:29:09+06:00"
  }
}
```

**cURL Example:**
```bash
curl -X PUT http://localhost:8080/api/todos/1/toggle
```

**Note:** Also accepts `PATCH` method

---

### 6. Delete Todo

**Remove a todo**

```http
DELETE /api/todos/{id}
```

**Parameters:**
- `id` (path) - Todo ID (integer)

**Response Example:**
```json
{
  "success": true,
  "message": "Todo deleted successfully"
}
```

**cURL Example:**
```bash
curl -X DELETE http://localhost:8080/api/todos/1
```

**Error Response (404):**
```json
{
  "success": false,
  "error": "Todo not found"
}
```

---

### 7. Get Statistics

**Get todo statistics**

```http
GET /api/stats
```

**Response Example:**
```json
{
  "success": true,
  "data": {
    "total": 10,
    "completed": 3,
    "pending": 7
  }
}
```

**cURL Example:**
```bash
curl http://localhost:8080/api/stats
```

---

## 🔐 CORS Support

All API endpoints include CORS headers:
- `Access-Control-Allow-Origin: *`
- `Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS`
- `Access-Control-Allow-Headers: Content-Type`

This allows the API to be called from web applications on different domains.

---

## 📦 Integration Examples

### JavaScript (Fetch API)

```javascript
// Get all todos
fetch('http://localhost:8080/api/todos')
  .then(response => response.json())
  .then(data => {
    if (data.success) {
      console.log('Todos:', data.data);
    }
  });

// Create a new todo
fetch('http://localhost:8080/api/todos', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({ title: 'New Task' })
})
  .then(response => response.json())
  .then(data => {
    if (data.success) {
      console.log('Created:', data.data);
    }
  });

// Toggle todo status
fetch('http://localhost:8080/api/todos/1/toggle', {
  method: 'PUT'
})
  .then(response => response.json())
  .then(data => console.log('Toggled:', data));

// Delete todo
fetch('http://localhost:8080/api/todos/1', {
  method: 'DELETE'
})
  .then(response => response.json())
  .then(data => console.log('Deleted:', data));
```

### Python (requests library)

```python
import requests

BASE_URL = 'http://localhost:8080/api'

# Get all todos
response = requests.get(f'{BASE_URL}/todos')
todos = response.json()['data']
print(f'Found {len(todos)} todos')

# Create a new todo
new_todo = requests.post(
    f'{BASE_URL}/todos',
    json={'title': 'Learn Python integration'}
)
print('Created:', new_todo.json()['data'])

# Toggle todo
toggle = requests.put(f'{BASE_URL}/todos/1/toggle')
print('Toggled:', toggle.json()['data'])

# Delete todo
delete = requests.delete(f'{BASE_URL}/todos/1')
print('Deleted:', delete.json()['message'])

# Get statistics
stats = requests.get(f'{BASE_URL}/stats')
print('Stats:', stats.json()['data'])
```

### Go (net/http)

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

type Todo struct {
    ID        int    `json:"id"`
    Title     string `json:"title"`
    Completed bool   `json:"completed"`
}

type APIResponse struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data"`
}

func main() {
    // Get all todos
    resp, _ := http.Get("http://localhost:8080/api/todos")
    var result APIResponse
    json.NewDecoder(resp.Body).Decode(&result)
    fmt.Println("Todos:", result.Data)

    // Create a new todo
    body := map[string]string{"title": "Test from Go"}
    jsonData, _ := json.Marshal(body)
    resp, _ = http.Post(
        "http://localhost:8080/api/todos",
        "application/json",
        bytes.NewBuffer(jsonData),
    )
    json.NewDecoder(resp.Body).Decode(&result)
    fmt.Println("Created:", result.Data)
}
```

### Mobile App (React Native)

```javascript
// services/todoApi.js
const API_BASE = 'http://localhost:8080/api';

export const TodoAPI = {
  // Get all todos
  getAllTodos: async () => {
    const response = await fetch(`${API_BASE}/todos`);
    const data = await response.json();
    return data.data;
  },

  // Create todo
  createTodo: async (title) => {
    const response = await fetch(`${API_BASE}/todos`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ title })
    });
    const data = await response.json();
    return data.data;
  },

  // Toggle todo
  toggleTodo: async (id) => {
    const response = await fetch(`${API_BASE}/todos/${id}/toggle`, {
      method: 'PUT'
    });
    const data = await response.json();
    return data.data;
  },

  // Delete todo
  deleteTodo: async (id) => {
    await fetch(`${API_BASE}/todos/${id}`, {
      method: 'DELETE'
    });
  }
};
```

---

## 🧪 Testing the API

### Using cURL (Terminal)

```bash
# 1. Check health
curl http://localhost:8080/api/health

# 2. Get all todos
curl http://localhost:8080/api/todos

# 3. Create a todo
curl -X POST http://localhost:8080/api/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Test API"}'

# 4. Get single todo
curl http://localhost:8080/api/todos/1

# 5. Toggle todo
curl -X PUT http://localhost:8080/api/todos/1/toggle

# 6. Delete todo
curl -X DELETE http://localhost:8080/api/todos/1

# 7. Get statistics
curl http://localhost:8080/api/stats
```

### Using Postman

1. Create a new collection "TODO API"
2. Add requests for each endpoint
3. Set base URL variable: `{{base_url}}/api`
4. Test each endpoint with different scenarios

### Using HTTPie (Easier syntax)

```bash
# Get all todos
http GET localhost:8080/api/todos

# Create a todo
http POST localhost:8080/api/todos title="New Task"

# Toggle todo
http PUT localhost:8080/api/todos/1/toggle

# Delete todo
http DELETE localhost:8080/api/todos/1
```

---

## 📊 HTTP Status Codes

| Code | Meaning | When Used |
|------|---------|-----------|
| 200 | OK | Successful GET, PUT, DELETE |
| 201 | Created | Successful POST (new resource) |
| 400 | Bad Request | Invalid input/JSON |
| 404 | Not Found | Todo doesn't exist |
| 405 | Method Not Allowed | Wrong HTTP method |
| 500 | Internal Server Error | Server error |

---

## 🚀 Integration Use Cases

### 1. **Mobile Applications**
- iOS app using Swift/SwiftUI
- Android app using Kotlin/Jetpack Compose
- React Native cross-platform app

### 2. **Frontend Frameworks**
- React/Vue/Angular single-page apps
- Next.js/Nuxt.js applications
- Static sites with JavaScript

### 3. **Automation Tools**
- Zapier integrations
- IFTTT recipes
- Custom scripts

### 4. **Microservices**
- Other services calling this API
- Service mesh integration
- Event-driven architectures

### 5. **Desktop Applications**
- Electron apps
- Native desktop apps (C#, Java)

### 6. **CLI Tools**
- Command-line todo manager
- Bash/Python scripts

---

## 💡 Best Practices

1. **Error Handling**
   - Always check `success` field
   - Handle network errors gracefully
   - Show user-friendly messages

2. **Performance**
   - Cache responses when appropriate
   - Use pagination for large datasets (future feature)
   - Implement retry logic for failed requests

3. **Security** (for production)
   - Add authentication tokens
   - Rate limiting
   - Input validation
   - HTTPS only

4. **Monitoring**
   - Use `/api/health` for uptime checks
   - Log API responses
   - Track error rates
