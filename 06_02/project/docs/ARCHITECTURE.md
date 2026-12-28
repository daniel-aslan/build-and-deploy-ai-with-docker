# IT Events Information Service - Architecture Design

## 1. Overview

The IT Events Information Service is a Go application that provides a comprehensive platform for discovering and filtering IT conferences and events. It integrates with the dev.events API to fetch conference data and provides an intuitive interface for users to search and filter events based on country and tags.

### 1.1 Purpose

This application serves as a centralized information hub for IT professionals seeking conferences, meetups, and tech events worldwide. It addresses the need for a streamlined, efficient way to discover relevant events in the tech community.

### 1.2 Scope

- Fetch conference data from dev.events API
- Support filtering by country and tags
- Display comprehensive event information
- Provide a clean, maintainable codebase following clean architecture principles
- Enable easy containerization and deployment

## 2. Architecture Decision Records (ADRs)

### ADR-001: Clean Architecture Adoption

**Status:** Accepted

**Context:** Need for maintainable, testable, and scalable codebase that can evolve with changing requirements.

**Decision:** Adopt clean architecture principles with clear separation of concerns:
- Domain layer (entities and business logic)
- Use case layer (application logic)
- Infrastructure layer (external dependencies)
- Presentation layer (HTTP handlers, CLI)

**Consequences:**
- **Positive:** High testability, independence from frameworks, flexibility in changing infrastructure
- **Negative:** Initial complexity, more files and interfaces

### ADR-002: HTTP Client for API Integration

**Status:** Accepted

**Context:** Need to fetch data from dev.events API reliably with proper error handling and timeout management.

**Decision:** Use Go's standard `net/http` client with custom configuration for timeouts, retries, and circuit breaker pattern.

**Consequences:**
- **Positive:** No external dependencies, full control over HTTP behavior, standard Go practices
- **Negative:** Need to implement retry and circuit breaker logic manually

### ADR-003: In-Memory Caching Strategy

**Status:** Accepted

**Context:** Reduce API calls to dev.events and improve response times for repeated queries.

**Decision:** Implement in-memory caching with TTL (Time To Live) for fetched conference data.

**Consequences:**
- **Positive:** Reduced API calls, faster response times, lower external dependency load
- **Negative:** Potential stale data, memory consumption, cache invalidation complexity

### ADR-004: REST API as Primary Interface

**Status:** Accepted

**Context:** Need for a flexible, widely-adopted interface that can be consumed by various clients.

**Decision:** Implement a RESTful HTTP API using Go's standard library and chi router for routing.

**Consequences:**
- **Positive:** Universal compatibility, ease of testing, standard HTTP practices
- **Negative:** Not suitable for real-time updates (WebSocket would be needed)

### ADR-005: Structured Logging

**Status:** Accepted

**Context:** Need for comprehensive logging for debugging, monitoring, and operational visibility.

**Decision:** Use structured logging with `slog` (Go 1.21+ standard library).

**Consequences:**
- **Positive:** Better log parsing, queryability, no external dependencies
- **Negative:** Requires Go 1.21 or higher

## 3. System Architecture

### 3.1 High-Level Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Client Layer                         │
│          (Browser, CLI, API Consumers)                  │
└────────────────────┬────────────────────────────────────┘
                     │
                     │ HTTP/REST
                     │
┌────────────────────▼────────────────────────────────────┐
│                 Presentation Layer                      │
│              (HTTP Handlers, Middleware)                │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│                  Use Case Layer                         │
│         (Business Logic, Orchestration)                 │
└────────────┬───────────────────────────┬────────────────┘
             │                           │
┌────────────▼──────────┐   ┌───────────▼───────────────┐
│    Domain Layer       │   │   Infrastructure Layer    │
│  (Entities, Models)   │   │  (External APIs, Cache)   │
└───────────────────────┘   └───────────┬───────────────┘
                                        │
                            ┌───────────▼───────────────┐
                            │    dev.events API         │
                            └───────────────────────────┘
