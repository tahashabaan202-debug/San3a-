# San3a Backend

This project follows Clean Architecture with Go and Gin.

## 1.1-Structure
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
├── pkg/                 # reusable packages
│
├── .env
├── go.mod
└── README.md
```


## 1.2-Error && Logger Handler 
    * Implement centralized error handling and structured logging  middleware for HTTP requests.
    * Refactor router and main setup to integrate new logger and error handler.
    * Enhance codebase observability and maintainability with reusable middleware components.

## Setup

1. Copy .env.example to .env and update values.
2. Start server: `go run cmd/api/main.go`
