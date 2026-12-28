# IT Events Information Service - Technology Stack

## Overview

This document outlines the technology stack, tools, frameworks, and libraries used in the IT Events Information Service. The stack is chosen to align with Go best practices, ensure maintainability, and facilitate containerization.

## Core Technology

### Go (Golang)

**Version:** 1.22 or higher

**Rationale:**
- **Performance:** Compiled language with excellent concurrency support
- **Simplicity:** Clean syntax, easy to learn and maintain
- **Standard Library:** Comprehensive standard library reduces external dependencies
- **Containerization:** Small binary sizes, ideal for containers
- **Concurrency:** Built-in goroutines and channels for concurrent operations
- **Static Typing:** Catch errors at compile time
- **Cross-Platform:** Compile for multiple OS/architectures

**Installation:**
```bash
# Using official installer
# Download from https://go.dev/dl/

# Using Homebrew (macOS)
brew install go

# Verify installation
go version  # Should be >= 1.22
```

## Web Framework & Routing

### chi (go-chi/chi)

**Version:** v5.0.11 or higher

**Repository:** https://github.com/go-chi/chi

**Purpose:** Lightweight, idiomatic HTTP router

**Rationale:**
- **Lightweight:** Minimal overhead, built on standard library
- **Idiomatic:** Pure Go, standard http.Handler interface
- **Flexible:** Composable middleware, sub-routers
- **Context-Aware:** Native context.Context support
- **No Hidden Magic:** Explicit routing, easy to debug

**Installation:**
```bash
go get -u github.com/go-chi/chi/v5
```

**Key Features Used:**
- Route groups and sub-routers
- URL parameters
- Middleware chaining
- Method-based routing

**Example:**
```go
import "github.com/go-chi/chi/v5"

r := chi.NewRouter()
r.Get("/api/v1/events", handler.GetEvents)
r.Get("/api/v1/events/{id}", handler.GetEventByID)
```

## HTTP Client

### Standard Library net/http

**Purpose:** HTTP client for external API calls

**Rationale:**
- **No Dependencies:** Part of Go standard library
- **Fully Featured:** Supports all HTTP features
- **Well Tested:** Battle-tested in production
- **Configurable:** Fine-grained control over timeouts, connections

**Configuration:**
```go
client := &http.Client{
    Timeout: 30 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}
```

## Logging

### slog (Standard Library)

**Version:** Go 1.21+ (standard library)

**Purpose:** Structured logging

**Rationale:**
- **Standard Library:** No external dependencies
- **Structured:** JSON/text output with key-value pairs
- **Performance:** Efficient allocation and formatting
- **Context-Aware:** Attach context to loggers
- **Levels:** Debug, Info, Warn, Error

**Usage:**
```go
import "log/slog"

logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
logger.Info("event fetched", 
    "event_id", eventID, 
    "country", country,
)
```

**Alternative (if needed):** 
- **zerolog**: https://github.com/rs/zerolog (faster, more features)
- **zap**: https://github.com/uber-go/zap (Uber's structured logger)

## Configuration Management

### Viper

**Version:** v1.18.0 or higher

**Repository:** https://github.com/spf13/viper

**Purpose:** Configuration management

**Rationale:**
- **Multiple Sources:** Env vars, files, flags, remote config
- **Multiple Formats:** YAML, JSON, TOML, HCL, envfile
- **Environment Overrides:** Easy env-based config
- **Default Values:** Fallback to defaults
- **Live Reload:** Watch config files for changes

**Installation:**
```bash
go get -u github.com/spf13/viper
```

**Usage:**
```go
import "github.com/spf13/viper"

viper.SetConfigName("config")
viper.SetConfigType("yaml")
viper.AddConfigPath("./configs")
viper.AutomaticEnv()
```

## Validation

### validator

**Version:** v10.18.0 or higher

**Repository:** https://github.com/go-playground/validator

**Purpose:** Struct and field validation

**Rationale:**
- **Tag-Based:** Use struct tags for validation rules
- **Comprehensive:** Wide range of built-in validators
- **Custom Validators:** Easy to add custom rules
- **Nested Validation:** Validate nested structs

**Installation:**
```bash
go get -u github.com/go-playground/validator/v10
```

**Usage:**
```go
type Filter struct {
    Country string   `validate:"omitempty,iso3166_1_alpha2"`
    Tags    []string `validate:"dive,min=2,max=50"`
    Limit   int      `validate:"min=1,max=100"`
}
```

