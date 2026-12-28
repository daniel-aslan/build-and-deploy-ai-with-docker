# Go Application Builder — Docker Agent Multi-Agent Team

A full software development team defined as a single Docker Agent YAML file.
Give it a description of a Go application and the team builds it end-to-end.

Agent instructions are enriched with patterns from the official Docker Agent catalog:
`go-expert`, `golang-developer`, `security-scanner`, `code-security`,
`cicd-builder`, `docker-optimizer`, `unit-test-coach`, `test-architect`,
`code-reviewer`, `doc-generator`, `system-designer`.

## Prerequisites

- Docker Desktop 4.49+ (Docker Agent and Docker Model Runner included)
- Docker Model Runner enabled with `ai/qwen3` model pulled
- Docker daemon running (for container builds and tests)

No API keys needed — all models run locally via Docker Model Runner.

## Run

```bash
docker agent run go-app-builder.yaml
```

Then describe the application you want built, for example:

> Build a REST API for a bookstore. It should support CRUD operations
> for books (title, author, ISBN, price) with an in-memory store.
> Include health check and graceful shutdown.

## The Team

| Agent | Role | MCP / Tools |
|---|---|---|
| **Project Manager** (root) | Plans tasks, delegates, verifies completion | todo, memory, filesystem |
| **Solution Architect** | Designs architecture, Mermaid diagrams, tech stack | DuckDuckGo, fetch |
| **App Coder** | Implements the Go source code | Context7, shell |
| **Test Coder** | Writes unit tests with table-driven patterns | Context7, shell |
| **DevOps (Pipeline)** | Creates Dockerfile, Compose, Makefile, CI/CD | DuckDuckGo, shell |
| **QA Writer** | Writes integration and E2E tests, test plan | Context7, shell |
| **QA Tester** | Runs all tests, validates container, reports | shell |
| **Go Expert** | Reviews code quality, idioms, performance | DuckDuckGo, shell |
| **Security Engineer** | Audits deps, code, Dockerfile, OWASP check | DuckDuckGo, fetch, shell |
| **DevOps (Docs)** | Writes deployment guide, runbook, config reference | filesystem |
| **Tech Writer** | Creates README, API docs, developer guide, changelog | filesystem |

## Workflow

```text
User Request
    │
    ▼
┌─────────────────┐
│ Project Manager │──── Plans tasks, tracks with todo + memory
└────────┬────────┘
         │
    ▼ Phase 1: Planning
┌─────────────────┐
│    Architect    │──── Architecture, diagrams, tech stack
└────────┬────────┘
         │
    ▼ Phase 2: Implementation
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   App Coder     │────▶│   Test Coder    │────▶│ DevOps Pipeline │
└─────────────────┘     └─────────────────┘     └────────┬────────┘
         │
    ▼ Phase 3: Quality
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   QA Writer     │────▶│   QA Tester     │────▶│   Go Expert     │
└─────────────────┘     └─────────────────┘     └────────┬────────┘
         │
    ▼ Phase 4: Security & Docs
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│    Security     │────▶│  DevOps Docs    │────▶│  Tech Writer    │
└─────────────────┘     └─────────────────┘     └────────┬────────┘
         │
    ▼ Phase 5: Final Review
┌─────────────────┐
│ Project Manager │──── Verifies everything, writes STATUS.md
└─────────────────┘
```

## MCP Servers Used

- **docker:duckduckgo** — Web search for best practices (no API key)
- **docker:context7** — Up-to-date Go library documentation

## Output

The team produces a complete `./project/` directory:

```text
project/
├── cmd/                          # Application entrypoint
├── internal/                     # Private application code
├── test/                         # Integration tests
├── docs/
│   ├── ARCHITECTURE.md           # System design
│   ├── architecture.mmd          # Mermaid diagrams
│   ├── STRUCTURE.md              # Project layout
│   ├── TECHSTACK.md              # Technology choices
│   ├── TESTPLAN.md               # QA test plan
│   ├── QA_REPORT.md              # Test results
│   ├── CODE_REVIEW.md            # Go expert review
│   ├── SECURITY_REPORT.md        # Security findings
│   ├── DEPLOYMENT.md             # Deployment guide
│   ├── RUNBOOK.md                # Operations runbook
│   ├── CONFIGURATION.md          # Config reference
│   ├── API.md                    # API documentation
│   └── DEVELOPER.md              # Developer guide
├── .github/workflows/ci.yaml    # CI pipeline
├── Dockerfile                    # Multi-stage build
├── compose.yaml                  # Docker Compose
├── Makefile                      # Build targets
├── go.mod
├── README.md                     # Project README
├── CHANGELOG.md                  # Release changelog
└── STATUS.md                     # PM final status report
```
