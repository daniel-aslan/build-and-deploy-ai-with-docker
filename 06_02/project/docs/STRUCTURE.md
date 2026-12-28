# IT Events Information Service - Project Structure

## Overview

This document describes the project structure following the standard Go project layout and clean architecture principles. The structure is designed to maintain clear separation of concerns, testability, and scalability.

## Directory Layout

```
.
├── cmd/
│   ├── api/
│   │   └── main.go                 # API server entry point
│   └── cli/
│       └── main.go                 # CLI tool entry point
│
├── internal/
│   ├── domain/
│   │   ├── event.go                # Event entity
│   │   ├── location.go             # Location entity
│   │   ├── filter.go               # Filter model
│   │   └── errors.go               # Domain-specific errors
│   │
│   ├── usecase/
│   │   ├── event_service.go        # Event business logic
│   │   ├── interfaces.go           # Repository interfaces
│   │   └── event_service_test.go   # Use case tests
│   │
│   ├── infrastructure/
│   │   ├── api/
│   │   │   ├── devevents_client.go     # dev.events API client
│   │   │   ├── http_client.go          # HTTP client wrapper
│   │   │   └── devevents_client_test.go
│   │   │
│   │   ├── cache/
│   │   │   ├── memory_cache.go         # In-memory cache implementation
│   │   │   └── memory_cache_test.go
│   │   │
│   │   └── config/
│   │       ├── config.go               # Configuration loader
│   │       └── config_test.go
│   │
│   ├── presentation/
│   │   ├── http/
│   │   │   ├── handler/
│   │   │   │   ├── event_handler.go      # Event HTTP handlers
│   │   │   │   ├── health_handler.go     # Health check handlers
│   │   │   │   ├── metrics_handler.go    # Metrics handlers
│   │   │   │   └── handler_test.go
│   │   │   │
│   │   │   ├── middleware/
│   │   │   │   ├── logging.go            # Logging middleware
│   │   │   │   ├── cors.go               # CORS middleware
│   │   │   │   ├── ratelimit.go          # Rate limiting middleware
│   │   │   │   ├── recovery.go           # Panic recovery middleware
│   │   │   │   └── middleware_test.go
│   │   │   │
│   │   │   ├── request/
│   │   │   │   ├── validator.go          # Request validation
│   │   │   │   └── filter_request.go     # Filter request DTOs
│   │   │   │
│   │   │   ├── response/
│   │   │   │   ├── event_response.go     # Event response DTOs
│   │   │   │   ├── error_response.go     # Error response DTOs
│   │   │   │   └── response.go           # Generic response helpers
│   │   │   │
│   │   │   └── router.go                 # HTTP router setup
│   │   │
│   │   └── cli/
│   │       ├── commands.go               # CLI commands
│   │       └── formatter.go              # Output formatting
│   │
│   └── pkg/
│       ├── logger/
│       │   └── logger.go                 # Structured logger wrapper
│       │
│       ├── retry/
│       │   └── retry.go                  # Retry logic utilities
│       │
│       └── validator/
│           └── validator.go              # Custom validators
│
├── pkg/                                  # Public libraries (if any)
│
├── api/
│   ├── openapi.yaml                      # OpenAPI/Swagger specification
│   └── postman_collection.json           # Postman collection
│
├── configs/
│   ├── config.yaml                       # Default configuration
│   ├── config.development.yaml           # Development config
│   └── config.production.yaml            # Production config
│
├── scripts/
│   ├── build.sh                          # Build script
│   ├── docker-build.sh                   # Docker build script
│   ├── test.sh                           # Test script
│   └── lint.sh                           # Linting script
│
├── deployments/
│   ├── docker/
│   │   ├── Dockerfile                    # Multi-stage Dockerfile
│   │   └── docker-compose.yaml           # Docker Compose file
│   │
│   └── kubernetes/
│       ├── deployment.yaml               # Kubernetes deployment
│       ├── service.yaml                  # Kubernetes service
│       ├── configmap.yaml                # ConfigMap
│       ├── secret.yaml                   # Secret template
│       └── ingress.yaml                  # Ingress configuration
│
├── docs/
│   ├── ARCHITECTURE.md                   # Architecture documentation
│   ├── architecture.mmd                  # Mermaid diagrams
│   ├── STRUCTURE.md                      # This file
│   ├── TECHSTACK.md                      # Technology stack
│   └── API.md                            # API documentation
│
├── test/
│   ├── integration/
│   │   └── api_test.go                   # Integration tests
│   │
│   ├── e2e/
│   │   └── e2e_test.go                   # End-to-end tests
│   │
│   └── fixtures/
│       └── events.json                   # Test data fixtures
│
├── .github/
│   └── workflows/
│       ├── ci.yaml                       # CI pipeline
│       └── cd.yaml                       # CD pipeline
│
├── go.mod                                # Go module definition
├── go.sum                                # Go module checksums
├── Makefile                              # Build automation
├── README.md                             # Project README
├── .gitignore                            # Git ignore rules
├── .dockerignore                         # Docker ignore rules
└── LICENSE                               # License file
```

