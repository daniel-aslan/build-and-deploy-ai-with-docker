# IT Events Information Service

A Go application that provides IT conference and event information by integrating with the dev.events API.

## Features

- Fetch IT conference data from dev.events API
- Filter events by country and tags
- In-memory caching with TTL
- RESTful API
- Clean architecture design
- Structured logging with slog
- Graceful shutdown
- Health check endpoints

## Architecture

The application follows clean architecture principles with clear separation of concerns:

- **Domain Layer**: Core business entities and rules
- **Use Case Layer**: Application-specific business logic
- **Infrastructure Layer**: External service integration (API client, cache, config)
- **Presentation Layer**: HTTP API handlers and middleware

For detailed architecture documentation, see [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Prerequisites

- Go 1.22 or higher
- Internet connection to access dev.events API

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd project
```

2. Install dependencies:
```bash
go mod download
```

## Configuration

Configuration can be provided via YAML file or environment variables.

### Configuration File

Edit `configs/config.yaml`:

```yaml
server:
  port: 8080
  host: "0.0.0.0"
  read_timeout: 10s
  write_timeout: 10s
  shutdown_timeout: 30s

api:
  dev_events_url: "https://dev.events/api/events"
  timeout: 30s
  max_retries: 3

cache:
  ttl: 1h

logging:
  level: "info"  # debug, info, warn, error
  format: "json" # json or text

security:
  rate_limit_per_minute: 100
  allowed_origins:
    - "*"
```

### Environment Variables

Environment variables override config file values. Prefix with `APP_`:

```bash
export APP_SERVER_PORT=8080
export APP_API_DEV_EVENTS_URL="https://dev.events/api/events"
export APP_LOGGING_LEVEL="debug"
```

## Running the Application

### Development Mode

```bash
go run cmd/api/main.go
```

### Build and Run

```bash
# Build
go build -o bin/api cmd/api/main.go

# Run
./bin/api
```

## API Endpoints

### Events

#### Get All Events
```
GET /api/v1/events
```

Query Parameters:
- `country` (optional): Filter by country code (ISO 3166-1 alpha-2, e.g., "US", "DE")
- `tags` (optional): Comma-separated list of tags
- `limit` (optional): Number of results (default: 50, max: 100)
- `offset` (optional): Pagination offset (default: 0)

Example:
```bash
curl "http://localhost:8080/api/v1/events?country=DE&tags=kubernetes,cloud-native&limit=10"
```

Response:
```json
{
  "data": [
    {
      "id": "event-123",
      "title": "KubeCon Europe 2026",
      "location": {
        "country": "Germany",
        "country_code": "DE",
        "city": "Berlin",
        "venue": "Berlin Convention Center"
      },
      "date": {
        "start": "2026-03-15T09:00:00Z",
        "end": "2026-03-18T18:00:00Z"
      },
      "description": "The Cloud Native Computing Foundation's flagship conference",
      "tags": ["kubernetes", "cloud-native", "devops"],
      "link": "https://events.linuxfoundation.org/kubecon-cloudnativecon-europe/"
    }
  ],
  "meta": {
    "total": 1,
    "limit": 10,
    "offset": 0,
    "cached": false
  }
}
```

#### Get Event by ID
```
GET /api/v1/events/{id}
```

Example:
```bash
curl "http://localhost:8080/api/v1/events/event-123"
```

#### Get All Tags
```
GET /api/v1/tags
```

Example:
```bash
curl "http://localhost:8080/api/v1/tags"
```

Response:
```json
{
  "data": ["kubernetes", "cloud-native", "devops", "golang", "security"]
}
```

#### Get All Countries
```
GET /api/v1/countries
```

Example:
```bash
curl "http://localhost:8080/api/v1/countries"
```

Response:
```json
{
  "data": [
    {
      "code": "US",
      "count": 45
    },
    {
      "code": "DE",
      "count": 23
    }
  ]
}
```

### Health Checks

#### Health Check
```
GET /health
```

#### Readiness Probe
```
GET /ready
```

#### Liveness Probe
```
GET /live
```

## Testing

### Run All Tests
```bash
go test ./...
```

### Run Tests with Coverage
```bash
go test -v -race -cover ./...
```

### Run Tests with Coverage Report
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Building for Production

### Build Binary
```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -o bin/api cmd/api/main.go
```

### Build Docker Image
```bash
docker build -t itevents:latest .
```

### Run Docker Container
```bash
docker run -p 8080:8080 itevents:latest
```

## Development

### Project Structure

```
.
├── cmd/
│   └── api/              # Application entry point
├── internal/
│   ├── domain/           # Domain entities and business rules
│   ├── usecase/          # Application business logic
│   ├── infrastructure/   # External integrations
│   │   ├── api/          # API clients
│   │   ├── cache/        # Cache implementation
│   │   └── config/       # Configuration management
│   ├── presentation/     # HTTP handlers and middleware
│   │   └── http/
│   └── pkg/              # Internal shared utilities
│       └── logger/       # Logging utilities
├── configs/              # Configuration files
└── docs/                 # Documentation
```

### Code Style

This project follows Go best practices:

- Use `gofmt` for formatting
- Follow [Effective Go](https://go.dev/doc/effective_go)
- Use meaningful variable names
- Write idiomatic Go code
- Document exported functions

### Linting

```bash
golangci-lint run
```

## Troubleshooting

### Port Already in Use

If port 8080 is already in use, change the port in config or via environment variable:

```bash
export APP_SERVER_PORT=8081
go run cmd/api/main.go
```

### Cannot Connect to dev.events API

Check your internet connection and verify the API URL is correct. You can also increase the timeout:

```bash
export APP_API_TIMEOUT=60s
```

### Cache Issues

Clear the cache by restarting the application. In-memory cache is cleared on restart.

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Support

For issues and questions, please create an issue in the repository.