```

### 3.2 Layer Responsibilities

#### 3.2.1 Domain Layer
- **Purpose:** Core business entities and rules
- **Components:**
  - Event/Conference entity
  - Tag entity
  - Location/Country entity
  - Business validation rules

#### 3.2.2 Use Case Layer
- **Purpose:** Application-specific business logic
- **Components:**
  - FetchEvents use case
  - SearchEvents use case
  - FilterEvents use case
  - Event repository interface

#### 3.2.3 Infrastructure Layer
- **Purpose:** External service integration and data persistence
- **Components:**
  - DevEvents API client
  - Cache implementation
  - HTTP client wrapper
  - Configuration management

#### 3.2.4 Presentation Layer
- **Purpose:** HTTP API and request/response handling
- **Components:**
  - REST API handlers
  - Request validators
  - Response formatters
  - Middleware (logging, CORS, error handling)

## 4. Component Design

### 4.1 Core Components

#### 4.1.1 Event Service
- Orchestrates event fetching and filtering
- Manages cache lifecycle
- Coordinates between API client and business logic

#### 4.1.2 DevEvents Client
- HTTP client for dev.events API
- Handles authentication (if required)
- Implements retry logic and error handling
- Respects rate limits

#### 4.1.3 Cache Manager
- In-memory storage with TTL
- Thread-safe operations
- Configurable expiration policies
- Optional persistence for graceful restarts

#### 4.1.4 Filter Engine
- Country-based filtering
- Tag-based filtering
- Combined filter support
- Efficient search algorithms

#### 4.1.5 HTTP Server
- REST API endpoints
- Health checks
- Metrics endpoints (Prometheus-compatible)
- Graceful shutdown

## 5. API Design

### 5.1 REST API Endpoints

#### GET /api/v1/events
Fetch all events with optional filters

**Query Parameters:**
- `country` (string, optional): Filter by country code (ISO 3166-1 alpha-2)
- `tags` (string, optional): Comma-separated list of tags
- `limit` (int, optional, default: 50): Number of results
- `offset` (int, optional, default: 0): Pagination offset

**Response:**
```json
{
  "data": [
    {
      "id": "event-123",
      "title": "KubeCon Europe 2026",
      "location": {
        "country": "DE",
        "city": "Berlin",
        "venue": "Berlin Convention Center"
      },
      "date": {
        "start": "2026-03-15T09:00:00Z",
        "end": "2026-03-18T18:00:00Z"
      },
      "description": "The Cloud Native Computing Foundation's flagship conference...",
      "tags": ["kubernetes", "cloud-native", "devops"],
      "link": "https://events.linuxfoundation.org/kubecon-cloudnativecon-europe/"
    }
  ],
  "meta": {
    "total": 150,
    "limit": 50,
    "offset": 0,
    "cached": true
  }
}
```

#### GET /api/v1/events/{id}
Fetch a specific event by ID

**Response:**
```json
{
  "data": {
    "id": "event-123",
    "title": "KubeCon Europe 2026",
    ...
  }
}
```

#### GET /api/v1/tags
List all available tags

**Response:**
```json
{
  "data": [
    "kubernetes",
    "cloud-native",
    "devops",
    "golang",
    "security"
  ]
}
```

#### GET /api/v1/countries
List all available countries with event counts

**Response:**
```json
{
  "data": [
    {
      "code": "US",
      "name": "United States",
      "count": 45
    },
    {
      "code": "DE",
      "name": "Germany",
      "count": 23
    }
  ]
}
```

#### GET /health
Health check endpoint

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2026-02-22T10:30:00Z",
  "services": {
    "api": "up",
    "cache": "up",
    "external_api": "up"
  }
}
```

#### GET /metrics
Prometheus-compatible metrics

### 5.2 Error Responses

Standard error format:
```json
{
  "error": {
    "code": "INVALID_PARAMETER",
    "message": "Invalid country code provided",
    "details": {
      "parameter": "country",
      "value": "XX"
    }
  }
}
```

## 6. Data Models

### 6.1 Domain Models

```go
// Event represents a conference or IT event
type Event struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Location    Location  `json:"location"`
    Date        DateRange `json:"date"`
    Description string    `json:"description"`
    Tags        []string  `json:"tags"`
    Link        string    `json:"link"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

// Location represents event location details
type Location struct {
    Country     string  `json:"country"`
    CountryCode string  `json:"country_code"`
    City        string  `json:"city"`
    Venue       string  `json:"venue"`
    Latitude    float64 `json:"latitude,omitempty"`
    Longitude   float64 `json:"longitude,omitempty"`
}

// DateRange represents event start and end dates
type DateRange struct {
    Start time.Time `json:"start"`
    End   time.Time `json:"end"`
}