## Layer Descriptions

### 1. `cmd/` - Application Entry Points

Contains the main applications for this project. Each subdirectory is a separate binary.

#### `cmd/api/`
- **Purpose:** HTTP API server
- **Responsibility:** Bootstrap the API server, wire dependencies, start HTTP listener
- **Key Files:**
  - `main.go`: Entry point, dependency injection, server startup

#### `cmd/cli/`
- **Purpose:** Command-line interface tool
- **Responsibility:** CLI commands for interacting with events
- **Key Files:**
  - `main.go`: CLI entry point, command parsing

### 2. `internal/` - Private Application Code

Contains private application and library code. This code is not intended to be imported by other applications.

#### `internal/domain/`
- **Purpose:** Core business entities and domain logic
- **Responsibility:** Define entities, value objects, and domain rules
- **No Dependencies:** Should not depend on any other internal packages
- **Key Concepts:**
  - Pure business logic
  - Framework-agnostic
  - Highly testable

**Files:**
- `event.go`: Event entity with validation methods
- `location.go`: Location value object
- `filter.go`: Filter criteria model
- `errors.go`: Domain-specific error types

#### `internal/usecase/`
- **Purpose:** Application business logic and orchestration
- **Responsibility:** Implement use cases, coordinate domain objects and repositories
- **Dependencies:** Only on `domain/` and interfaces

**Files:**
- `event_service.go`: Main service implementing business workflows
- `interfaces.go`: Repository and cache interfaces (ports)
- `event_service_test.go`: Use case unit tests

#### `internal/infrastructure/`
- **Purpose:** External service integration and technical implementations
- **Responsibility:** Implement repository interfaces, external API clients, cache

**Subdirectories:**

##### `infrastructure/api/`
- External API client implementations
- HTTP client wrappers
- API-specific error handling

##### `infrastructure/cache/`
- Cache implementations (in-memory, Redis, etc.)
- Cache strategy logic
- TTL management

##### `infrastructure/config/`
- Configuration loading from files/env
- Configuration validation
- Default values

#### `internal/presentation/`
- **Purpose:** User-facing interfaces (HTTP API, CLI)
- **Responsibility:** Handle requests, call use cases, format responses

##### `presentation/http/`
HTTP API implementation

**`handler/`**: HTTP request handlers
- Route handlers
- Request parsing
- Response formatting
- Error handling

**`middleware/`**: HTTP middleware
- Logging: Request/response logging with correlation IDs
- CORS: Cross-origin resource sharing
- Rate Limiting: Request rate limiting per IP
- Recovery: Panic recovery

**`request/`**: Request DTOs and validation
- Input validation
- Request binding
- Query parameter parsing

**`response/`**: Response DTOs and formatting
- Consistent response format
- Error responses
- Metadata inclusion

**`router.go`**: Route configuration
- Route definitions
- Middleware chain
- Handler registration

##### `presentation/cli/`
CLI implementation
- Command definitions
- Output formatting (table, JSON)
- Interactive prompts

#### `internal/pkg/`
- **Purpose:** Internal shared utilities
- **Responsibility:** Reusable utilities specific to this application

### 3. `pkg/` - Public Libraries

Public libraries that can be imported by external applications. Currently empty, but can include:
- Reusable utilities
- Client libraries
- Common models

**Note:** Use sparingly. Most code should be in `internal/`.

### 4. `api/` - API Specifications

API contract definitions and documentation.

**Files:**
- `openapi.yaml`: OpenAPI 3.0 specification
- `postman_collection.json`: Postman collection for testing

### 5. `configs/` - Configuration Files

Configuration files for different environments.

**Files:**
- `config.yaml`: Default/base configuration
- `config.development.yaml`: Development overrides
- `config.production.yaml`: Production overrides

### 6. `scripts/` - Build and Utility Scripts

Automation scripts for build, test, and deployment.

**Files:**
- `build.sh`: Compile the application
- `docker-build.sh`: Build Docker image
- `test.sh`: Run all tests
- `lint.sh`: Run linters

### 7. `deployments/` - Deployment Configurations

Container and orchestration configurations.

#### `deployments/docker/`
- `Dockerfile`: Multi-stage Docker build
- `docker-compose.yaml`: Local development setup

