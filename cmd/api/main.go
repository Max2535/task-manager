package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"task-manager/internal/adapters/config"
	httpAdapter "task-manager/internal/adapters/http"
	"task-manager/internal/adapters/repository"
	"task-manager/internal/core/ports"
	"task-manager/internal/core/services"

	_ "github.com/lib/pq"
)

func main() {
	// Load configuration
	cfg := config.Load()

	log.Printf("Starting Task Manager API Server...")
	log.Printf("Database Type: %s", cfg.Database.Type)
	log.Printf("Server Address: %s", cfg.GetServerAddress())

	// Initialize repository based on configuration
	var taskRepo ports.TaskRepository
	var err error

	if cfg.Database.Type == "postgres" {
		taskRepo, err = initPostgresRepository(cfg)
		if err != nil {
			log.Fatalf("Failed to initialize PostgreSQL repository: %v", err)
		}
		log.Println("Using PostgreSQL repository")
	} else {
		taskRepo = repository.NewMemoryTaskRepository()
		log.Println("Using in-memory repository")
	}

	// Initialize service
	taskService := services.NewTaskService(taskRepo)

	// Initialize HTTP router
	router := httpAdapter.NewRouter(taskService)

	// Create HTTP server
	server := &http.Server{
		Addr:         cfg.GetServerAddress(),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server is running on http://%s", cfg.GetServerAddress())
		log.Println("API endpoints:")
		log.Println("  GET    /health")
		log.Println("  POST   /api/v1/tasks")
		log.Println("  GET    /api/v1/tasks")
		log.Println("  GET    /api/v1/tasks/{id}")
		log.Println("  PUT    /api/v1/tasks/{id}")
		log.Println("  PATCH  /api/v1/tasks/{id}/status")
		log.Println("  DELETE /api/v1/tasks/{id}")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	server.Close()
	log.Println("Server stopped")
}

// initPostgresRepository initializes a PostgreSQL repository
func initPostgresRepository(cfg *config.Config) (ports.TaskRepository, error) {
	connStr := cfg.GetDatabaseConnectionString()
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return repository.NewPostgresTaskRepository(db)
}
