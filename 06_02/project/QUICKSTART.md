# Quick Start Guide

Get the IT Events Service up and running in 5 minutes!

## Prerequisites

- Go 1.22 or higher installed
- Internet connection

## Step 1: Install Go (if not already installed)

### macOS
```bash
brew install go
```

### Linux
```bash
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

### Verify Installation
```bash
go version
```

## Step 2: Setup Project

```bash
# Navigate to project directory
cd project

# Download dependencies
go mod download
go mod tidy

# Verify everything compiles
go build ./...
```

## Step 3: Run the Application

```bash
# Run directly
go run cmd/api/main.go
```

You should see output like:
```
{"time":"2026-02-22T10:30:00Z","level":"INFO","msg":"starting IT Events Service","port":8080,"log_level":"info"}
{"time":"2026-02-22T10:30:00Z","level":"INFO","msg":"cache initialized"}
{"time":"2026-02-22T10:30:00Z","level":"INFO","msg":"dev.events client initialized","url":"https://dev.events/api/events"}
{"time":"2026-02-22T10:30:00Z","level":"INFO","msg":"event service initialized"}
{"time":"2026-02-22T10:30:00Z","level":"INFO","msg":"server starting","address":"0.0.0.0:8080"}
```

## Step 4: Test the API

Open a new terminal and try these commands:

### Health Check
```bash
curl http://localhost:8080/health
```

### Get All Events
```bash
curl http://localhost:8080/api/v1/events
```

### Filter by Country
```bash
curl "http://localhost:8080/api/v1/events?country=US"
```

### Filter by Tags
```bash
curl "http://localhost:8080/api/v1/events?tags=kubernetes,golang"
```

### Get All Tags
```bash
curl http://localhost:8080/api/v1/tags
```

## Step 5: Explore

- **API Documentation**: See README.md for all endpoints
- **Architecture**: Read docs/ARCHITECTURE.md
- **Configuration**: Edit configs/config.yaml

## Alternative: Using Make

```bash
# Build the application
make build

# Run the binary
./bin/api
```

## Alternative: Using Docker

```bash
# Build Docker image
docker build -t itevents:latest .

# Run container
docker run -p 8080:8080 itevents:latest
```

## Alternative: Using Docker Compose

```bash
docker-compose up -d
```

## Common Issues

### Port 8080 Already in Use
```bash
export APP_SERVER_PORT=8081
go run cmd/api/main.go
```

### Go Not Found
Make sure Go is in your PATH:
```bash
export PATH=$PATH:/usr/local/go/bin
```

### Dependencies Download Failed
```bash
go clean -modcache
go mod download
```

## Next Steps

1. **Test Different Filters**: Try various country and tag combinations
2. **Review Code**: Explore the clean architecture structure
3. **Add Features**: Extend the service with your own features
4. **Deploy**: Build and deploy with Docker

## Complete API Reference

### Base URL
```
http://localhost:8080
```

### Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | /health | Health check |
| GET | /ready | Readiness probe |
| GET | /live | Liveness probe |
| GET | /api/v1/events | List all events |
| GET | /api/v1/events/{id} | Get event by ID |
| GET | /api/v1/tags | List all tags |
| GET | /api/v1/countries | List all countries |

### Query Parameters for /api/v1/events

| Parameter | Type | Description | Example |
|-----------|------|-------------|---------|
| country | string | Filter by country code (ISO 3166-1 alpha-2) | ?country=US |
| tags | string | Comma-separated tags | ?tags=golang,kubernetes |
| limit | int | Number of results (1-100, default: 50) | ?limit=10 |
| offset | int | Pagination offset (default: 0) | ?offset=20 |

## Examples

### Get events in Germany
```bash
curl "http://localhost:8080/api/v1/events?country=DE"
```

### Get Kubernetes events
```bash
curl "http://localhost:8080/api/v1/events?tags=kubernetes"
```

### Get first 10 events
```bash
curl "http://localhost:8080/api/v1/events?limit=10"
```

### Combined filters
```bash
curl "http://localhost:8080/api/v1/events?country=US&tags=golang,kubernetes&limit=5"
```

## Stopping the Application

Press `Ctrl+C` in the terminal where the application is running. The application will perform a graceful shutdown.

## Help

For more detailed information:
- **Setup Guide**: See SETUP.md
- **Full Documentation**: See README.md
- **Architecture**: See docs/ARCHITECTURE.md

Need help? Check the troubleshooting section in SETUP.md
