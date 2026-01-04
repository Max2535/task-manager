package services

import (
	"context"
	"task-manager/internal/core/domain"
	"task-manager/internal/core/ports"
	"time"

	"github.com/google/uuid"
)

// taskService implements the TaskService interface
type taskService struct {
	repo ports.TaskRepository
}

// NewTaskService creates a new task service
func NewTaskService(repo ports.TaskRepository) ports.TaskService {
	return &taskService{
		repo: repo,
	}
}

// CreateTask creates a new task
func (s *taskService) CreateTask(ctx context.Context, title, description string, priority domain.TaskPriority, dueDate *time.Time) (*domain.Task, error) {
	task, err := domain.NewTask(title, description, priority, dueDate)
	if err != nil {
		return nil, err
	}

	task.ID = uuid.New().String()

	if err := s.repo.Create(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

// GetTask retrieves a task by its ID
func (s *taskService) GetTask(ctx context.Context, id string) (*domain.Task, error) {
	if id == "" {
		return nil, domain.ErrInvalidTaskID
	}

	return s.repo.GetByID(ctx, id)
}

// ListTasks retrieves all tasks
func (s *taskService) ListTasks(ctx context.Context) ([]*domain.Task, error) {
	return s.repo.GetAll(ctx)
}

// ListTasksByStatus retrieves tasks by status
func (s *taskService) ListTasksByStatus(ctx context.Context, status domain.TaskStatus) ([]*domain.Task, error) {
	return s.repo.GetByStatus(ctx, status)
}

// ListTasksByPriority retrieves tasks by priority
func (s *taskService) ListTasksByPriority(ctx context.Context, priority domain.TaskPriority) ([]*domain.Task, error) {
	return s.repo.GetByPriority(ctx, priority)
}

// UpdateTask updates an existing task
func (s *taskService) UpdateTask(ctx context.Context, id, title, description string, priority domain.TaskPriority, dueDate *time.Time) (*domain.Task, error) {
	if id == "" {
		return nil, domain.ErrInvalidTaskID
	}

	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := task.Update(title, description, priority, dueDate); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

// UpdateTaskStatus updates the status of a task
func (s *taskService) UpdateTaskStatus(ctx context.Context, id string, status domain.TaskStatus) (*domain.Task, error) {
	if id == "" {
		return nil, domain.ErrInvalidTaskID
	}

	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := task.UpdateStatus(status); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

// DeleteTask deletes a task
func (s *taskService) DeleteTask(ctx context.Context, id string) error {
	if id == "" {
		return domain.ErrInvalidTaskID
	}

	return s.repo.Delete(ctx, id)
}
