package domain

import (
	"errors"
	"time"
)

// TaskStatus represents the status of a task
type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusInProgress TaskStatus = "in_progress"
	StatusCompleted  TaskStatus = "completed"
	StatusCancelled  TaskStatus = "cancelled"
)

// TaskPriority represents the priority level of a task
type TaskPriority string

const (
	PriorityLow    TaskPriority = "low"
	PriorityMedium TaskPriority = "medium"
	PriorityHigh   TaskPriority = "high"
)

// Task represents a task entity in the domain
type Task struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Status      TaskStatus   `json:"status"`
	Priority    TaskPriority `json:"priority"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	DueDate     *time.Time   `json:"due_date,omitempty"`
}

// Domain errors
var (
	ErrTaskNotFound      = errors.New("task not found")
	ErrInvalidTaskID     = errors.New("invalid task ID")
	ErrInvalidTaskTitle  = errors.New("task title cannot be empty")
	ErrInvalidTaskStatus = errors.New("invalid task status")
	ErrInvalidPriority   = errors.New("invalid task priority")
)

// NewTask creates a new task with validation
func NewTask(title, description string, priority TaskPriority, dueDate *time.Time) (*Task, error) {
	if title == "" {
		return nil, ErrInvalidTaskTitle
	}

	if !isValidPriority(priority) {
		return nil, ErrInvalidPriority
	}

	now := time.Now()
	return &Task{
		Title:       title,
		Description: description,
		Status:      StatusPending,
		Priority:    priority,
		CreatedAt:   now,
		UpdatedAt:   now,
		DueDate:     dueDate,
	}, nil
}

// UpdateStatus updates the task status with validation
func (t *Task) UpdateStatus(status TaskStatus) error {
	if !isValidStatus(status) {
		return ErrInvalidTaskStatus
	}
	t.Status = status
	t.UpdatedAt = time.Now()
	return nil
}

// Update updates task fields
func (t *Task) Update(title, description string, priority TaskPriority, dueDate *time.Time) error {
	if title == "" {
		return ErrInvalidTaskTitle
	}

	if !isValidPriority(priority) {
		return ErrInvalidPriority
	}

	t.Title = title
	t.Description = description
	t.Priority = priority
	t.DueDate = dueDate
	t.UpdatedAt = time.Now()
	return nil
}

// isValidStatus checks if the status is valid
func isValidStatus(status TaskStatus) bool {
	switch status {
	case StatusPending, StatusInProgress, StatusCompleted, StatusCancelled:
		return true
	}
	return false
}

// isValidPriority checks if the priority is valid
func isValidPriority(priority TaskPriority) bool {
	switch priority {
	case PriorityLow, PriorityMedium, PriorityHigh:
		return true
	}
	return false
}
