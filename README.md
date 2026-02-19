# CortexAPI

> AI-powered API gateway with intelligent rate limiting, auto-generated documentation, and real-time analytics.

```
                    Incoming Requests
                          │
                          ▼
                  ┌───────────────┐
                  │   Go Proxy    │  ◄── Hot path: <1ms overhead
                  │  (chi router) │
                  └───────┬───────┘
                          │
              ┌───────────┼───────────┐
              ▼           ▼           ▼
        ┌──────────┐ ┌────────┐ ┌──────────┐
        │   Auth   │ │  Rate  │ │  Cache   │
        │Middleware│ │ Limiter│ │  Layer   │
        └──────────┘ └────────┘ └──────────┘
                          │
                  ┌───────┴───────┐
                  │  Log Pipeline │  ◄── Async, never blocks proxy
                  └───────┬───────┘
              ┌───────────┼───────────┐
              ▼           ▼           ▼
        ┌──────────┐ ┌────────┐ ┌──────────┐
        │ Auto-Doc │ │Anomaly │ │ Adaptive │
        │  Engine  │ │Detector│ │  Limiter │
        └──────────┘ └────────┘ └──────────┘
```

## Features

- **High-Performance Proxy** — 30K+ req/s, <1ms added latency
- **Auto-Documentation** — Generates OpenAPI specs from live traffic (no manual Swagger)
- **Anomaly Detection** — Isolation Forest in pure Go, detects traffic anomalies in real-time
- **Adaptive Rate Limiting** — Learns per-consumer baselines, adjusts limits dynamically
- **Real-Time Analytics** — Dashboard with request volume, latency, error rates
- **Plugin System** — JWT auth, API key auth, CORS, circuit breaker, retry, caching

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Proxy & Admin API | Go + chi router |
| Rate Limiting | Redis + Lua scripts |
| Config & Analytics | SQLite (WAL mode) |
| Schema Inference | Custom Go engine |
| LLM Integration | Anthropic / OpenAI |
| Anomaly Detection | Isolation Forest (pure Go) |
| Metrics | Prometheus |
| Dashboard | React + TypeScript + Vite |

## Quick Start

```bash
# Clone and start
git clone https://github.com/kuntardivyang/cortexapi.git
cd cortexapi

# Start dependencies
docker compose up -d

# Run the gateway
make dev

# Or run everything
docker compose --profile full up
```

## Configuration

```bash
cp cortexapi.example.yaml cortexapi.yaml
# Edit cortexapi.yaml with your settings
make dev
```

## Development

```bash
make dev          # Run gateway with hot reload
make build        # Build binary
make test         # Run tests
make lint         # Run linter
make bench        # Run benchmarks
```

## License

MIT
