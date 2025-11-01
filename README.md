# Gorchestra

A modern Go backend service with PostgreSQL and Kafka, featuring hot-reload development with Air.

## Quick Start

### Prerequisites

- Go 1.24+
- Docker & Docker Compose
- Air: `go install github.com/cosmtrek/air@latest`

### Development Setup

1. **Start infrastructure services:**
   ```bash
   docker compose up -d
   ```

2. **Start backend with hot-reload:**
   ```bash
   cd backend && air
   ```

3. **Access the application:**
   - API: http://localhost:8080
   - Swagger Docs: http://localhost:8080/swagger/index.html
   - Health Check: http://localhost:8080/health

### Using Makefile

```bash
# From backend directory
make services      # Start PostgreSQL + Kafka
make dev          # Start backend with hot-reload
make dev-full     # Start everything together
```

## Architecture

- **Backend**: Go 1.24 with Gin framework
- **Database**: PostgreSQL with GORM
- **Message Broker**: Kafka (IBM Sarama client)
- **Development**: Air hot-reload
- **Infrastructure**: Docker Compose

## Project Structure

```
├── docker-compose.yml          # Infrastructure services
├── backend/                    # Go backend service
│   ├── main.go                # Entry point
│   ├── .air.toml              # Air configuration
│   ├── .env.development       # Environment variables
│   ├── internal/              # Internal packages
│   ├── pkg/                   # Shared packages
│   └── Makefile              # Development commands
└── examples/                   # Go concurrency examples
```

## Modern Stack

- **Go 1.24**: Latest language features
- **Gin**: Fast HTTP router
- **PostgreSQL**: Reliable database
- **Kafka**: Message streaming
- **Air**: Hot-reload development
- **Swagger**: API documentation
- **Modern Libraries**: resty, wire, lo, godotenv

## Development Workflow

1. Infrastructure runs in Docker containers
2. Backend runs locally with Air for instant hot-reload
3. Environment variables managed via `.env.development`
4. API documentation auto-generated with Swagger

For detailed documentation, see [backend/README.md](backend/README.md).