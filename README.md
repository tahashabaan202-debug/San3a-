# San3a Backend

This project follows Clean Architecture with Go and Gin.

## Structure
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



## Setup

1. Copy .env.example to .env and update values.
2. Start server: `go run cmd/api/main.go`
