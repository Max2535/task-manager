# Quick Start Guide

## Running the Task Manager

### 1. Using In-Memory Storage (Fastest Way to Start)

Start the API server:
```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

### 2. Test the API

Create a task:
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My first task",
    "description": "Learn hexagonal architecture",
    "priority": "high"
  }'
```

Get all tasks:
```bash
curl http://localhost:8080/api/v1/tasks
```

### 3. Using the CLI

```bash
# Build the CLI
go build -o task-cli cmd/cli/main.go

# Create a task
./task-cli create "Buy groceries" "Milk, eggs, bread" medium

# List tasks
./task-cli list
```

### 4. Using Docker Compose (with PostgreSQL)

```bash
# Start both API and PostgreSQL
docker-compose up

# The API will be available at http://localhost:8080
```

### 5. Using PostgreSQL Locally

Set environment variables:
```bash
export DB_TYPE=postgres
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=taskmanager
```

Run the API:
```bash
go run cmd/api/main.go
```

## API Examples

### Create a Task
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Complete project documentation",
    "description": "Write README and API docs",
    "priority": "high"
  }'
```

### List All Tasks
```bash
curl http://localhost:8080/api/v1/tasks
```

### Filter by Status
```bash
curl http://localhost:8080/api/v1/tasks?status=pending
```

### Filter by Priority
```bash
curl http://localhost:8080/api/v1/tasks?priority=high
```

### Get a Specific Task
```bash
curl http://localhost:8080/api/v1/tasks/{task-id}
```

### Update a Task
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/{task-id} \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated title",
    "description": "Updated description",
    "priority": "medium"
  }'
```

### Update Task Status
```bash
curl -X PATCH http://localhost:8080/api/v1/tasks/{task-id}/status \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'
```

### Delete a Task
```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/{task-id}
```

## Available Values

### Task Status
- `pending`
- `in_progress`
- `completed`
- `cancelled`

### Task Priority
- `low`
- `medium`
- `high`

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| SERVER_HOST | 0.0.0.0 | Server host |
| SERVER_PORT | 8080 | Server port |
| DB_TYPE | memory | Database type (memory/postgres) |
| DB_HOST | localhost | PostgreSQL host |
| DB_PORT | 5432 | PostgreSQL port |
| DB_USER | postgres | PostgreSQL user |
| DB_PASSWORD | postgres | PostgreSQL password |
| DB_NAME | taskmanager | PostgreSQL database name |
| DB_SSLMODE | disable | PostgreSQL SSL mode |
