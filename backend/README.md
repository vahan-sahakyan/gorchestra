# Backend Service

A backend service built with Go, Gin, PostgreSQL, and Kafka.

## Features

- RESTful API with Gin framework
- PostgreSQL database with GORM
- Kafka message streaming
- Swagger/OpenAPI documentation
- Docker containerization support

## Prerequisites

- Go 1.24 or later
- Docker and Docker Compose
- Air (for hot-reload development): `go install github.com/cosmtrek/air@latest`
- Make (optional, for convenience commands)

## Quick Start

### Development Mode (Recommended)

1. **Install dependencies:**

   ```bash
   go mod tidy
   ```

2. **Start infrastructure services:**

   ```bash
   # From root directory
   docker compose up -d
   ```

3. **Start backend with hot-reload:**
   ```bash
   # From backend directory
   air
   ```

### Using Makefile (Easier)

```bash
# Start infrastructure services
make services

# Start backend with hot-reload (in another terminal)
make dev

# Or start everything together
make dev-full
```

## API Endpoints

- `GET /health` - Health check
- `POST /api/v1/messages` - Create a new message
- `GET /api/v1/messages` - Get all messages
- `GET /api/v1/messages/:id` - Get a specific message
- `GET /swagger/*` - Swagger documentation

## Environment Variables

| Variable        | Default          | Description              |
| --------------- | ---------------- | ------------------------ |
| `PORT`          | `8080`           | Server port              |
| `DB_HOST`       | `localhost`      | PostgreSQL host          |
| `DB_PORT`       | `5432`           | PostgreSQL port          |
| `DB_USER`       | `postgres`       | PostgreSQL username      |
| `DB_PASSWORD`   | `postgres`       | PostgreSQL password      |
| `DB_NAME`       | `gorchestra`     | Database name            |
| `DB_SSLMODE`    | `disable`        | SSL mode                 |
| `KAFKA_BROKERS` | `localhost:9092` | Kafka brokers            |
| `GIN_MODE`      | `debug`          | Gin mode (debug/release) |

## Development

### Development Workflow

The development setup uses:

- **Infrastructure Services**: PostgreSQL and Kafka in Docker containers
- **Backend Development**: Runs locally with Air for hot-reload

```bash
# Option 1: Manual
docker compose up -d              # Start infrastructure
cd backend && air                 # Start backend with hot-reload

# Option 2: Using Makefile
make services                     # Start infrastructure
make dev                         # Start backend (separate terminal)

# Option 3: All-in-one
make dev-full                    # Starts everything together
```

### Available Commands

Run `make help` to see all available commands:

- `make dev` - Start backend with Air hot-reload
- `make services` - Start infrastructure services (PostgreSQL + Kafka)
- `make services-stop` - Stop infrastructure services
- `make dev-full` - Start services + backend together
- `make swagger` - Generate API documentation
- `make test` - Run tests
- `make clean` - Clean build artifacts

### Technical Stack

- **Language**: Go 1.24
- **Web Framework**: Gin
- **Database**: PostgreSQL with GORM
- **Message Broker**: Kafka (IBM Sarama client)
- **Hot Reload**: Air
- **API Docs**: Swagger/OpenAPI
- **Containers**: Docker Compose

### Modern Libraries Used

- **HTTP Client**: `github.com/go-resty/resty/v2`
- **Dependency Injection**: `github.com/google/wire`
- **Functional Utils**: `github.com/samber/lo`
- **Environment**: `github.com/joho/godotenv`

### Architecture Overview

Simple single Docker Compose setup:

- `docker-compose.yml` - Infrastructure services (PostgreSQL + Kafka)
- Backend runs locally with Air for development hot-reload
- Environment variables loaded from `.env.development`

### Project Structure

```
backend/
├── main.go                 # Application entry point
├── go.mod                  # Go module file
├── docs/                   # Generated Swagger docs
├── internal/
│   ├── handlers/           # HTTP request handlers
│   └── models/             # Data models
├── pkg/
│   ├── database/           # Database connection and setup
│   └── kafka/              # Kafka producer/consumer
└── README.md               # This file
```

### Generate Swagger Documentation

```bash
swag init
```

### Build for Production

```bash
go build -o bin/backend main.go
```

## Docker Support

The backend is designed to work with the Docker Compose setup in the root directory, which includes:

- PostgreSQL database
- Kafka message broker

## API Documentation

Once the server is running, visit:

- Swagger UI: http://localhost:8080/swagger/index.html
- Health check: http://localhost:8080/health