## Testing

### Standard Library testing

**Purpose:** Unit testing

**Rationale:**
- **Built-in:** No external dependencies
- **Table-Driven Tests:** Idiomatic test patterns
- **Benchmarking:** Performance testing support
- **Coverage:** Built-in code coverage

### testify

**Version:** v1.9.0 or higher

**Repository:** https://github.com/stretchr/testify

**Purpose:** Test assertions and mocking

**Rationale:**
- **Readable Assertions:** More readable than plain comparisons
- **Mocking:** Mock interfaces easily
- **Suite Support:** Test suites with setup/teardown

**Installation:**
```bash
go get -u github.com/stretchr/testify
```

**Usage:**
```go
import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

func TestEventService(t *testing.T) {
    assert.Equal(t, expected, actual)
    assert.NoError(t, err)
}
```

### httptest (Standard Library)

**Purpose:** HTTP handler testing

**Usage:**
```go
import "net/http/httptest"

req := httptest.NewRequest("GET", "/api/v1/events", nil)
w := httptest.NewRecorder()
handler.ServeHTTP(w, req)
```

## Cache

### Custom In-Memory Cache

**Implementation:** Custom implementation using sync.Map or map with sync.RWMutex

**Rationale:**
- **No Dependencies:** Simple implementation
- **TTL Support:** Time-to-live expiration
- **Thread-Safe:** Concurrent access support
- **Lightweight:** Minimal memory footprint

**Alternative Options:**
- **go-cache**: https://github.com/patrickmn/go-cache
- **bigcache**: https://github.com/allegro/bigcache
- **Redis**: For distributed caching (future enhancement)

## HTTP Middleware

### chi middleware (built-in)

**Purpose:** Common HTTP middleware

**Included Middleware:**
- `middleware.Logger`: Request logging
- `middleware.Recoverer`: Panic recovery
- `middleware.Timeout`: Request timeout
- `middleware.RequestID`: Correlation IDs
- `middleware.RealIP`: Client IP extraction

### CORS (go-chi/cors)

**Version:** v1.2.1 or higher

**Repository:** https://github.com/go-chi/cors

**Purpose:** CORS support

**Installation:**
```bash
go get -u github.com/go-chi/cors
```

## API Documentation

### OpenAPI (Swagger) 3.0

**Tools:**
- **swag**: https://github.com/swaggo/swag
- **Manual YAML**: Write OpenAPI spec manually

**Purpose:** API documentation and specification

**File:** `api/openapi.yaml`

## Build Tools

### Make

**Purpose:** Build automation

**File:** `Makefile`

**Common Targets:**
```makefile
.PHONY: build test lint docker-build clean

build:
	go build -o bin/api cmd/api/main.go

test:
	go test -v -race -cover ./...

lint:
	golangci-lint run

docker-build:
	docker build -t itevents:latest -f deployments/docker/Dockerfile .
```

### golangci-lint

**Version:** v1.56.0 or higher

**Repository:** https://github.com/golangci/golangci-lint

**Purpose:** Fast, comprehensive Go linter

**Installation:**
```bash
# Using go install
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Using Homebrew
brew install golangci-lint
```

**Configuration:** `.golangci.yml`

## Containerization

### Docker

**Version:** 20.10 or higher

**Purpose:** Container runtime

**Multi-Stage Dockerfile:**
```dockerfile
# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api cmd/api/main.go

# Runtime stage
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/api .
EXPOSE 8080
CMD ["./api"]
```

### Docker Compose

**Version:** 3.8 or higher

**Purpose:** Local development environment

**File:** `deployments/docker/docker-compose.yaml`

## Orchestration

### Kubernetes

**Version:** 1.28 or higher

**Resources:**
- Deployment
- Service (ClusterIP)
- ConfigMap
- Secret
- Ingress
- HorizontalPodAutoscaler (optional)

### Helm (Optional)

**Version:** 3.13 or higher

**Purpose:** Kubernetes package manager

**Use Case:** If deploying to multiple environments

## CI/CD

### GitHub Actions

**Purpose:** Continuous integration and deployment

**Workflows:**
- `.github/workflows/ci.yaml`: Build, test, lint
- `.github/workflows/cd.yaml`: Deploy to production

