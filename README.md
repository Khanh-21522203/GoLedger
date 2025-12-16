# Go Project Template with Bun ORM

A production-ready Go project template following Clean Architecture principles with Bun ORM and MySQL integration.

## Features

- **Clean Architecture**: Modular structure suitable for microservices
- **Bun ORM**: High-performance SQL builder with MySQL support
- **Database Migrations**: CLI-based migration system using Cobra
- **Repository Pattern**: Clean data access layer with interface-based design
- **Context Support**: All DB operations support context for proper timeout handling
- **Docker Integration**: MySQL 8 container setup with Docker Compose
- **Connection Pooling**: Optimized for high-throughput systems
- **Debug Mode**: SQL query logging in development

## Project Structure

```
GoLedger/
├── cmd/
│   ├── main.go                    # Application entry point
│   └── migrate/
│       └── root.go               # Migration CLI commands
├── config/
│   ├── config.go                 # Configuration struct
│   └── database.go               # Database connection setup
├── internal/
│   ├── models/
│   │   ├── user.go               # User model with relationships
│   │   └── order.go              # Order model
│   ├── repository/
│   │   ├── interfaces.go         # Repository interfaces
│   │   ├── user_repo.go          # User repository implementation
│   │   └── order_repo.go         # Order repository implementation
│   ├── service/
│   │   ├── interfaces.go         # Service interfaces
│   │   ├── user_service.go       # User service implementation
│   │   └── order_service.go      # Order service implementation
│   └── handler/
│       ├── handler.go            # HTTP handlers
│       └── routes.go             # Route definitions
├── migrations/
│   ├── migrations.go             # Migration collection
│   ├── 001_create_users_table.go # User table migration
│   ├── 002_create_orders_table.go # Order table migration
│   └── main.go                   # Migration CLI tool
├── docker-compose.yml            # MySQL container setup
├── .env.example                  # Environment variables template
├── Makefile                      # Build automation
└── README.md                     # This file
```

## Quick Start

### 1. Prerequisites

- Go 1.21 or higher
- MySQL 8.0 or Docker & Docker Compose

### 2. Setup Environment

```bash
# Copy environment file
cp .env.example .env

# Edit if needed
vim .env
```

### 3. Start MySQL with Docker

```bash
# Start MySQL container
make docker-up

# Or start all services including phpMyAdmin
make docker-up-all
```

### 4. Initialize Database

```bash
# Initialize migration tables
make db-init

# Run migrations
make db-up

# Check migration status
make db-status
```

### 5. Run the Application

```bash
# Download dependencies
make deps

# Run the application
make run

# Or run with migrations
make run-migrate
```

## API Endpoints

### Users
- `POST /api/users` - Create a new user
- `GET /api/users` - Get all users (with pagination)
- `GET /api/users/{id}` - Get user by ID
- `GET /api/users/{id}/orders` - Get user with their orders

### Orders
- `POST /api/orders` - Create a new order
- `GET /api/orders/{id}` - Get order by ID
- `GET /api/orders/user/{userId}` - Get orders by user ID

### Health Check
- `GET /health` - Service health check

## Migration Commands

```bash
# Create a new migration file
go run migrations/main.go create_go_migration add_new_table

# Run all pending migrations
go run migrations/main.go up

# Rollback last migration
go run migrations/main.go down

# Check migration status
go run migrations/main.go status

# Initialize migration system
go run migrations/main.go init
```

## Database Operations Examples

### Repository Pattern

```go
// Create a new user
user := &models.User{
    Email:     "user@example.com",
    FirstName: "John",
    LastName:  "Doe",
}
err := userRepo.Create(ctx, user)

// Find user with orders (eager loading)
user, err := userRepo.FindWithOrders(ctx, userID)

// Transaction example
err := userRepo.CreateWithOrder(ctx, user, order)
```

### Bun ORM Features Used

1. **Model Mapping**: Struct tags for table and column mapping
2. **Relationships**: One-to-Many and Many-to-One relationships
3. **Eager Loading**: Using `Relation()` to load related data
4. **Transactions**: `RunInTx` for atomic operations
5. **Migrations**: Auto-generated table creation with constraints
6. **Debugging**: SQL query logging in development mode

## Configuration

The application loads configuration from environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | localhost | MySQL host |
| `DB_PORT` | 3306 | MySQL port |
| `DB_USER` | gouser | MySQL username |
| `DB_PASSWORD` | password123 | MySQL password |
| `DB_NAME` | goproject | Database name |
| `SERVER_HOST` | 0.0.0.0 | Server bind address |
| `SERVER_PORT` | 8080 | Server port |
| `ENV` | development | Environment (development/staging/production) |
| `BUNDEBUG` | 1 (dev) | Enable SQL query logging |

## Development Workflow

```bash
# Complete development setup
make dev-setup

# Reset database
make dev-reset

# Run tests
make test

# Run tests with coverage
make test-coverage

# Format code
make fmt

# Run linter
make lint
```

## Production Deployment

1. Set `ENV=production` in your environment
2. Remove `BUNDEBUG` variable
3. Configure connection pool settings:
   ```bash
   DB_MAX_OPEN_CONNS=100
   DB_MAX_IDLE_CONNS=10
   DB_CONN_MAX_LIFETIME=1h
   ```
4. Run migrations:
   ```bash
   go run migrations/main.go up
   ```
5. Build and run the binary:
   ```bash
   make build
   ./bin/goproject
   ```

## License

This project is licensed under the MIT License.