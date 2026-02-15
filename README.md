# San3a Backend

This project follows Clean Architecture with Go and Gin.

## 1. Project Foundation

### 1.1 Structure
```
san3a-backend/
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── config/
│   │   └── config.go
│   │
│   ├── domain/          # entities (pure business)
│   ├── usecase/         # business logic
│   ├── repository/      # interfaces
│   ├── infrastructure/  # db, redis, external services
│   └── delivery/        # http, grpc
│
├── pkg/                 # reusable packages (optional)
│
├── .env
├── go.mod
└── README.md
```

### 1.2 Error & Logger Handler
- Implement centralized error handling and structured logging middleware for HTTP requests.
- Refactor router and main setup to integrate new logger and error handler.
- Enhance codebase observability and maintainability with reusable middleware components.

## 2. User Management Feature

### 2.1 Connect Database and Migrate Data

- Configure your database connection settings in the `.env` file.
- Run database migrations to create the necessary tables (e.g., `users`).
- Ensure the application can connect to the database before starting the server.
#### migration is:
    A version-controlled change to your database schema.
    It allows you to:
   - Create tables
   - Modify columns
   - Add indexes
   - Add constraints
   - Rollback safely

**Example migration command:**
```sh
go run internal/infrastructure/database/migrate.go
migrate create -ext sql -dir fold_migration_path -seq name_table_migrate
```

## Setup

1. Copy `.env.example` to `.env` and update values.
2. Start server: `go run cmd/api/main.go`
