# Task Management Web Service

A production-ready RESTful API service built with Go for managing tasks with full CRUD operations, comprehensive validation, and Docker containerization.

## 🚀 Quick Start with Docker

The fastest way to get started is using Docker Compose, which includes both the application and PostgreSQL database:

```bash
# Clone the repository
git clone <repository-url>
cd TaskManagement

# Start all services
docker-compose up -d

# Check if services are running
docker-compose ps

# View logs
docker-compose logs -f app
```

Your application will be available at `http://localhost:8080` and the API at `http://localhost:8080/api/v1`

## 📋 Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Installation](#installation)
    - [Docker (Recommended)](#docker-recommended)
    - [Local Development](#local-development)
- [API Documentation](#api-documentation)
- [Configuration](#configuration)
- [Database Schema](#database-schema)
- [Error Handling](#error-handling)
- [Logging](#logging)
- [Development](#development)
- [Deployment](#deployment)
- [Troubleshooting](#troubleshooting)

## ✨ Features

### Core Functionality
- **Complete CRUD Operations**: Create, Read, Update, Delete tasks
- **Task Management**: Title, description, due date, and status tracking
- **Status Workflow**: Support for "to do", "in progress", and "done" statuses
- **Filtering & Pagination**: Advanced query capabilities
- **Validation**: Comprehensive input validation and error handling
- **Database**: PostgreSQL with GORM ORM and auto-migration
- **Logging**: Structured logging with request tracking
- **Containerization**: Docker and Docker Compose support

### Advanced Features
- **Request Tracking**: Unique transaction IDs for debugging
- **Graceful Shutdown**: Proper signal handling
- **Configuration Management**: Environment-based configuration
- **Error Handling**: Consistent error responses with support codes
- **Security**: Non-root container execution
- **Performance**: Optimized multi-stage Docker builds

## 🏗️ Architecture

The application follows a clean architecture pattern with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────────┐
│                    HTTP Layer                               │
├─────────────────────────────────────────────────────────────┤
│  Handlers (HTTP) → Services (Business Logic) → DAO (Data)  │
├─────────────────────────────────────────────────────────────┤
│                    Database Layer                           │
│                    (PostgreSQL + GORM)                      │
└─────────────────────────────────────────────────────────────┘
```

### Key Components

| Component | Purpose | Location |
|-----------|---------|----------|
| **Handlers** | HTTP request/response handling | `handler/` |
| **Services** | Business logic and validation | `services/` |
| **DAO** | Data access operations | `dao/` |
| **Models** | Data structures | `models/` |
| **Config** | Configuration management | `config/` |
| **Middleware** | Request preprocessing | `middlewares/` |
| **Logging** | Centralized logging | `logging/` |

## 🐳 Installation

### Docker (Recommended)

#### Prerequisites
- Docker
- Docker Compose

#### Quick Start
```bash
# 1. Clone the repository
git clone <repository-url>
cd TaskManagement

# 2. Start all services
docker-compose up -d

# 3. Verify services are running
docker-compose ps

# 4. Check application logs
docker-compose logs -f app
```

#### Manual Docker Build
```bash
# Build the image
docker build -t task-management .

# Run with PostgreSQL (you'll need to set up the database separately)
docker run -p 8080:8080 \
  -e DATABASE_URL="postgresql://user:password@host:5432/dbname" \
  task-management
```

#### Docker Compose Services

The `docker-compose.yml` includes:

- **app**: Your Go application (port 8080)
- **postgres**: PostgreSQL database (port 5432)
- **volumes**: Persistent database storage

### Local Development

#### Prerequisites
- Go 1.24 or higher
- PostgreSQL 15 or higher
- Git

#### Setup Steps
```bash
# 1. Clone the repository
git clone <repository-url>
cd TaskManagement

# 2. Install dependencies
go mod download

# 3. Set up PostgreSQL database
createdb taskmanagement

# 4. Configure environment
cp config.env.example config.env
# Edit config.env with your database credentials

# 5. Run the application
go run main.go
```

## 📚 API Documentation

### Base URL
```
http://localhost:8080/api/v1
```

### Authentication
Currently, the API doesn't require authentication. For production use, consider implementing JWT-based authentication.

### Endpoints Overview

| Method | Endpoint | Description | Status Codes |
|--------|----------|-------------|--------------|
| `POST` | `/tasks/` | Create new task | 201, 400, 500 |
| `GET` | `/tasks/{task_id}` | Get task by ID | 200, 404, 500 |
| `GET` | `/tasks` | List tasks with filtering | 200, 400, 500 |
| `PUT` | `/tasks/{task_id}` | Update task | 200, 400, 404, 500 |
| `DELETE` | `/tasks/{task_id}` | Delete task | 200, 404, 500 |

### Detailed API Reference

#### 1. Create Task
**POST** `/api/v1/tasks/`

Creates a new task with the provided details.

**Request Body:**
```json
{
  "title": "Complete project documentation",
  "description": "Write comprehensive documentation for the new feature",
  "due_date": 1708005600,
  "status": "to do"
}
```

**Field Requirements:**
- `title` (required): String, must be unique, max 255 characters
- `description` (optional): String, unlimited length
- `due_date` (required): Unix timestamp, must be in the future
- `status` (required): One of "to do", "in progress", "done"

**Success Response (201):**
```json
{
  "details": "Task created successfully"
}
```

#### 2. Get Task
**GET** `/api/v1/tasks/{task_id}`

Retrieves a specific task by its ID.

**Path Parameters:**
- `task_id` (required): Integer task ID

**Success Response (200):**
```json
{
  "id": 1,
  "title": "Complete project documentation",
  "description": "Write comprehensive documentation for the new feature",
  "due_date": 1708005600,
  "status": "to do",
  "created_at": 1705312200,
  "updated_at": 1705312200
}
```

#### 3. Update Task
**PUT** `/api/v1/tasks/{task_id}`

Updates an existing task. Only provided fields will be updated.

**Path Parameters:**
- `task_id` (required): Integer task ID

**Request Body:**
```json
{
  "title": "Updated project documentation",
  "status": "in progress"
}
```

**Success Response (200):**
```json
{
  "details": "Task updated successfully"
}
```

#### 4. Delete Task
**DELETE** `/api/v1/tasks/{task_id}`

Deletes a task from the system.

**Path Parameters:**
- `task_id` (required): Integer task ID

**Success Response (200):**
```json
{
  "details": "Task deleted successfully"
}
```

#### 5. List Tasks
**GET** `/api/v1/tasks`

Retrieves a list of tasks with optional filtering and pagination.

**Query Parameters:**
- `status` (optional): Filter by status ("to do", "in progress", "done")
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Number of tasks per page (default: 10)
- `created_at` (optional): Filter by creation date range
- `updated_at` (optional): Filter by update date range
- `due_date` (optional): Filter by due date range
- `title` (optional): Search by title
- `sort` (optional): Sort by field (created_at, title, updated_at, due_date)

**Examples:**
```bash
# Get all tasks
GET /api/v1/tasks

# Get tasks with status "to do"
GET /api/v1/tasks?status=to%20do

# Get tasks with pagination
GET /api/v1/tasks?page=2&page_size=5

# Get tasks with status and pagination
GET /api/v1/tasks?status=in%20progress&page=1&page_size=20

# Search tasks by title
GET /api/v1/tasks?title=documentation

# Sort tasks by due date
GET /api/v1/tasks?sort=due_date
```

**Success Response (200):**
```json
{
  "results": [
    {
      "id": 1,
      "title": "Complete project documentation",
      "description": "Write comprehensive documentation for the new feature",
      "due_date": 1708005600,
      "status": "to do",
      "created_at": 1705312200,
      "updated_at": 1705312200
    }
  ],
  "next": null,
  "previous": null,
  "page_size": 10,
  "total": 1
}
```

### Task Status Values

| Status | Description |
|--------|-------------|
| `"to do"` | Task is pending and not yet started |
| `"in progress"` | Task is currently being worked on |
| `"done"` | Task has been completed |

## ⚙️ Configuration

### Environment Variables

The application uses the following environment variables (configured in `config.env`):

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `DATABASE_URL` | PostgreSQL connection string | - | Yes |
| `SERVER_HOST` | Server host address | `0.0.0.0` | No |
| `SERVER_PORT` | Server port | `8080` | No |
| `LOG_LEVEL` | Logging level | `info` | No |

### Database Configuration

**Local Development:**
```
DATABASE_URL=postgresql://username:password@localhost:5432/taskmanagement?sslmode=disable
```

**Docker Compose:**
```
DATABASE_URL=postgresql://postgres:password@postgres:5432/taskmanagement?sslmode=disable
```

## 🗄️ Database Schema

The application automatically creates the following table structure using GORM:

```sql
CREATE TABLE tasks (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    due_date TIMESTAMP NOT NULL,
    status VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

-- Indexes for performance
CREATE UNIQUE INDEX idx_tasks_title ON tasks(title);
CREATE INDEX idx_tasks_status ON tasks(status);
CREATE INDEX idx_tasks_due_date ON tasks(due_date);
CREATE INDEX idx_tasks_created_at ON tasks(created_at);
```

## ❌ Error Handling

The API returns consistent error responses with the following structure:

```json
{
  "status_code": 400,
  "timestamp": 1705312200,
  "errors": {
    "server": {
      "title": "InvalidRequestDataError",
      "support_code": "001",
      "message": "Invalid Request data provided",
      "status_code": 400
    }
  },
  "txn_id": "request-id"
}
```

### Error Support Codes

| Code | Title | Description | HTTP Status |
|------|-------|-------------|-------------|
| `001` | InvalidRequestDataError | Invalid request data provided | 400 |
| `002` | TaskNotFoundError | Task not found | 404 |
| `003` | TaskAlreadyExistsError | Task with same title already exists | 409 |
| `004` | DatabaseError | Database operation failed | 500 |
| `005` | InvalidTaskStatusError | Invalid task status provided | 400 |
| `006` | InvalidDueDateError | Due date must be in the future | 400 |
| `007` | InvalidStatusChangeError | Invalid status transition | 400 |
| `008` | ParamsParsingError | Error parsing query parameters | 400 |

### Common HTTP Status Codes

| Status | Description |
|--------|-------------|
| `200` | Success (GET, PUT, DELETE) |
| `201` | Created (POST) |
| `400` | Bad Request |
| `404` | Not Found |
| `409` | Conflict |
| `500` | Internal Server Error |

## 📝 Logging

The application uses structured logging with the following features:

- **Request Tracking**: Each request gets a unique transaction ID
- **Structured Format**: JSON logging for easy parsing
- **Log Levels**: debug, info, warn, error
- **Request Metadata**: IP, method, path, status code, duration

### Log Format
```json
{
  "level": "info",
  "msg": "Request completed",
  "method": "POST",
  "path": "/api/v1/tasks/",
  "status": 201,
  "duration": "15.2ms",
  "txn_id": "req-12345",
  "time": "2024-01-15T09:30:00Z"
}
```

## 🛠️ Development

### Project Structure
```
TaskManagement/
├── apperrors/          # Error definitions and handling
├── builder/           # Query building utilities
├── config/            # Configuration management
├── constants/         # Application constants and enums
├── dao/              # Data Access Objects
├── db/               # Database connection and setup
├── handler/          # HTTP request handlers
├── logging/          # Logging utilities
├── middlewares/      # HTTP middlewares
├── models/           # Data models
├── server/           # Server setup and routing
├── services/         # Business logic layer
├── utils/            # Utility functions
├── main.go           # Application entry point
├── Dockerfile        # Docker configuration
├── docker-compose.yml # Docker Compose setup
├── .dockerignore     # Docker ignore file
├── go.mod            # Go module file
├── go.sum            # Go module checksums
├── config.env        # Environment configuration
└── README.md         # This file
```

### Running Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test ./services -v
```

### Building
```bash
# Build for current platform
go build -o task-management main.go

# Build for specific platform
GOOS=linux GOARCH=amd64 go build -o task-management main.go
```

### Code Quality
```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run

# Check for security issues
gosec ./...
```

## 🚀 Deployment

### Production Deployment

#### Using Docker Compose
```bash
# Production build
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

# With custom environment
DATABASE_URL=your-production-db-url docker-compose up -d
```

#### Using Docker
```bash
# Build production image
docker build -t task-management:latest .

# Run with production database
docker run -d \
  --name task-management \
  -p 8080:8080 \
  -e DATABASE_URL="your-production-db-url" \
  task-management:latest
```

#### Using Kubernetes
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: task-management
spec:
  replicas: 3
  selector:
    matchLabels:
      app: task-management
  template:
    metadata:
      labels:
        app: task-management
    spec:
      containers:
      - name: task-management
        image: task-management:latest
        ports:
        - containerPort: 8080
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: url
```

### Environment-Specific Configurations

#### Development
```bash
# Use local database
DATABASE_URL=postgresql://user:pass@localhost:5432/taskmanagement_dev
LOG_LEVEL=debug
```

#### Staging
```bash
# Use staging database
DATABASE_URL=postgresql://user:pass@staging-db:5432/taskmanagement_staging
LOG_LEVEL=info
```

#### Production
```bash
# Use production database
DATABASE_URL=postgresql://user:pass@prod-db:5432/taskmanagement_prod
LOG_LEVEL=warn
```

## 🔧 Troubleshooting

### Common Issues

#### 1. Database Connection Issues
```bash
# Check if PostgreSQL is running
docker-compose ps postgres

# Check database logs
docker-compose logs postgres

# Test database connection
docker-compose exec postgres psql -U postgres -d taskmanagement
```

#### 2. Application Won't Start
```bash
# Check application logs
docker-compose logs app

# Check if port is already in use
lsof -i :8080

# Restart services
docker-compose restart
```

#### 3. API Endpoints Not Responding
```bash
# Check if application is running
curl http://localhost:8080/api/v1/tasks

# Check Docker container status
docker-compose ps

# Check container logs
docker-compose logs -f app
```

#### 4. Database Migration Issues
```bash
# Check if tables exist
docker-compose exec postgres psql -U postgres -d taskmanagement -c "\dt"

# Reset database (WARNING: This will delete all data)
docker-compose down -v
docker-compose up -d
```

### Debug Commands

```bash
# Access application container
docker-compose exec app sh

# Access database container
docker-compose exec postgres psql -U postgres -d taskmanagement

# View real-time logs
docker-compose logs -f

# Check resource usage
docker stats

# Clean up everything
docker-compose down -v --remove-orphans
```

### Performance Monitoring

```bash
# Monitor container resources
docker stats

# Check application metrics
curl http://localhost:8080/health

# Monitor database performance
docker-compose exec postgres psql -U postgres -d taskmanagement -c "SELECT * FROM pg_stat_activity;"
```

## 🔮 Future Enhancements

### Planned Features
1. **Authentication & Authorization**: JWT-based authentication system
2. **API Documentation**: Swagger/OpenAPI integration
3. **Rate Limiting**: API rate limiting middleware
4. **Caching**: Redis integration for performance
5. **Monitoring**: Health checks and metrics endpoints
6. **Testing**: Comprehensive unit and integration tests
7. **Database Migrations**: Proper migration system
8. **Search**: Full-text search capabilities
9. **File Attachments**: Support for task attachments
10. **Notifications**: Email/SMS notifications

### Contributing
1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🤝 Support

For support and questions:
- Create an issue in the repository
- Check the troubleshooting section above
- Review the API documentation

---

**Happy Task Managing! 🎉** 