package http

import (
	"net/http"
	"task-manager/internal/core/ports"

	"github.com/gorilla/mux"
)

// NewRouter creates a new HTTP router with all routes configured
func NewRouter(service ports.TaskService) *mux.Router {
	handler := NewTaskHandler(service)
	router := mux.NewRouter()

	// Health check
	router.HandleFunc("/health", handler.HealthCheck).Methods(http.MethodGet)

	// API routes
	api := router.PathPrefix("/api/v1").Subrouter()

	// Task endpoints
	api.HandleFunc("/tasks", handler.CreateTask).Methods(http.MethodPost)
	api.HandleFunc("/tasks", handler.ListTasks).Methods(http.MethodGet)
	api.HandleFunc("/tasks/{id}", handler.GetTask).Methods(http.MethodGet)
	api.HandleFunc("/tasks/{id}", handler.UpdateTask).Methods(http.MethodPut)
	api.HandleFunc("/tasks/{id}", handler.DeleteTask).Methods(http.MethodDelete)
	api.HandleFunc("/tasks/{id}/status", handler.UpdateTaskStatus).Methods(http.MethodPatch)

	// Add middleware
	router.Use(loggingMiddleware)
	router.Use(corsMiddleware)

	return router
}

// loggingMiddleware logs incoming requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simple logging - could be enhanced with proper logger
		next.ServeHTTP(w, r)
	})
}

// corsMiddleware adds CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