#### `deployments/kubernetes/`
- `deployment.yaml`: Kubernetes deployment
- `service.yaml`: Kubernetes service
- `configmap.yaml`: Configuration data
- `secret.yaml`: Secret template
- `ingress.yaml`: Ingress rules

### 8. `docs/` - Documentation

Project documentation files.

**Files:**
- `ARCHITECTURE.md`: Architecture decisions and design
- `architecture.mmd`: Mermaid diagrams
- `STRUCTURE.md`: Project structure (this file)
- `TECHSTACK.md`: Technology stack details
- `API.md`: API usage guide

### 9. `test/` - Additional Test Files

Extended testing beyond unit tests.

#### `test/integration/`
- Integration tests
- Tests with external dependencies
- Database/API integration tests

#### `test/e2e/`
- End-to-end tests
- Full workflow tests
- Acceptance tests

#### `test/fixtures/`
- Test data files
- Mock responses
- Sample configurations

### 10. `.github/` - GitHub Configuration

GitHub-specific configurations.

#### `.github/workflows/`
- `ci.yaml`: Continuous integration pipeline
- `cd.yaml`: Continuous deployment pipeline

## File Naming Conventions

### Go Files
- Use snake_case: `event_service.go`
- Test files: `*_test.go`
- Interface files: `interfaces.go` or `repository.go`

### Configuration Files
- Use lowercase with dots: `config.yaml`
- Environment-specific: `config.{env}.yaml`

### Scripts
- Use kebab-case: `docker-build.sh`
- Make executable: `chmod +x scripts/*.sh`

## Import Path Structure

```go
// Domain layer
import "github.com/yourorg/itevents/internal/domain"

// Use case layer
import "github.com/yourorg/itevents/internal/usecase"

// Infrastructure layer
import "github.com/yourorg/itevents/internal/infrastructure/api"
import "github.com/yourorg/itevents/internal/infrastructure/cache"

// Presentation layer
import "github.com/yourorg/itevents/internal/presentation/http/handler"
import "github.com/yourorg/itevents/internal/presentation/http/middleware"
```

## Dependency Flow

```
cmd/
  ↓
presentation/ (handlers, middleware)
  ↓
usecase/ (business logic)
  ↓
domain/ (entities, models)
  ↑
infrastructure/ (API clients, cache)
```

**Rules:**
1. **Domain** has NO dependencies on other layers
2. **Use Case** depends only on Domain
3. **Infrastructure** implements interfaces defined in Use Case
4. **Presentation** depends on Use Case and Domain
5. **cmd/** depends on all layers for wiring

## Testing Structure

### Unit Tests
- Located next to source files: `*_test.go`
- Test individual functions/methods
- Use mocks for dependencies

### Integration Tests
- Located in `test/integration/`
- Test multiple components together
- Use test containers or mock servers

### End-to-End Tests
- Located in `test/e2e/`
- Test complete workflows
- Use real or staging services

## Build Output

```
bin/
├── api                    # API server binary (Linux)
├── api.exe                # API server binary (Windows)
├── cli                    # CLI tool binary (Linux)
└── cli.exe                # CLI tool binary (Windows)
```

## Environment Variables

Configuration precedence (highest to lowest):
1. Environment variables
2. Environment-specific config file
3. Default config file
4. Hard-coded defaults

## Key Design Principles

### 1. Separation of Concerns
Each package has a single, well-defined responsibility.

### 2. Dependency Inversion
High-level modules (use cases) define interfaces; low-level modules (infrastructure) implement them.

### 3. Testability
All business logic is testable without external dependencies.

### 4. Framework Independence
Core business logic doesn't depend on frameworks.

### 5. Database/API Independence
Business logic doesn't know about external services.

## Getting Started

### Directory Creation
```bash
# Create all directories
mkdir -p cmd/{api,cli}
mkdir -p internal/{domain,usecase,infrastructure/{api,cache,config},presentation/{http/{handler,middleware,request,response},cli},pkg/{logger,retry,validator}}
mkdir -p pkg
mkdir -p api
mkdir -p configs
mkdir -p scripts
mkdir -p deployments/{docker,kubernetes}
mkdir -p docs
mkdir -p test/{integration,e2e,fixtures}
mkdir -p .github/workflows
```

### Initial Files
```bash
# Initialize Go module
go mod init github.com/yourorg/itevents

# Create main files
touch cmd/api/main.go
touch cmd/cli/main.go

# Create README
touch README.md
```

## References

- [Standard Go Project Layout](https://github.com/golang-standards/project-layout)
- [Clean Architecture in Go](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Effective Go](https://go.dev/doc/effective_go)
