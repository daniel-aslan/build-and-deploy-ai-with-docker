# API Examples

This document provides example requests and responses for the IT Events Service API.

## Base URL

```
http://localhost:8080
```

## Health Endpoints

### Health Check

**Request:**
```bash
curl -X GET http://localhost:8080/health
```

**Response:**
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

## Events Endpoints

### Get All Events

**Request:**
```bash
curl -X GET http://localhost:8080/api/v1/events
```

**Response:**
```json
{
  "data": [
    {
      "id": "kubecon-eu-2026",
      "title": "KubeCon + CloudNativeCon Europe 2026",
      "location": {
        "country": "Germany",
        "country_code": "DE",
        "city": "Berlin",
        "venue": "Berlin Convention Center",
        "latitude": 52.5200,
        "longitude": 13.4050
      },
      "date": {
        "start": "2026-03-15T09:00:00Z",
        "end": "2026-03-18T18:00:00Z"
      },
      "description": "The Cloud Native Computing Foundation's flagship conference gathers adopters and technologists from leading open source and cloud native communities.",
      "tags": ["kubernetes", "cloud-native", "devops", "cncf"],
      "link": "https://events.linuxfoundation.org/kubecon-cloudnativecon-europe/",
      "created_at": "2026-02-22T10:00:00Z",
      "updated_at": "2026-02-22T10:00:00Z"
    },
    {
      "id": "gophercon-2026",
      "title": "GopherCon 2026",
      "location": {
        "country": "United States",
        "country_code": "US",
        "city": "San Diego",
        "venue": "San Diego Convention Center"
      },
      "date": {
        "start": "2026-07-12T09:00:00Z",
        "end": "2026-07-15T17:00:00Z"
      },
      "description": "The largest event in the world dedicated to the Go programming language.",
      "tags": ["golang", "programming", "backend"],
      "link": "https://gophercon.com",
      "created_at": "2026-02-22T10:00:00Z",
      "updated_at": "2026-02-22T10:00:00Z"
    }
  ],
  "meta": {
    "total": 2,
    "limit": 50,
    "offset": 0,
    "cached": false
  }
}
```

### Get Event by ID

**Request:**
```bash
curl -X GET http://localhost:8080/api/v1/events/kubecon-eu-2026
```

**Response:**
```json
{
  "data": {
    "id": "kubecon-eu-2026",
    "title": "KubeCon + CloudNativeCon Europe 2026",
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
    "description": "The Cloud Native Computing Foundation's flagship conference gathers adopters and technologists.",
    "tags": ["kubernetes", "cloud-native", "devops", "cncf"],
    "link": "https://events.linuxfoundation.org/kubecon-cloudnativecon-europe/",
    "created_at": "2026-02-22T10:00:00Z",
    "updated_at": "2026-02-22T10:00:00Z"
  }
}
```

### Filter Events by Country

**Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/events?country=US"
```

**Response:**
```json
{
  "data": [
    {
      "id": "gophercon-2026",
      "title": "GopherCon 2026",
      "location": {
        "country": "United States",
        "country_code": "US",
        "city": "San Diego",
        "venue": "San Diego Convention Center"
      },
      "date": {
        "start": "2026-07-12T09:00:00Z",
        "end": "2026-07-15T17:00:00Z"
      },
      "description": "The largest event in the world dedicated to the Go programming language.",
      "tags": ["golang", "programming", "backend"],
      "link": "https://gophercon.com",
      "created_at": "2026-02-22T10:00:00Z",
      "updated_at": "2026-02-22T10:00:00Z"
    }
  ],
  "meta": {
    "total": 1,
    "limit": 50,
    "offset": 0,
    "cached": false
  }
}
```

### Filter Events by Tags

**Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/events?tags=kubernetes,cloud-native"
```

