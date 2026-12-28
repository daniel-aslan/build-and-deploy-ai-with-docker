# IT Events Information Service - Start Here

Welcome! This is your complete Go application implementing an IT events information service.

## 🚀 Quick Start (5 minutes)

```bash
# 1. Ensure Go 1.22+ is installed
go version

# 2. Download dependencies
cd project
go mod download
go mod tidy

# 3. Run the application
go run cmd/api/main.go

# 4. Test in another terminal
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/events
```

**That's it!** Your service is running on http://localhost:8080

## 📖 Documentation Guide

### Getting Started
1. **[QUICKSTART.md](QUICKSTART.md)** ⚡ - Start here! 5-minute guide
2. **[SETUP.md](SETUP.md)** 🛠️ - Detailed setup instructions
3. **[CHECKLIST.md](CHECKLIST.md)** ✅ - Verification checklist

### Reference
4. **[README.md](README.md)** 📚 - Complete API documentation
5. **[docs/API_EXAMPLES.md](docs/API_EXAMPLES.md)** 🔍 - Request/response examples
6. **[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)** 🏗️ - Architecture design
7. **[docs/STRUCTURE.md](docs/STRUCTURE.md)** 📁 - Project structure
8. **[docs/TECHSTACK.md](docs/TECHSTACK.md)** 🔧 - Technology stack

### Implementation Details
9. **[IMPLEMENTATION_SUMMARY.md](IMPLEMENTATION_SUMMARY.md)** 📋 - What's implemented
10. **[FILES.md](FILES.md)** 📄 - Complete file listing

## 🎯 What You Have

### Complete Go Application
✅ Clean architecture with 4 layers (Domain, Use Case, Infrastructure, Presentation)
✅ RESTful API with 7 endpoints
✅ Filtering by country and tags
✅ In-memory caching with TTL
✅ Structured logging with slog
✅ Graceful shutdown
✅ Error handling with proper wrapping
✅ Docker support with multi-stage builds

### 20 Go Source Files
- **Domain Layer**: Event entities and business rules
- **Use Case Layer**: Business logic and orchestration
- **Infrastructure Layer**: API client, cache, configuration
- **Presentation Layer**: HTTP handlers, middleware, routing

### Comprehensive Documentation
- 7 Markdown files with 50+ pages
- Quick start and setup guides
- API documentation with examples
- Architecture documentation

### Production Ready
- Dockerfile with multi-stage builds
- Docker Compose for easy deployment
- Makefile for build automation
- Configuration management
- Health check endpoints

## 🔧 Build & Run Options

### Option 1: Direct Run (Fastest)
```bash
go run cmd/api/main.go
```

### Option 2: Build & Run
```bash
go build -o bin/api cmd/api/main.go
./bin/api
```

### Option 3: Using Make
```bash
make run     # Run directly
make build   # Build binary
make test    # Run tests
make help    # See all commands
```

### Option 4: Docker
```bash
docker build -t itevents:latest .
docker run -p 8080:8080 itevents:latest
```

### Option 5: Docker Compose
```bash
docker-compose up -d
```

## 🧪 Test the API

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

### Get All Countries
```bash
curl http://localhost:8080/api/v1/countries
```

## 📊 API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/ready` | Readiness probe |
| GET | `/live` | Liveness probe |
| GET | `/api/v1/events` | List events (with filters) |
| GET | `/api/v1/events/{id}` | Get event by ID |
| GET | `/api/v1/tags` | List all tags |
| GET | `/api/v1/countries` | List all countries |

## 🗂️ Project Structure

```
project/
├── cmd/api/main.go           # Application entry point
├── internal/
│   ├── domain/               # Business entities (6 files)
│   ├── usecase/              # Business logic (2 files)
│   ├── infrastructure/       # External services (3 files)
│   │   ├── api/              # API client
│   │   ├── cache/            # Cache implementation
│   │   └── config/           # Configuration
│   ├── presentation/http/    # HTTP API (7 files)
│   │   ├── handler/          # Request handlers
│   │   ├── middleware/       # HTTP middleware
│   │   ├── request/          # Request parsing
│   │   ├── response/         # Response formatting
│   │   └── router.go         # Route configuration
│   └── pkg/logger/           # Logging utilities
├── configs/config.yaml       # Configuration file
├── Dockerfile                # Docker configuration
├── docker-compose.yaml       # Docker Compose
├── Makefile                  # Build automation
└── docs/                     # Documentation
```

