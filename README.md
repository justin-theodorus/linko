# Linko

A toy URL shortener built in Go, used as a hands-on project for learning production observability patterns — structured logging, metrics, and distributed tracing.

## Observability Stack

| Concern | Tool |
|---|---|
| Structured logging | `log/slog` + `tint` (colored terminal output) |
| Log rotation | `lumberjack` |
| Metrics | Prometheus + Grafana |
| Distributed tracing | OpenTelemetry (OTLP/gRPC) + Jaeger |
| Profiling | `net/http/pprof` (auth-gated) |

### Logging

- Structured JSON logs written to a rotating file, human-readable colored logs to stderr
- Per-request context: request ID, method, path, status, duration, request/response bytes, authenticated user
- PII redaction: sensitive keys (`password`, `secret`, `key`, etc.) and passwords embedded in URLs are redacted automatically
- Error traces captured via `pkg/errors` stack traces

### Metrics

- `http_requests_total` counter labeled by method, path, and status code
- Scraped by Prometheus and visualized in Grafana
- Node metrics via `node-exporter`

### Tracing

- OpenTelemetry SDK with OTLP/gRPC exporter (targets `localhost:4317`)
- Root span per request via `otelhttp` middleware
- Child spans for each handler, password validation, and destination verification
- Traces visualized in Jaeger

### Profiling

- `pprof` index and CPU profile endpoints mounted at `/debug/pprof/`
- Protected behind HTTP Basic Auth

## Getting Started

### Prerequisites

- Go 1.21+
- Docker and Docker Compose

### Run the observability infrastructure

```bash
docker compose up -d
```

This starts:
- **Prometheus** at `http://localhost:9090`
- **Grafana** at `http://localhost:3000` (admin / admin)
- **Jaeger** at `http://localhost:16686`
- **node-exporter** at `http://localhost:9100`

### Run the application

```bash
go run . -port 8899 -data ./data
```

By default the server listens on `:8899`. Set `OTEL_EXPORTER_OTLP_TRACES_INSECURE=true` when running locally so the gRPC exporter skips TLS.

```bash
OTEL_EXPORTER_OTLP_TRACES_INSECURE=true go run . -port 8899
```

## Configuration

| Variable | Default | Description |
|---|---|---|
| `LINKO_LOG_FILE` | _(stderr only)_ | Path to the rotating log file |
| `ENV` | _(unset)_ | Set to `production` to disable the shutdown endpoint |
| `OTEL_EXPORTER_OTLP_TRACES_INSECURE` | `false` | Disable TLS for the OTLP exporter (use in local dev) |

## API

All endpoints use HTTP Basic Auth where noted. Valid credentials are defined in `auth.go`.

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/` | No | Serves the index page |
| `POST` | `/api/login` | Yes | Validates credentials |
| `POST` | `/api/shorten` | Yes | Shortens a URL (`url` form field) |
| `GET` | `/api/urls` | Yes | Lists all shortened URLs |
| `GET` | `/api/stats` | Yes | Returns redirect count and bytes saved |
| `GET` | `/{shortCode}` | No | Redirects to the original URL |
| `GET` | `/metrics` | No | Prometheus metrics |
| `GET` | `/debug/pprof/` | Yes | pprof index |
| `GET` | `/debug/pprof/profile` | Yes | CPU profile |
