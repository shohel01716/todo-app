package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// PageData holds data that we pass to our HTML templates
type PageData struct {
	Todos     []Todo
	Total     int
	Completed int
	Pending   int
}

// HomeHandler handles the main page request
// It shows all todos and statistics
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow GET requests to the home page
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get all todos and statistics
	todos := store.GetAll()
	total, completed, pending := store.GetStats()

	// Prepare data to send to the template
	data := PageData{
		Todos:     todos,
		Total:     total,
		Completed: completed,
		Pending:   pending,
	}

	// Parse and execute the HTML template
	// template.Must panics if there's an error, which helps catch bugs early
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	
	// Execute the template with our data
	// If there's an error, log it
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// AddTodoHandler handles adding a new todo
// It accepts POST requests with form data
func AddTodoHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests for adding todos
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the form data from the request
	// This extracts data from the HTML form submission
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	// Get the "title" field from the form
	title := strings.TrimSpace(r.FormValue("title"))

	// Validate: don't add empty todos
	if title == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Add the todo to our store
	store.Add(title)

	// Redirect back to the home page
	// StatusSeeOther (303) tells the browser to use GET for the redirect
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ToggleTodoHandler handles marking a todo as complete/incomplete
// URL format: /toggle/{id}
func ToggleTodoHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract the ID from the URL path
	// For example, "/toggle/5" -> "5"
	path := strings.TrimPrefix(r.URL.Path, "/toggle/")
	
	// Convert the ID string to an integer
	id, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid todo ID", http.StatusBadRequest)
		return
	}

	// Toggle the todo
	if !store.Toggle(id) {
		http.Error(w, "Todo not found", http.StatusNotFound)
		return
	}

	// Redirect back to home page
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// DeleteTodoHandler handles deleting a todo
// URL format: /delete/{id}
func DeleteTodoHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract the ID from the URL path
	path := strings.TrimPrefix(r.URL.Path, "/delete/")
	
	// Convert to integer
	id, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid todo ID", http.StatusBadRequest)
		return
	}

	// Delete the todo
	if !store.Delete(id) {
		http.Error(w, "Todo not found", http.StatusNotFound)
		return
	}

	// Redirect back to home page
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// APITestPageHandler serves the API testing dashboard
func APITestPageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl := template.Must(template.ParseFiles("templates/api-test.html"))
	if err := tmpl.Execute(w, nil); err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
