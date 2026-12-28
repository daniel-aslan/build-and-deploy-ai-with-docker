# Docker Model Runner (DMR) Demo

A simple chat application demonstrating Docker Model Runner functionality.

## Prerequisites

1. **Docker Desktop 4.40+** with Model Runner enabled
2. Go to Docker Desktop → Settings → Features in development → Enable "Docker Model Runner"

## Quick Start

```bash
# Start the application
docker compose up --build

# Open in browser
open http://localhost:5000
```

## How It Works

```text
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   Browser       │────▶│   Flask App     │────▶│ Docker Model    │
│   (localhost)   │◀────│   (Container)   │◀────│ Runner (DMR)    │
└─────────────────┘     └─────────────────┘     └─────────────────┘
```

1. User sends a message via the web interface
2. Flask app forwards the request to Docker Model Runner
3. DMR processes the request using the local LLM
4. Response is returned to the user

## Configuration

Change the model in `docker-compose.yml`:

```yaml
environment:
  - MODEL_NAME=ai/llama3.2:1B-Q8_0  # Change this
```

## Available Endpoints

| Endpoint | Description |
|----------|-------------|
| `/` | Chat interface |
| `/chat` | POST - Send message to model |
| `/health` | Health check |
| `/models` | List available models |

## Files

- `docker-compose.yml` - Service definitions
- `Dockerfile` - Container build instructions
- `app.py` - Flask application
- `templates/index.html` - Chat UI
