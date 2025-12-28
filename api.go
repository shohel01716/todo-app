package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// APIResponse is a standard response structure for all API endpoints
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// TodoRequest represents the structure for creating/updating todos via API
type TodoRequest struct {
	Title string `json:"title"`
}

// TodoResponse represents a todo in API responses
type TodoResponse struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
	CreatedAt string `json:"created_at"`
}

// StatsResponse represents statistics in API responses
type StatsResponse struct {
	Total     int `json:"total"`
	Completed int `json:"completed"`
	Pending   int `json:"pending"`
}

// enableCORS adds CORS headers to allow cross-origin requests
// This allows your API to be called from web apps on different domains
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// sendJSON sends a JSON response to the client
func sendJSON(w http.ResponseWriter, statusCode int, response APIResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// convertTodoToResponse converts internal Todo struct to API response format
func convertTodoToResponse(todo Todo) TodoResponse {
	return TodoResponse{
		ID:        todo.ID,
		Title:     todo.Title,
		Completed: todo.Completed,
		CreatedAt: todo.CreatedAt.Format(time.RFC3339),
	}
}

// API Handler: GET /api/todos
// Returns all todos as JSON
func APIGetTodosHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	
	// Handle preflight OPTIONS request
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		sendJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Error:   "Method not allowed",
		})
		return
	}

	// Get all todos from store
	todos := store.GetAll()
	
	// Convert to response format
	todoResponses := make([]TodoResponse, len(todos))
	for i, todo := range todos {
		todoResponses[i] = convertTodoToResponse(todo)
	}

	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    todoResponses,
	})
}

// API Handler: POST /api/todos
// Creates a new todo from JSON body
func APICreateTodoHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Error:   "Method not allowed",
		})
		return
	}

	// Parse JSON request body
	var req TodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Invalid JSON format",
		})
		return
	}

	// Validate title
	title := strings.TrimSpace(req.Title)
	if title == "" {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Title cannot be empty",
		})
		return
	}

	// Create todo
	todo := store.Add(title)

	sendJSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: "Todo created successfully",
		Data:    convertTodoToResponse(todo),
	})
}

// API Handler: GET /api/todos/{id}
// Returns a single todo by ID
func APIGetTodoHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		sendJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Error:   "Method not allowed",
		})
		return
	}

	// Extract ID from URL
	path := strings.TrimPrefix(r.URL.Path, "/api/todos/")
	id, err := strconv.Atoi(path)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Invalid todo ID",
		})
		return
	}

	// Find todo
	todos := store.GetAll()
	for _, todo := range todos {
		if todo.ID == id {
			sendJSON(w, http.StatusOK, APIResponse{
				Success: true,
				Data:    convertTodoToResponse(todo),
			})
			return
		}
	}

	sendJSON(w, http.StatusNotFound, APIResponse{
		Success: false,
		Error:   "Todo not found",
	})
}

// API Handler: PUT /api/todos/{id}/toggle
// Toggles the completed status of a todo
func APIToggleTodoHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPut && r.Method != http.MethodPatch {
		sendJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Error:   "Method not allowed. Use PUT or PATCH",
		})
		return
	}

	// Extract ID from URL
	path := strings.TrimPrefix(r.URL.Path, "/api/todos/")
	path = strings.TrimSuffix(path, "/toggle")
	id, err := strconv.Atoi(path)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Invalid todo ID",
		})
		return
	}

	// Toggle todo
	if !store.Toggle(id) {
		sendJSON(w, http.StatusNotFound, APIResponse{
			Success: false,
			Error:   "Todo not found",
		})
		return
	}

	// Get updated todo
	todos := store.GetAll()
	for _, todo := range todos {
		if todo.ID == id {
			sendJSON(w, http.StatusOK, APIResponse{
				Success: true,
				Message: "Todo toggled successfully",
				Data:    convertTodoToResponse(todo),
			})
			return
		}
	}
}

// API Handler: DELETE /api/todos/{id}
// Deletes a todo by ID
func APIDeleteTodoHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodDelete {
		sendJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Error:   "Method not allowed",
		})
		return
	}

	// Extract ID from URL
	path := strings.TrimPrefix(r.URL.Path, "/api/todos/")
	id, err := strconv.Atoi(path)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Invalid todo ID",
		})
		return
	}

	// Delete todo
	if !store.Delete(id) {
		sendJSON(w, http.StatusNotFound, APIResponse{
			Success: false,
			Error:   "Todo not found",
		})
		return
	}

	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Todo deleted successfully",
	})
}

// API Handler: GET /api/stats
// Returns statistics about todos
func APIGetStatsHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		sendJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Error:   "Method not allowed",
		})
		return
	}

	total, completed, pending := store.GetStats()

	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: StatsResponse{
			Total:     total,
			Completed: completed,
			Pending:   pending,
		},
	})
}

// API Handler: GET /api/health
// Health check endpoint for monitoring
func APIHealthHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method != http.MethodGet {
		sendJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Error:   "Method not allowed",
		})
		return
	}

	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "API is healthy",
		Data: map[string]interface{}{
			"status":    "ok",
			"timestamp": time.Now().Format(time.RFC3339),
			"version":   "1.0.0",
		},
	})
}

// LoggingMiddleware logs all API requests
func LoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("API: %s %s", r.Method, r.URL.Path)
		next(w, r)
		log.Printf("API: %s %s completed in %v", r.Method, r.URL.Path, time.Since(start))
	}
}
