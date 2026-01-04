# Architecture Documentation

## Hexagonal Architecture (Ports & Adapters)

This project implements **Hexagonal Architecture**, also known as **Ports and Adapters Pattern**.

### Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                      External World                          │
│                                                               │
│  ┌──────────────┐              ┌─────────────────┐          │
│  │  HTTP Client │              │   PostgreSQL    │          │
│  │   (Browser)  │              │    Database     │          │
│  └──────┬───────┘              └────────┬────────┘          │
│         │                               │                    │
└─────────┼───────────────────────────────┼────────────────────┘
          │                               │
          │ Primary Port                  │ Secondary Port
          │ (Inbound)                     │ (Outbound)
          │                               │
┌─────────▼───────────────────────────────▼────────────────────┐
│                      ADAPTERS LAYER                          │
│  ┌─────────────────────────────────────────────────────┐    │
│  │           Primary Adapter (HTTP)                     │    │
│  │  ┌──────────────┐      ┌─────────────────┐         │    │
│  │  │   Handler    │──────│     Router      │         │    │
│  │  └──────────────┘      └─────────────────┘         │    │
│  └────────────────┬──────────────────────────────────────┘  │
│                   │                                          │
│                   │ Uses Service Interface                   │
│                   │                                          │
├───────────────────┼──────────────────────────────────────────┤
│                   │         CORE LAYER                       │
│                   │    (Business Logic)                      │
│  ┌────────────────▼────────────────────────────────┐        │
│  │              Ports (Interfaces)                  │        │
│  │  ┌─────────────────┐  ┌──────────────────────┐ │        │
│  │  │  TaskService    │  │  TaskRepository      │ │        │
│  │  │   Interface     │  │    Interface         │ │        │
│  │  └────────┬────────┘  └──────────▲───────────┘ │        │
│  └───────────┼───────────────────────┼─────────────┘        │
│              │                       │                       │
│  ┌───────────▼────────────┐  ┌───────────────────┐         │
│  │   Task Service Impl    │  │  Domain Models    │         │
│  │  (Business Logic)      │  │   - Task          │         │
│  │                        │  │   - TaskStatus    │         │
│  │  - CreateTask()        │  │   - TaskPriority  │         │
│  │  - UpdateTask()        │  │   - Validation    │         │
│  │  - DeleteTask()        │  └───────────────────┘         │
│  └────────────────────────┘                                 │
│                   │                                          │
├───────────────────┼──────────────────────────────────────────┤
│                   │ Uses Repository Interface                │
│                   │                                          │
│  ┌────────────────▼──────────────────────────────────┐      │
│  │      Secondary Adapters (Repository)              │      │
│  │  ┌─────────────────┐    ┌──────────────────┐     │      │
│  │  │  Memory Repo    │    │  PostgreSQL Repo │     │      │
│  │  │  (In-Memory)    │    │   (Database)     │     │      │
│  │  └─────────────────┘    └──────────────────┘     │      │
│  └───────────────────────────────────────────────────┘      │
│                                                              │
└──────────────────────────────────────────────────────────────┘
```

## Layer Responsibilities

### 1. Core Layer (Business Logic)

**Location**: `internal/core/`

#### Domain (`domain/`)
- Contains business entities and domain models
- Defines business rules and constraints
- No dependencies on external frameworks
- Example: [task.go](internal/core/domain/task.go)

**Key Domain Concepts**:
- `Task`: Main entity with title, description, status, priority
- `TaskStatus`: Enum for task states (pending, in_progress, completed, cancelled)
- `TaskPriority`: Enum for priorities (low, medium, high)
- Domain validation rules

#### Ports (`ports/`)
- Defines interfaces for external communication
- **Primary Ports** (Inbound): Services that drive the application
  - Example: [service.go](internal/core/ports/service.go) - `TaskService` interface
- **Secondary Ports** (Outbound): Repositories needed by the application
  - Example: [repository.go](internal/core/ports/repository.go) - `TaskRepository` interface

#### Services (`services/`)
- Implements business logic
- Uses domain models
- Depends only on port interfaces, not concrete implementations
- Example: [task_service.go](internal/core/services/task_service.go)

**Business Logic**:
- Task creation with validation
- Task updates and status transitions
- Task retrieval and filtering
- Task deletion

### 2. Adapters Layer (Infrastructure)

**Location**: `internal/adapters/`

#### Primary Adapters (HTTP)

**Location**: `internal/adapters/http/`

Handles incoming HTTP requests and routes them to the core:
- [handler.go](internal/adapters/http/handler.go): HTTP request handlers
- [router.go](internal/adapters/http/router.go): Route configuration and middleware

**Endpoints**:
- `POST /api/v1/tasks` - Create task
- `GET /api/v1/tasks` - List tasks
- `GET /api/v1/tasks/{id}` - Get task
- `PUT /api/v1/tasks/{id}` - Update task
- `PATCH /api/v1/tasks/{id}/status` - Update status
- `DELETE /api/v1/tasks/{id}` - Delete task

#### Secondary Adapters (Repository)

**Location**: `internal/adapters/repository/`

Implements data persistence:
- [memory.go](internal/adapters/repository/memory.go): In-memory implementation
- [postgres.go](internal/adapters/repository/postgres.go): PostgreSQL implementation

Both implement the same `TaskRepository` interface, making them interchangeable.

#### Configuration

**Location**: `internal/adapters/config/`

- [config.go](internal/adapters/config/config.go): Environment-based configuration
- Supports both in-memory and PostgreSQL backends

### 3. Application Entry Points

**Location**: `cmd/`

#### API Server (`cmd/api/`)
- [main.go](cmd/api/main.go): HTTP server entry point
- Wires up dependencies (Dependency Injection)
- Starts HTTP server

#### CLI (`cmd/cli/`)
- [main.go](cmd/cli/main.go): Command-line interface
- Provides task management via terminal

## Dependency Flow

```
External → Adapters → Ports → Core
                      ↑
                      └── Core never depends on Adapters