**Response:**
```json
{
  "data": [
    {
      "id": "kubecon-eu-2026",
      "title": "KubeCon + CloudNativeCon Europe 2026",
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
      "description": "The Cloud Native Computing Foundation's flagship conference.",
      "tags": ["kubernetes", "cloud-native", "devops", "cncf"],
      "link": "https://events.linuxfoundation.org/kubecon-cloudnativecon-europe/",
      "created_at": "2026-02-22T10:00:00Z",
      "updated_at": "2026-02-22T10:00:00Z"
    }
  ],
  "meta": {
    "total": 1,
    "limit": 50,
    "offset": 0,
    "cached": false
  }
}
```

### Combined Filters with Pagination

**Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/events?country=US&tags=golang&limit=10&offset=0"
```

**Response:**
```json
{
  "data": [
    {
      "id": "gophercon-2026",
      "title": "GopherCon 2026",
      "location": {
        "country": "United States",
        "country_code": "US",
        "city": "San Diego",
        "venue": "San Diego Convention Center"
      },
      "date": {
        "start": "2026-07-12T09:00:00Z",
        "end": "2026-07-15T17:00:00Z"
      },
      "description": "The largest event in the world dedicated to the Go programming language.",
      "tags": ["golang", "programming", "backend"],
      "link": "https://gophercon.com",
      "created_at": "2026-02-22T10:00:00Z",
      "updated_at": "2026-02-22T10:00:00Z"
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

## Tags Endpoint

### Get All Tags

**Request:**
```bash
curl -X GET http://localhost:8080/api/v1/tags
```

**Response:**
```json
{
  "data": [
    "kubernetes",
    "cloud-native",
    "devops",
    "cncf",
    "golang",
    "programming",
    "backend",
    "docker",
    "security",
    "ai",
    "machine-learning"
  ]
}
```

## Countries Endpoint

### Get All Countries

**Request:**
```bash
curl -X GET http://localhost:8080/api/v1/countries
```

**Response:**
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
    },
    {
      "code": "GB",
      "count": 18
    },
    {
      "code": "FR",
      "count": 12
    },
    {
      "code": "JP",
      "count": 8
    }
  ]
}
```

## Error Responses

### 400 Bad Request

**Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/events?limit=200"
```

**Response:**
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid filter parameters",
    "details": {
      "limit": "limit must be between 1 and 100"
    }
  }
}
```

### 404 Not Found

**Request:**
```bash
curl -X GET http://localhost:8080/api/v1/events/non-existent-id
```

**Response:**
```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "Event not found"
  }
}
```

### 500 Internal Server Error

**Response:**
```json
{
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "An unexpected error occurred"
  }
}
```

## HTTP Status Codes

| Status Code | Description |
|-------------|-------------|
| 200 | Success |
| 400 | Bad Request - Invalid parameters |
| 404 | Not Found - Resource doesn't exist |
| 422 | Unprocessable Entity - Validation error |
| 500 | Internal Server Error |

## Headers

### Request Headers

```
Accept: application/json
Content-Type: application/json
```

### Response Headers

```
Content-Type: application/json
X-Request-ID: unique-request-id
```

## Rate Limiting

The API implements rate limiting:
- **Limit**: 100 requests per minute per IP
- **Response**: 429 Too Many Requests when exceeded

**Response:**
```json
{
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Rate limit exceeded. Please try again later."
  }
}
```

## Tips

1. **Use JSON formatting**: Pipe responses through `jq` for better readability
   ```bash
   curl http://localhost:8080/api/v1/events | jq
   ```

2. **Save responses**: Save to file for analysis
   ```bash
   curl http://localhost:8080/api/v1/events > events.json
   ```

3. **Timing requests**: Add `-w` flag to see response time
   ```bash
   curl -w "\nTime: %{time_total}s\n" http://localhost:8080/api/v1/events
   ```

4. **Include headers**: Use `-i` flag to see response headers
   ```bash
   curl -i http://localhost:8080/api/v1/events
   ```
