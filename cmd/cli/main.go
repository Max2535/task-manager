package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"text/tabwriter"
	"time"

	"task-manager/internal/adapters/repository"
	"task-manager/internal/core/domain"
	"task-manager/internal/core/ports"
	"task-manager/internal/core/services"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// Initialize in-memory repository and service
	repo := repository.NewMemoryTaskRepository()
	service := services.NewTaskService(repo)
	ctx := context.Background()

	command := os.Args[1]

	switch command {
	case "create":
		handleCreate(ctx, service)
	case "list":
		handleList(ctx, service)
	case "get":
		handleGet(ctx, service)
	case "update":
		handleUpdate(ctx, service)
	case "delete":
		handleDelete(ctx, service)
	case "status":
		handleStatus(ctx, service)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func handleCreate(ctx context.Context, service ports.TaskService) {
	if len(os.Args) < 3 {
		fmt.Println("Usage: cli create <title> [description] [priority]")
		os.Exit(1)
	}

	title := os.Args[2]
	description := ""
	priority := domain.PriorityMedium

	if len(os.Args) > 3 {
		description = os.Args[3]
	}
	if len(os.Args) > 4 {
		priority = domain.TaskPriority(os.Args[4])
	}

	task, err := service.CreateTask(ctx, title, description, priority, nil)
	if err != nil {
		log.Fatalf("Failed to create task: %v", err)
	}

	fmt.Printf("Task created successfully!\n")
	printTask(task)
}

func handleList(ctx context.Context, service ports.TaskService) {
	var tasks []*domain.Task
	var err error

	if len(os.Args) > 2 && os.Args[2] == "--status" && len(os.Args) > 3 {
		status := domain.TaskStatus(os.Args[3])
		tasks, err = service.ListTasksByStatus(ctx, status)
	} else if len(os.Args) > 2 && os.Args[2] == "--priority" && len(os.Args) > 3 {
		priority := domain.TaskPriority(os.Args[3])
		tasks, err = service.ListTasksByPriority(ctx, priority)
	} else {
		tasks, err = service.ListTasks(ctx)
	}

	if err != nil {
		log.Fatalf("Failed to list tasks: %v", err)
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return
	}

	printTaskTable(tasks)
}

func handleGet(ctx context.Context, service ports.TaskService) {
	if len(os.Args) < 3 {
		fmt.Println("Usage: cli get <task-id>")
		os.Exit(1)
	}

	id := os.Args[2]
	task, err := service.GetTask(ctx, id)
	if err != nil {
		log.Fatalf("Failed to get task: %v", err)
	}

	printTask(task)
}

func handleUpdate(ctx context.Context, service ports.TaskService) {
	if len(os.Args) < 4 {
		fmt.Println("Usage: cli update <task-id> <title> [description] [priority]")
		os.Exit(1)
	}

	id := os.Args[2]
	title := os.Args[3]
	description := ""
	priority := domain.PriorityMedium

	if len(os.Args) > 4 {
		description = os.Args[4]
	}
	if len(os.Args) > 5 {
		priority = domain.TaskPriority(os.Args[5])
	}

	task, err := service.UpdateTask(ctx, id, title, description, priority, nil)
	if err != nil {
		log.Fatalf("Failed to update task: %v", err)
	}

	fmt.Printf("Task updated successfully!\n")
	printTask(task)
}

func handleDelete(ctx context.Context, service ports.TaskService) {
	if len(os.Args) < 3 {
		fmt.Println("Usage: cli delete <task-id>")
		os.Exit(1)
	}

	id := os.Args[2]
	if err := service.DeleteTask(ctx, id); err != nil {
		log.Fatalf("Failed to delete task: %v", err)
	}

	fmt.Printf("Task deleted successfully!\n")
}

func handleStatus(ctx context.Context, service ports.TaskService) {
	if len(os.Args) < 4 {
		fmt.Println("Usage: cli status <task-id> <status>")
		fmt.Println("Available statuses: pending, in_progress, completed, cancelled")
		os.Exit(1)
	}

	id := os.Args[2]
	status := domain.TaskStatus(os.Args[3])

	task, err := service.UpdateTaskStatus(ctx, id, status)
	if err != nil {
		log.Fatalf("Failed to update task status: %v", err)
	}

	fmt.Printf("Task status updated successfully!\n")
	printTask(task)
}

func printTask(task *domain.Task) {
	fmt.Printf("\nID:          %s\n", task.ID)
	fmt.Printf("Title:       %s\n", task.Title)
	fmt.Printf("Description: %s\n", task.Description)
	fmt.Printf("Status:      %s\n", task.Status)
	fmt.Printf("Priority:    %s\n", task.Priority)
	fmt.Printf("Created:     %s\n", task.CreatedAt.Format(time.RFC3339))
	fmt.Printf("Updated:     %s\n", task.UpdatedAt.Format(time.RFC3339))
	if task.DueDate != nil {
		fmt.Printf("Due Date:    %s\n", task.DueDate.Format(time.RFC3339))
	}
	fmt.Println()
}

func printTaskTable(tasks []*domain.Task) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ID\tTitle\tStatus\tPriority\tCreated")
	fmt.Fprintln(w, "---\t-----\t------\t--------\t-------")

	for _, task := range tasks {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			task.ID[:8]+"...",
			truncate(task.Title, 30),
			task.Status,
			task.Priority,
			task.CreatedAt.Format("2006-01-02"),
		)
	}

	w.Flush()
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func printUsage() {
	fmt.Println("Task Manager CLI")
	fmt.Println("\nUsage:")
	fmt.Println("  cli create <title> [description] [priority]")
	fmt.Println("  cli list [--status <status>] [--priority <priority>]")
	fmt.Println("  cli get <task-id>")
	fmt.Println("  cli update <task-id> <title> [description] [priority]")
	fmt.Println("  cli status <task-id> <status>")
	fmt.Println("  cli delete <task-id>")
	fmt.Println("\nPriorities: low, medium, high")
	fmt.Println("Statuses: pending, in_progress, completed, cancelled")
}
