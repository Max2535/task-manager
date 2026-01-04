package ports

import (
	"context"
	"task-manager/internal/core/domain"
)

// TaskRepository defines the interface for task data persistence
// This is a secondary port (driven/outbound)
type TaskRepository interface {
	// Create creates a new task
	Create(ctx context.Context, task *domain.Task) error

	// GetByID retrieves a task by its ID
	GetByID(ctx context.Context, id string) (*domain.Task, error)

	// GetAll retrieves all tasks
	GetAll(ctx context.Context) ([]*domain.Task, error)

	// GetByStatus retrieves tasks by status
	GetByStatus(ctx context.Context, status domain.TaskStatus) ([]*domain.Task, error)

	// Update updates an existing task
	Update(ctx context.Context, task *domain.Task) error

	// Delete deletes a task by its ID
	Delete(ctx context.Context, id string) error

	// GetByPriority retrieves tasks by priority
	GetByPriority(ctx context.Context, priority domain.TaskPriority) ([]*domain.Task, error)
}
