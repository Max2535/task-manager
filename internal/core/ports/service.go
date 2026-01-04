package ports

import (
	"context"
	"task-manager/internal/core/domain"
	"time"
)

// TaskService defines the interface for task business logic
// This is a primary port (driving/inbound)
type TaskService interface {
	// CreateTask creates a new task
	CreateTask(ctx context.Context, title, description string, priority domain.TaskPriority, dueDate *time.Time) (*domain.Task, error)

	// GetTask retrieves a task by its ID
	GetTask(ctx context.Context, id string) (*domain.Task, error)

	// ListTasks retrieves all tasks
	ListTasks(ctx context.Context) ([]*domain.Task, error)

	// ListTasksByStatus retrieves tasks by status
	ListTasksByStatus(ctx context.Context, status domain.TaskStatus) ([]*domain.Task, error)

	// ListTasksByPriority retrieves tasks by priority
	ListTasksByPriority(ctx context.Context, priority domain.TaskPriority) ([]*domain.Task, error)

	// UpdateTask updates an existing task
	UpdateTask(ctx context.Context, id, title, description string, priority domain.TaskPriority, dueDate *time.Time) (*domain.Task, error)

	// UpdateTaskStatus updates the status of a task
	UpdateTaskStatus(ctx context.Context, id string, status domain.TaskStatus) (*domain.Task, error)

	// DeleteTask deletes a task
	DeleteTask(ctx context.Context, id string) error
}
