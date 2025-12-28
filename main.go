package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

// apiTodosRouter routes /api/todos endpoint (without ID)
func apiTodosRouter(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		APIGetTodosHandler(w, r)
	case http.MethodPost:
		APICreateTodoHandler(w, r)
	case http.MethodOptions:
		enableCORS(w)
		w.WriteHeader(http.StatusOK)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// apiTodoRouter routes /api/todos/{id} endpoints (with ID)
func apiTodoRouter(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/todos/")
	
	// Check if it's a toggle endpoint
	if strings.HasSuffix(path, "/toggle") {
		APIToggleTodoHandler(w, r)
		return
	}
	
	// Single todo operations
	switch r.Method {
	case http.MethodGet:
		APIGetTodoHandler(w, r)
	case http.MethodDelete:
		APIDeleteTodoHandler(w, r)
	case http.MethodOptions:
		enableCORS(w)
		w.WriteHeader(http.StatusOK)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// main is the entry point of our application
func main() {
	// Initialize our in-memory todo storage
	InitTodoStore()

	// Create a new HTTP multiplexer (router)
	// This handles routing different URLs to different handler functions
	mux := http.NewServeMux()

	// Register WEB routes (HTML pages)
	// "/" - shows the main page with all todos
	mux.HandleFunc("/", HomeHandler)
	
	// "/api-test" - interactive API testing dashboard
	mux.HandleFunc("/api-test", APITestPageHandler)
	
	// "/add" - handles adding a new todo
	mux.HandleFunc("/add", AddTodoHandler)
	
	// "/toggle/" - marks a todo as complete/incomplete
	mux.HandleFunc("/toggle/", ToggleTodoHandler)
	
	// "/delete/" - deletes a todo
	mux.HandleFunc("/delete/", DeleteTodoHandler)

	// Register REST API routes (JSON responses)
	// These endpoints can be used by mobile apps, other services, etc.
	mux.HandleFunc("/api/health", LoggingMiddleware(APIHealthHandler))           // GET - Health check
	mux.HandleFunc("/api/stats", LoggingMiddleware(APIGetStatsHandler))          // GET - Get statistics
	mux.HandleFunc("/api/todos", LoggingMiddleware(apiTodosRouter))              // GET, POST - List/Create todos
	mux.HandleFunc("/api/todos/", LoggingMiddleware(apiTodoRouter))              // GET, PUT, DELETE - Single todo operations

	// Serve static files (CSS, JS, images) from the "static" directory
	// This allows us to have a nice-looking web interface
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Start the HTTP server
	// ":8080" means the server will listen on port 8080 on all network interfaces
	port := ":8080"
	fmt.Printf("🚀 TODO App Server starting on http://localhost%s\n", port)
	fmt.Println("📝 Open your browser and visit http://localhost:8080")
	
	// ListenAndServe starts the server and blocks until an error occurs
	// If there's an error starting the server, log.Fatal will print it and exit
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