// Filter represents search/filter criteria
type Filter struct {
    Country string   `json:"country,omitempty"`
    Tags    []string `json:"tags,omitempty"`
    Limit   int      `json:"limit"`
    Offset  int      `json:"offset"`
}
```

### 6.2 Repository Interfaces

```go
// EventRepository defines methods for event data access
type EventRepository interface {
    FetchAll(ctx context.Context) ([]Event, error)
    FetchByID(ctx context.Context, id string) (*Event, error)
    Search(ctx context.Context, filter Filter) ([]Event, error)
}

// Cache defines caching operations
type Cache interface {
    Get(key string) (interface{}, bool)
    Set(key string, value interface{}, ttl time.Duration)
    Delete(key string)
    Clear()
}
```

## 7. Non-Functional Requirements (NFRs)

### 7.1 Performance
- **Response Time:** API responses < 200ms (cached), < 2s (fresh fetch)
- **Throughput:** Support 100 concurrent requests
- **Cache Hit Rate:** Target 80% cache hit rate

### 7.2 Reliability
- **Availability:** 99.9% uptime
- **Error Rate:** < 0.1% error rate
- **Retry Strategy:** Exponential backoff with max 3 retries

### 7.3 Scalability
- **Horizontal Scaling:** Stateless design for easy horizontal scaling
- **Resource Usage:** Max 512MB memory per instance
- **Connection Pooling:** Reuse HTTP connections

### 7.4 Security
- **Input Validation:** Validate all user inputs
- **Rate Limiting:** 100 requests per minute per IP
- **HTTPS Only:** Force HTTPS in production
- **CORS:** Configurable CORS policies

### 7.5 Observability
- **Logging:** Structured logs with correlation IDs
- **Metrics:** Prometheus metrics (request count, latency, cache stats)
- **Tracing:** Support for distributed tracing (OpenTelemetry)
- **Health Checks:** Kubernetes-ready liveness and readiness probes

### 7.6 Maintainability
- **Code Coverage:** Minimum 80% test coverage
- **Documentation:** Inline code documentation and API docs
- **Code Style:** Follow Go best practices and standard formatting

## 8. External Dependencies

### 8.1 dev.events API
- **Endpoint:** https://dev.events/api/events
- **Rate Limits:** Unknown (implement defensive rate limiting)
- **Authentication:** Check API documentation
- **Data Format:** JSON

### 8.2 Third-Party Libraries
- **Router:** `github.com/go-chi/chi/v5` - Lightweight, idiomatic HTTP router
- **Validation:** Standard library + custom validators
- **Testing:** Standard library `testing` package + `testify` for assertions

## 9. Deployment Architecture

### 9.1 Container Strategy
- **Base Image:** `golang:1.22-alpine` for build, `alpine:3.19` for runtime
- **Multi-stage Build:** Reduce image size
- **Non-root User:** Run as non-privileged user
- **Health Checks:** Docker HEALTHCHECK directive

### 9.2 Environment Configuration
```
APP_PORT=8080
LOG_LEVEL=info
CACHE_TTL=3600
API_TIMEOUT=30s
DEV_EVENTS_API_URL=https://dev.events/api
RATE_LIMIT_PER_MINUTE=100
```

### 9.3 Kubernetes Deployment
- **Deployment:** 3 replicas for high availability
- **Service:** ClusterIP with ingress
- **ConfigMap:** Application configuration
- **Secrets:** API keys and sensitive data
- **Resource Limits:** 256Mi-512Mi memory, 200m-500m CPU

## 10. Testing Strategy

### 10.1 Unit Tests
- Domain logic testing
- Use case testing with mocked dependencies
- Utility function testing

### 10.2 Integration Tests
- API endpoint testing
- External API client testing with mock server
- Cache integration testing

### 10.3 End-to-End Tests
- Full workflow testing
- Docker container testing
- Performance testing

## 11. Future Enhancements

### 11.1 Phase 2 Features
- User authentication and favorites
- Email notifications for new events
- Calendar export (iCal format)
- Advanced search with full-text search

### 11.2 Phase 3 Features
- Real-time updates with WebSockets
- Event recommendations based on user preferences
- Social features (comments, ratings)
- Multi-language support

## 12. References

- [dev.events API Documentation](https://dev.events/api)
- [Go Clean Architecture](https://github.com/golang-standards/project-layout)
- [The Twelve-Factor App](https://12factor.net/)
- [Go Best Practices](https://go.dev/doc/effective_go)