## ⚙️ Configuration

Edit `configs/config.yaml` or use environment variables:

```yaml
server:
  port: 8080
  
api:
  dev_events_url: "https://dev.events/api/events"
  timeout: 30s
  
logging:
  level: "info"  # debug, info, warn, error
  format: "json" # json or text
```

Or use environment variables:
```bash
export APP_SERVER_PORT=8081
export APP_LOGGING_LEVEL=debug
```

## 🐛 Troubleshooting

### Go Not Found
```bash
# macOS
brew install go

# Or download from https://go.dev/dl/
```

### Port Already in Use
```bash
export APP_SERVER_PORT=8081
go run cmd/api/main.go
```

### Dependencies Issue
```bash
go clean -modcache
go mod download
go mod tidy
```

## 📚 Learn More

### Architecture
The application follows **Clean Architecture** principles:
- **Domain Layer**: Core business logic (no dependencies)
- **Use Case Layer**: Application logic (depends on domain)
- **Infrastructure Layer**: External services (implements interfaces)
- **Presentation Layer**: HTTP API (depends on use cases)

Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for details.

### Key Features
- **Filtering**: By country (ISO codes) and tags
- **Caching**: In-memory cache with 1-hour TTL
- **Logging**: Structured JSON logs with slog
- **Error Handling**: Proper error wrapping and context
- **Graceful Shutdown**: Clean shutdown with timeout
- **Health Checks**: Kubernetes-ready probes

### Technology Stack
- **Language**: Go 1.22
- **Router**: chi v5
- **Config**: Viper
- **Logging**: slog (standard library)
- **HTTP**: net/http (standard library)

See [docs/TECHSTACK.md](docs/TECHSTACK.md) for complete stack.

## 🎓 Next Steps

1. ✅ **Verify Installation** - Follow [CHECKLIST.md](CHECKLIST.md)
2. 🔍 **Explore API** - Try [docs/API_EXAMPLES.md](docs/API_EXAMPLES.md)
3. 🏗️ **Understand Architecture** - Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
4. 🛠️ **Customize** - Modify configuration and add features
5. 🚀 **Deploy** - Build Docker image and deploy

## 📞 Getting Help

1. Check [CHECKLIST.md](CHECKLIST.md) for verification steps
2. Review [SETUP.md](SETUP.md) for detailed troubleshooting
3. Read error messages in application logs
4. Verify Go version is 1.22+

## ✅ Verification

To verify everything is working:

```bash
# Make script executable
chmod +x verify-build.sh

# Run verification
./verify-build.sh
```

This will check:
- ✅ Go installation
- ✅ Dependencies
- ✅ Compilation
- ✅ Tests
- ✅ Binary build

## 🎉 Success!

If you've reached this point and the application is running, congratulations!

**You have:**
- ✅ A complete Go application
- ✅ Clean architecture implementation
- ✅ RESTful API with filtering
- ✅ Docker support
- ✅ Comprehensive documentation
- ✅ Production-ready code

**You can now:**
- 🔍 Explore the API
- 🛠️ Customize the application
- 📦 Deploy to production
- 🚀 Build amazing features

## 📖 Documentation Map

```
├── INDEX.md (YOU ARE HERE)
│
├── Quick Start
│   ├── QUICKSTART.md ⚡ (5 min)
│   └── CHECKLIST.md ✅ (Verify)
│
├── Setup & Config
│   ├── SETUP.md 🛠️
│   └── configs/config.yaml
│
├── API Reference
│   ├── README.md 📚
│   └── docs/API_EXAMPLES.md 🔍
│
├── Architecture
│   ├── docs/ARCHITECTURE.md 🏗️
│   ├── docs/STRUCTURE.md 📁
│   └── docs/TECHSTACK.md 🔧
│
└── Implementation
    ├── IMPLEMENTATION_SUMMARY.md 📋
    └── FILES.md 📄
```

## 🚀 Ready to Go!

Start with [QUICKSTART.md](QUICKSTART.md) or run:

```bash
go run cmd/api/main.go
```

**Happy coding!** 🎉

---

**Status**: ✅ Complete and Ready
**Version**: 1.0.0
**Last Updated**: 2026-02-22
