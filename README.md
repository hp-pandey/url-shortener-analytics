# url-shortener-analytics

A production-ready URL shortener with a Redis write-through cache and real-time click analytics, built to handle high read throughput with minimal database pressure.

## Architecture

```
Client
  │
  ▼
Gin HTTP Server
  ├── POST /shorten  →  Base62 code generation  →  PostgreSQL (write) + Redis (warm)
  ├── GET  /:code    →  Redis (cache hit) ──────────────────────────────► 301 Redirect
  │                  →  Redis (miss) → PostgreSQL → Redis (warm) → 301 Redirect
  └── GET  /stats/:code  →  PostgreSQL → JSON response
```

**Key design decisions:**
- **Write-through cache**: new URLs are cached immediately on creation, so the very first redirect is a cache hit.
- **Async click counting**: `IncrementClicks` runs in a goroutine — redirects are never slowed by a write.
- **Collision-safe**: up to 5 retries on the rare Base62 collision before returning an error.
- **Expiry**: optional `expires_in_hours` field; expired links return HTTP 410 Gone.

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.22 |
| HTTP framework | Gin |
| Cache | Redis 7 |
| Database | PostgreSQL 16 |
| Container | Docker / Docker Compose |

## Running locally

```bash
docker compose up
```

The server starts on `http://localhost:8080`.

### API

**Shorten a URL**
```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/very/long/path"}'
# {"short_code":"aB3xY7z","short_url":"localhost:8080/aB3xY7z"}
```

**Redirect**
```bash
curl -L http://localhost:8080/aB3xY7z
```

**Click analytics**
```bash
curl http://localhost:8080/stats/aB3xY7z
# {"id":1,"short_code":"aB3xY7z","long_url":"https://...","created_at":"...","clicks":42}
```

## Running tests

```bash
go test ./...
```

## Project structure

```
.
├── cmd/server/        # main entrypoint
├── internal/
│   ├── api/           # HTTP handlers
│   ├── cache/         # Redis write-through cache
│   ├── shortener/     # Base62 code generation + tests
│   └── store/         # PostgreSQL data layer
├── Dockerfile
└── docker-compose.yml
```
