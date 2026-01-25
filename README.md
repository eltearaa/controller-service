# Controller Service

Central configuration management service.

## Prerequisites

- Go 1.21+
- PostgreSQL 14+
- [golang-migrate](https://github.com/golang-migrate/migrate)

## Quick Start

### Using Docker Compose

```bash
docker-compose up -d
make run server
```

### Manual Setup

1. Start PostgreSQL:
```bash
docker run --name postgres -e POSTGRES_PASSWORD=password -p 5432:5432 -d postgres:latest
```

2. Run migrations:
```bash
make run migration up
```

3. Start service:
```bash
make run server
```

## Project Structure

```
├── cmd/                     # Application entry points
├── docs/                    # API documentation (Swagger)
├── internal/
│   ├── delivery/            # Presentation layer
│   │   └── rest/            # REST API implementation
│   │       ├── handler/     # HTTP request handlers
│   │       ├── middleware/  # HTTP middlewares (auth, logging, etc)
│   │       └── route.go     # Route definitions
│   ├── domain/              # Business entities and interfaces
│   ├── infrastructure/      # External concerns
│   │   ├── config/          # Configuration management
│   │   ├── context/         # Context utilities
│   │   ├── database/        # Database connections
│   │   │   ├── migration/   # SQL migration files
│   │   │   └── postgres.go  # PostgreSQL setup
│   │   ├── errs/            # Error definitions
│   │   └── log/             # Logging utilities
│   ├── model/               # Data transfer objects
│   │   ├── request/         # API request models
│   │   └── response/        # API response models
│   ├── repository/          # Data access layer
│   └── usecase/             # Business logic
├── .env                     # Environment variables
├── .env.example             # Environment variables template
├── .gitignore               # Git ignore configuration
├── docker-compose.yml       # Docker services configuration
├── Dockerfile               # Container image definition
├── go.mod                   # Go dependencies
├── main.go                  # Application entry point
├── Makefile                 # Build and development commands
└── README.md
```

## Configuration

Copy `.env.example` to `.env`:

```env
SERVICE_ENV=local
SERVICE_NAME=controller-service
SERVICE_PORT=8080
SERVICE_LOG_LEVEL=0

DB_HOST=postgres
DB_PORT=5432
DB_NAME=controller-service
DB_USER=postgres
DB_PASSWORD=password
DB_SSL_MODE=disable
DB_MAX_IDLE_CONN=25
DB_MAX_OPEN_CONN=100
DB_CONN_MAX_IDLE_TIME=10m
DB_CONN_MAX_LIFE_TIME=30m

ADMIN_API_KEY=b18v6gv2vU01Lrsnbm6jwJVCJMCNAXtf
SERVICE_API_KEY=TxbZlOgA8gdoSj9C6gtZSmcAAiY2WyCg
```

## Development

Build:
```bash
go build -o bin/controller-service main.go
```

Format:
```bash
go fmt ./...
```

## API Endpoints

- `POST /api/v1/agents` - Register agent
- `POST /api/v1/config` - Create Configuration for Admin
- `GET /api/v1/config` - Get Configuration