```

### Dependency Injection

The application uses **constructor-based dependency injection**:

```go
// Create repository (adapter)
repo := repository.NewMemoryTaskRepository()

// Inject repository into service (core)
service := services.NewTaskService(repo)

// Inject service into handler (adapter)
handler := httpAdapter.NewTaskHandler(service)
```

## Benefits of This Architecture

### 1. Testability
- Core logic can be tested without external dependencies
- Easy to mock interfaces
- Fast unit tests

### 2. Flexibility
- Easy to swap implementations (e.g., memory → PostgreSQL)
- Add new adapters without changing core logic
- Support multiple interfaces (HTTP, CLI, gRPC)

### 3. Maintainability
- Clear separation of concerns
- Business logic isolated from infrastructure
- Easy to understand and modify

### 4. Independence
- Core business logic independent of:
  - Frameworks
  - Databases
  - UI
  - External services

## Adding New Features

### Adding a New Adapter

1. Implement the port interface
2. Wire it up in the entry point
3. No changes needed in core logic

Example: Adding a gRPC adapter
```go
// Create new adapter
type GRPCHandler struct {
    service ports.TaskService
}

// It uses the same service interface!
```

### Adding New Business Logic

1. Add methods to service interface (`ports/service.go`)
2. Implement in service (`services/task_service.go`)
3. All adapters automatically support it

Example: Adding task assignment
```go
// In ports/service.go
AssignTask(ctx context.Context, taskID, userID string) error

// In services/task_service.go
func (s *taskService) AssignTask(ctx context.Context, taskID, userID string) error {
    // Business logic here
}
```

## Data Flow Example

**Creating a Task:**

1. HTTP Request → [HTTP Handler](internal/adapters/http/handler.go)
2. Handler calls → [Task Service](internal/core/services/task_service.go)
3. Service validates using → [Domain Model](internal/core/domain/task.go)
4. Service calls → [Repository Interface](internal/core/ports/repository.go)
5. Repository implementation ([Memory](internal/adapters/repository/memory.go) or [Postgres](internal/adapters/repository/postgres.go)) saves data
6. Response flows back through the layers

## Key Principles Applied

1. **Dependency Inversion**: Core depends on abstractions (interfaces), not concrete implementations
2. **Single Responsibility**: Each layer has one clear purpose
3. **Interface Segregation**: Small, focused interfaces
4. **Open/Closed**: Open for extension, closed for modification
5. **Separation of Concerns**: Business logic separated from infrastructure

## Testing Strategy

### Unit Tests
- Test domain logic in isolation
- Test service logic with mocked repositories
- Fast, no external dependencies

### Integration Tests
- Test adapters with real implementations
- Test HTTP endpoints with test server
- Test database operations with test database

### Example Test Structure
```
internal/
  core/
    domain/
      task_test.go          # Domain logic tests
    services/
      task_service_test.go  # Service tests (mocked repo)
  adapters/
    http/
      handler_test.go       # HTTP handler tests
    repository/
      memory_test.go        # Memory repo tests
      postgres_test.go      # Postgres repo tests
```