**Alternative Options:**
- GitLab CI
- Jenkins
- CircleCI

## Monitoring & Observability

### Prometheus

**Integration:** Expose `/metrics` endpoint

**Library:** github.com/prometheus/client_golang

**Installation:**
```bash
go get -u github.com/prometheus/client_golang/prometheus
```

**Metrics:**
- Request count
- Request duration
- Cache hit rate
- External API latency
- Error rate

### OpenTelemetry (Optional)

**Purpose:** Distributed tracing

**Repository:** https://github.com/open-telemetry/opentelemetry-go

## Development Tools

### Air (Live Reload)

**Repository:** https://github.com/cosmtrek/air

**Purpose:** Hot reload for development

**Installation:**
```bash
go install github.com/cosmtrek/air@latest
```

**Usage:**
```bash
air
```

### godoc

**Purpose:** Documentation generation

**Installation:**
```bash
go install golang.org/x/tools/cmd/godoc@latest
```

**Usage:**
```bash
godoc -http=:6060
```

## IDE Recommendations

### Visual Studio Code

**Extensions:**
- Go (golang.go)
- Go Test Explorer
- Docker
- Kubernetes
- YAML

### GoLand

**Features:**
- Advanced code completion
- Refactoring tools
- Built-in testing
- Debugging

## Version Control

### Git

**Version:** 2.30 or higher

**Branch Strategy:** GitFlow or trunk-based development

**Commit Convention:** Conventional Commits

## Package Management

### Go Modules

**File:** `go.mod`, `go.sum`

**Commands:**
```bash
# Initialize module
go mod init github.com/yourorg/itevents

# Add dependency
go get -u github.com/package/name

# Tidy dependencies
go mod tidy

# Vendor dependencies
go mod vendor
```

## Security Tools

### gosec

**Repository:** https://github.com/securego/gosec

**Purpose:** Security checker for Go code

**Installation:**
```bash
go install github.com/securego/gosec/v2/cmd/gosec@latest
```

**Usage:**
```bash
gosec ./...
```

### Trivy

**Repository:** https://github.com/aquasecurity/trivy

**Purpose:** Container vulnerability scanner

**Installation:**
```bash
# Using Homebrew
brew install trivy
```

**Usage:**
```bash
trivy image itevents:latest
```

## Dependencies Summary

### Production Dependencies

```
github.com/go-chi/chi/v5              v5.0.11
github.com/go-chi/cors                v1.2.1
github.com/spf13/viper                v1.18.0
github.com/go-playground/validator/v10 v10.18.0
github.com/prometheus/client_golang   v1.18.0
```

### Development Dependencies

```
github.com/stretchr/testify           v1.9.0
github.com/golangci/golangci-lint     v1.56.0
github.com/cosmtrek/air               v1.49.0
```

## Environment Requirements

### Development
- Go 1.22+
- Docker 20.10+
- Make
- Git 2.30+

### Production
- Kubernetes 1.28+ (if using K8s)
- Docker 20.10+
- Load Balancer (Nginx, Traefik, or cloud provider)

## Performance Considerations

### Resource Requirements

**Development:**
- CPU: 2 cores
- Memory: 4GB RAM
- Disk: 10GB

**Production (per instance):**
- CPU: 200m-500m
- Memory: 256Mi-512Mi
- Disk: 1GB

### Optimization Techniques

1. **Connection Pooling:** Reuse HTTP connections
2. **Caching:** In-memory cache with TTL
3. **Goroutines:** Concurrent processing where appropriate
4. **Context Timeout:** Prevent long-running requests
5. **Efficient Serialization:** Use standard JSON with streaming

## Standards & Best Practices

### Code Style
- Follow [Effective Go](https://go.dev/doc/effective_go)
- Use `gofmt` for formatting
- Follow [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

### Documentation
- Package-level documentation
- Exported function documentation
- README.md with getting started guide

### Testing
- Minimum 80% code coverage
- Table-driven tests
- Integration tests for critical paths
- Mock external dependencies

## References

- [Go Official Documentation](https://go.dev/doc/)
- [Chi Router Documentation](https://go-chi.io/)
- [Go Best Practices](https://github.com/golang/go/wiki/CodeReviewComments)
- [Docker Best Practices](https://docs.docker.com/develop/dev-best-practices/)
- [Kubernetes Documentation](https://kubernetes.io/docs/)
