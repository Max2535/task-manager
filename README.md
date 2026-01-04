# Task Management System

A clean architecture Task Management System built with Go, following Hexagonal Architecture (Ports & Adapters) principles.

## Architecture

This project follows **Hexagonal Architecture** with clear separation of concerns:

```
task-manager/
├── cmd/                    # Application entry points
│   ├── api/               # HTTP API server
│   └── cli/               # Command-line interface
├── internal/
│   ├── core/              # Business logic (independent of external dependencies)
│   │   ├── domain/        # Domain models and entities
│   │   ├── ports/         # Interfaces (contracts)
│   │   └── services/      # Business logic implementation
│   ├── adapters/          # External adapters (infrastructure)
│   │   ├── http/          # HTTP adapter (REST API)
│   │   ├── repository/    # Database adapters
│   │   └── config/        # Configuration
│   └── pkg/               # Shared utilities
```

## Features

- RESTful API for task management
- Command-line interface (CLI)
- Support for multiple storage backends:
  - In-memory storage (default)
  - PostgreSQL database
- Task operations: Create, Read, Update, Delete
- Task statuses: pending, in_progress, completed, cancelled
- Task priorities: low, medium, high
- Clean architecture with dependency injection

## Prerequisites

- Go 1.21 or higher
- PostgreSQL (optional, for database persistence)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd task-manager
```

2. Install dependencies:
```bash
go mod download
```

## Configuration

The application uses environment variables for configuration. Create a `.env` file or set these variables:

```bash
# Server Configuration
SERVER_HOST=0.0.0.0
SERVER_PORT=8080

# Database Configuration
DB_TYPE=memory          # Options: memory, postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=taskmanager
DB_SSLMODE=disable
```

## Running the Application

### API Server

Run with in-memory storage (default):
```bash
go run cmd/api/main.go
```

Run with PostgreSQL:
```bash
export DB_TYPE=postgres
go run cmd/api/main.go
```

The API server will start on `http://localhost:8080`

### CLI

```bash
# Build the CLI
go build -o task-cli cmd/cli/main.go

# Create a task
./task-cli create "Buy groceries" "Milk, eggs, bread" medium

# List all tasks
./task-cli list

# List tasks by status
./task-cli list --status pending

# Get a specific task
./task-cli get <task-id>

# Update a task
./task-cli update <task-id> "New title" "New description" high

# Update task status
./task-cli status <task-id> completed

# Delete a task
./task-cli delete <task-id>
```

## API Endpoints

### Health Check
- `GET /health` - Check API health

### Tasks
- `POST /api/v1/tasks` - Create a new task
- `GET /api/v1/tasks` - List all tasks
- `GET /api/v1/tasks?status=pending` - List tasks by status
- `GET /api/v1/tasks?priority=high` - List tasks by priority
- `GET /api/v1/tasks/{id}` - Get a specific task
- `PUT /api/v1/tasks/{id}` - Update a task
- `PATCH /api/v1/tasks/{id}/status` - Update task status
- `DELETE /api/v1/tasks/{id}` - Delete a task

### Example API Requests

Create a task:
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Complete project",
    "description": "Finish the task management system",
    "priority": "high"
  }'
```

List all tasks:
```bash
curl http://localhost:8080/api/v1/tasks
```

Update task status:
```bash
curl -X PATCH http://localhost:8080/api/v1/tasks/{id}/status \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'
```

## Project Structure Details

### Core Layer (Business Logic)
- **domain/**: Contains domain models and business rules
- **ports/**: Defines interfaces for external dependencies
- **services/**: Implements business logic using ports

### Adapters Layer (Infrastructure)
- **http/**: HTTP handlers and routing
- **repository/**: Database implementations (memory, PostgreSQL)
- **config/**: Configuration management

### Benefits of This Architecture
1. **Testability**: Business logic is independent of infrastructure
2. **Flexibility**: Easy to swap implementations (e.g., change database)
3. **Maintainability**: Clear separation of concerns
4. **Scalability**: Easy to add new features and adapters

## Testing

Run tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

## Building for Production

Build the API server:
```bash
go build -o task-api cmd/api/main.go
```

Build the CLI:
```bash
go build -o task-cli cmd/cli/main.go
```

## Database Setup (PostgreSQL)

Create the database:
```sql
CREATE DATABASE taskmanager;
```

The application will automatically create the required tables on startup.

## License

MIT License
