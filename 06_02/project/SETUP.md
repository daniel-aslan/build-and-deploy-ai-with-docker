# Setup Guide

This guide will help you set up and run the IT Events Information Service.

## Prerequisites

### 1. Install Go

This application requires Go 1.22 or higher.

#### macOS
```bash
# Using Homebrew
brew install go

# Or download from https://go.dev/dl/
```

#### Linux
```bash
# Download and install
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz

# Add to PATH (add to ~/.bashrc or ~/.zshrc)
export PATH=$PATH:/usr/local/go/bin
```

#### Windows
Download and install from https://go.dev/dl/

### 2. Verify Go Installation

```bash
go version
# Should output: go version go1.22.x ...
```

## Installation Steps

### 1. Navigate to Project Directory

```bash
cd project
```

### 2. Download Dependencies

```bash
go mod download
go mod tidy
```

This will:
- Download all required dependencies
- Update go.sum with checksums
- Clean up any unused dependencies

### 3. Verify Build

```bash
go build ./...
```

This will verify that all packages compile correctly without creating binaries.

## Running the Application

### Option 1: Run Directly (Development)

```bash
go run cmd/api/main.go
```

The server will start on http://localhost:8080

### Option 2: Build and Run

```bash
# Build the binary
make build
# or
go build -o bin/api cmd/api/main.go

# Run the binary
./bin/api
```

### Option 3: Use Makefile

```bash
# Run directly
make run

# Build and run
make build
./bin/api
```

## Testing the Application

### 1. Check Health Endpoint

```bash
curl http://localhost:8080/health
```

Expected output:
```json
{
  "status": "healthy",
  "timestamp": "2026-02-22T10:30:00Z",
  "services": {
    "api": "up",
    "cache": "up"
  }
}
```

### 2. Fetch All Events

```bash
curl http://localhost:8080/api/v1/events
```

### 3. Filter Events by Country

```bash
curl "http://localhost:8080/api/v1/events?country=US"
```

### 4. Filter Events by Tags

```bash
curl "http://localhost:8080/api/v1/events?tags=kubernetes,golang"
```

### 5. Get All Tags

```bash
curl http://localhost:8080/api/v1/tags
```

### 6. Get All Countries

```bash
curl http://localhost:8080/api/v1/countries
```

## Configuration

### Default Configuration

The application uses `configs/config.yaml` by default. You can modify this file or override settings with environment variables.

### Environment Variables

Override any configuration value using environment variables with the `APP_` prefix:

```bash
export APP_SERVER_PORT=8081
export APP_LOGGING_LEVEL=debug
export APP_API_DEV_EVENTS_URL="https://custom-api.example.com/events"
```

### Custom Config File

```bash
export APP_CONFIG_PATH=/path/to/custom/config.yaml
go run cmd/api/main.go
```

## Development

### Run Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage
```

### Format Code

```bash
make fmt
```

### Run Linter

```bash
# Install golangci-lint first
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linter
make lint
```

### Hot Reload (Optional)

For development with hot reload:

```bash
# Install air
go install github.com/cosmtrek/air@latest

# Run with hot reload
make dev
# or
air
```

## Docker Deployment

### Build Docker Image

```bash
make docker-build
# or
docker build -t itevents:latest .
```

### Run Docker Container

```bash
make docker-run
# or
docker run -p 8080:8080 itevents:latest
```

### Docker Compose (Optional)

Create a `docker-compose.yml`:

```yaml
version: '3.8'

services:
  api:
    build: .
    ports:
      - "8080:8080"
    environment:
      - APP_LOGGING_LEVEL=info
      - APP_SERVER_PORT=8080
    restart: unless-stopped
```

Run with:
```bash
docker-compose up -d
```

## Troubleshooting

### Issue: Port Already in Use

**Solution**: Change the port
```bash
export APP_SERVER_PORT=8081
go run cmd/api/main.go
```

### Issue: Cannot Download Dependencies

**Solution**: Ensure you have internet access and proper Go configuration
```bash
go env GOPROXY
# Should show: https://proxy.golang.org,direct

# If needed, set proxy
export GOPROXY=https://proxy.golang.org,direct
```

### Issue: Build Fails

**Solution**: Ensure Go version is 1.22+
```bash
go version
```

### Issue: API Returns Empty Results

**Solution**: The dev.events API might be down or unreachable. Check:
1. Internet connection
2. API URL in configuration
3. Firewall settings

You can test the external API directly:
```bash
curl https://dev.events/api/events
```

### Issue: Module Import Errors

**Solution**: Run go mod tidy
```bash
go mod tidy
go build ./...
```

## Project Structure

```
project/
├── cmd/api/main.go              # Application entry point
├── internal/
│   ├── domain/                  # Business entities
│   ├── usecase/                 # Business logic
│   ├── infrastructure/          # External services
│   │   ├── api/                 # API clients
│   │   ├── cache/               # Cache implementation
│   │   └── config/              # Configuration
│   ├── presentation/http/       # HTTP handlers
│   └── pkg/logger/              # Utilities
├── configs/config.yaml          # Configuration
├── go.mod                       # Go module definition
└── README.md                    # Documentation
```

## Next Steps

1. **Explore the API**: Try different filter combinations
2. **Review Architecture**: Read `docs/ARCHITECTURE.md`
3. **Write Tests**: Add tests for your use cases
4. **Customize**: Modify configuration for your needs
5. **Deploy**: Build Docker image and deploy to your platform

## Useful Commands

```bash
# Build
make build

# Run
make run

# Test
make test

# Clean
make clean

# Format
make fmt

# Lint
make lint

# All checks
make verify

# Help
make help
```

## Support

For issues and questions:
1. Check this setup guide
2. Review README.md
3. Check docs/ARCHITECTURE.md
4. Review error logs

## Additional Resources

- [Go Documentation](https://go.dev/doc/)
- [Chi Router](https://go-chi.io/)
- [Project Architecture](docs/ARCHITECTURE.md)
- [API Documentation](README.md#api-endpoints)
