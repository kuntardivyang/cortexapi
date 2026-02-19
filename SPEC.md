# CortexAPI — Spec Document

> AI-powered API gateway with intelligent rate limiting, auto-generated documentation, and real-time analytics.

---

## Problem Statement

API gateways today are dumb pipes. Rate limiting is static (hardcoded thresholds), documentation is always out of date (manually written OpenAPI specs), and anomaly detection requires bolting on separate monitoring tools. Developers spend more time configuring their gateway than building their API.

Existing gateways (Kong, Tyk, APISIX) have started adding "AI" features, but they're afterthoughts — mostly LLM proxying, not genuine intelligence applied to gateway operations.

**CortexAPI is different**: the AI isn't a feature — it's the architecture. The gateway learns your traffic patterns, auto-generates documentation from live requests, detects anomalies in real-time, and adapts rate limits dynamically. Zero-config intelligence.

---

## Target Users

- Backend developers who want a gateway that documents itself
- Small teams that can't afford dedicated API platform engineers
- Companies tired of stale Swagger docs and alert fatigue from static thresholds
- DevOps engineers wanting smarter traffic management

---

## Core Features

### 1. Reverse Proxy Gateway
- High-performance Go reverse proxy using `httputil.ReverseProxy`
- Radix tree router for fast path matching
- Middleware chain with ordered phases: `pre-auth → auth → pre-proxy → proxy → post-proxy → log`
- Hot config reload without restart (<100ms)
- Lock-free config reads via `atomic.Value`
- Zero-allocation buffer reuse via `sync.Pool`

### 2. Auto-Documentation from Live Traffic (AI)
The killer feature. No other gateway does this properly.

**How it works:**
1. Gateway samples request/response pairs per route (configurable sampling rate)
2. Schema inference engine analyzes JSON bodies → extracts field types, required/optional, enums, patterns
3. Aggregates samples over time → builds statistical model of each endpoint
4. LLM generates human-readable descriptions for endpoints, parameters, and response fields
5. Outputs a complete, always-up-to-date OpenAPI 3.1 spec
6. Beautiful hosted documentation page (like ReadMe/Mintlify)

**Why this matters:** Documentation is the #1 developer pain point. This solves it automatically.

### 3. Anomaly Detection (AI)
- Isolation Forest algorithm running on per-minute traffic features:
  - Request count, error rate (4xx, 5xx), latency p50/p95/p99, payload size distribution
- Per-route and per-consumer anomaly scoring
- Published research shows 93%+ accuracy on web traffic patterns
- Implemented in pure Go — no Python/ML service dependency
- Alerts via webhook (Slack, Discord, PagerDuty)
- Dashboard visualization: traffic timeline with anomaly highlights

### 4. Adaptive Rate Limiting (AI)
- Maintains per-consumer sliding window baselines (7-day rolling mean + 2*stddev)
- Dynamically adjusts rate limits based on learned patterns:
  - Consumer normally does 100 req/min? Limit auto-sets to ~150 (baseline + buffer)
  - Traffic spike detected? Limits tighten automatically
  - New consumer? Starts with default, learns within 24 hours
- Redis sorted sets with Lua scripts for atomic operations (<2ms p95)
- Falls back to static limits if learning data is insufficient
- Visual dashboard: per-consumer baseline graph with adaptive threshold line

### 5. Real-Time Analytics Dashboard
- Request volume, latency distributions, error rates — all real-time
- Per-route and per-consumer breakdown
- Geographic distribution (from IP headers)
- Anomaly timeline with drill-down
- Auto-generated documentation viewer
- Built with React + TypeScript + Recharts

### 6. Plugin/Middleware System
Built-in middleware (each independently toggleable per route):

| Middleware       | Description                                    |
|------------------|------------------------------------------------|
| `auth-jwt`       | JWT validation with JWKS support               |
| `auth-apikey`    | API key authentication (header or query param) |
| `rate-limit`     | Static + adaptive rate limiting                |
| `cors`           | CORS header management                         |
| `request-transform` | Header/body transformation                  |
| `response-transform` | Header/body transformation                 |
| `cache`          | Response caching with TTL                      |
| `circuit-breaker`| Upstream failure protection                    |
| `retry`          | Configurable retry with exponential backoff    |
| `ip-whitelist`   | IP allowlist/blocklist                         |
| `request-size`   | Max body size enforcement                      |
| `logger`         | Structured request/response logging            |

---

## Architecture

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
        │ Auth     │ │ Rate   │ │ Cache    │
        │ Middleware│ │ Limiter│ │ Layer    │
        └──────────┘ └────┬───┘ └──────────┘
                          │
                    Redis (sliding window)
                          │
              ┌───────────┼───────────┐
              ▼           ▼           ▼
        ┌──────────┐ ┌────────┐ ┌──────────┐
        │ Upstream  │ │ Circuit│ │ Retry    │
        │ Proxy     │ │ Breaker│ │ Logic    │
        └──────────┘ └────────┘ └──────────┘
                          │
                          ▼
                  ┌───────────────┐
                  │  Log Pipeline │  ◄── Async channel, never blocks proxy
                  │  (buffered)   │
                  └───────┬───────┘
                          │
              ┌───────────┼───────────┐
              ▼           ▼           ▼
        ┌──────────┐ ┌────────┐ ┌──────────┐
        │ SQLite/  │ │ Traffic│ │ Prometheus│
        │ Click-   │ │ Sampler│ │ Metrics   │
        │ House    │ │        │ │           │
        └──────────┘ └────┬───┘ └──────────┘
                          │
              ┌───────────┼───────────┐
              ▼           ▼           ▼
        ┌──────────┐ ┌────────┐ ┌──────────┐
        │ Auto-Doc │ │Anomaly │ │ Adaptive │
        │ Engine   │ │Detector│ │ Rate     │
        │ (LLM)   │ │(IsoFor)│ │ Learner  │
        └──────────┘ └────────┘ └──────────┘
              │
              ▼
        ┌──────────┐
        │ OpenAPI  │
        │ Spec     │
        └──────────┘


        ┌──────────────────────────────┐
        │       Admin API (Go)         │
        │  Config CRUD, Stats, Docs    │
        └──────────────┬───────────────┘
                       │
                       ▼
        ┌──────────────────────────────┐
        │     Dashboard (React)        │
        │  Analytics, Docs, Anomalies  │
        └──────────────────────────────┘
```

**Critical design principle:** The AI engine runs asynchronously, fed by the log pipeline. It NEVER sits in the request hot path. The proxy stays fast; the intelligence happens in the background.

---

## Tech Stack

| Component            | Technology                      | Rationale                                              |
|----------------------|---------------------------------|--------------------------------------------------------|
| Proxy + API Server   | Go 1.22+                       | KrakenD/Tyk/Traefik prove Go gateways are prod-grade  |
| Router               | `go-chi/chi`                   | Fast, idiomatic, composable middleware                 |
| JSON                 | `goccy/go-json`                | 3x faster than encoding/json                           |
| Rate Limiting Store  | Redis (go-redis)               | Sorted sets + Lua scripts for atomic sliding windows   |
| Config/Analytics DB  | SQLite (modernc.org/sqlite)    | Zero-ops embedded, WAL mode for concurrent reads       |
| Analytics (scale)    | ClickHouse (optional)          | Column-oriented, perfect for time-series analytics     |
| Schema Inference     | Custom Go (reflect + stats)    | Analyze JSON samples → infer types, patterns, enums    |
| LLM Integration      | OpenAI / Anthropic API         | Generate human-readable endpoint descriptions          |
| Anomaly Detection    | Isolation Forest (pure Go)     | No Python dependency, 93%+ accuracy on web traffic     |
| Metrics              | Prometheus client_golang       | Standard observability, Grafana-compatible             |
| OpenAPI Output       | getkin/kin-openapi              | Programmatic OpenAPI 3.1 spec generation               |
| Dashboard            | React + TypeScript + Vite      | Fast, modern, lightweight                              |
| Charts               | Recharts                       | Clean analytics visualizations                         |
| Doc Viewer           | Custom (Mintlify-inspired)     | Beautiful auto-generated API docs                      |
| Logging              | slog (stdlib)                  | Structured, fast, zero-dependency                      |
| Containerization     | Docker + Docker Compose        | Easy local dev and deployment                          |

---

## Data Model

### Routes (SQLite — config)
```sql
CREATE TABLE routes (
    id          TEXT PRIMARY KEY,
    path        TEXT NOT NULL,          -- "/api/users/:id"
    method      TEXT NOT NULL,          -- "GET"
    upstream    TEXT NOT NULL,          -- "http://users-service:3000"
    middleware  TEXT NOT NULL DEFAULT '[]',  -- JSON array of middleware configs
    strip_path  BOOLEAN DEFAULT false,
    timeout_ms  INTEGER DEFAULT 30000,
    retries     INTEGER DEFAULT 0,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### Consumers (SQLite — config)
```sql
CREATE TABLE consumers (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    api_key     TEXT UNIQUE,            -- hashed
    rate_limit  INTEGER DEFAULT 0,      -- 0 = use adaptive
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### Request Logs (SQLite WAL / ClickHouse — analytics)
```sql
CREATE TABLE request_logs (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp       DATETIME NOT NULL,
    route_id        TEXT NOT NULL,
    consumer_id     TEXT,
    method          TEXT NOT NULL,
    path            TEXT NOT NULL,
    status_code     INTEGER NOT NULL,
    latency_ms      REAL NOT NULL,
    request_size    INTEGER,
    response_size   INTEGER,
    ip              TEXT,
    user_agent      TEXT,
    error           TEXT
);

CREATE INDEX idx_logs_timestamp ON request_logs(timestamp);
CREATE INDEX idx_logs_route ON request_logs(route_id, timestamp);
CREATE INDEX idx_logs_consumer ON request_logs(consumer_id, timestamp);
```

### Traffic Samples (SQLite — for auto-docs)
```sql
CREATE TABLE traffic_samples (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    route_id        TEXT NOT NULL,
    method          TEXT NOT NULL,
    request_headers TEXT,                -- JSON
    request_body    TEXT,                -- JSON sample
    response_status INTEGER,
    response_headers TEXT,               -- JSON
    response_body   TEXT,                -- JSON sample
    captured_at     DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### Anomaly Events (SQLite — detections)
```sql
CREATE TABLE anomaly_events (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp   DATETIME NOT NULL,
    route_id    TEXT,
    consumer_id TEXT,
    anomaly_type TEXT NOT NULL,          -- "traffic_spike", "error_surge", "latency_anomaly"
    score       REAL NOT NULL,           -- 0.0 - 1.0
    details     TEXT,                    -- JSON context
    resolved    BOOLEAN DEFAULT false
);
```

### Adaptive Baselines (SQLite — learned patterns)
```sql
CREATE TABLE adaptive_baselines (
    consumer_id TEXT NOT NULL,
    route_id    TEXT,                    -- NULL = global for consumer
    window_start DATETIME NOT NULL,
    request_count INTEGER,
    avg_latency  REAL,
    error_rate   REAL,
    stddev_count REAL,
    PRIMARY KEY (consumer_id, route_id, window_start)
);
```

---

## API Endpoints

### Admin API (port 9090)

**Routes**
- `GET    /admin/routes` — List all routes
- `POST   /admin/routes` — Create route
- `GET    /admin/routes/:id` — Get route details
- `PUT    /admin/routes/:id` — Update route
- `DELETE /admin/routes/:id` — Delete route

**Consumers**
- `GET    /admin/consumers` — List consumers
- `POST   /admin/consumers` — Create consumer (auto-generates API key)
- `GET    /admin/consumers/:id` — Get consumer + usage stats
- `DELETE /admin/consumers/:id` — Delete consumer

**Analytics**
- `GET    /admin/analytics/overview` — Total requests, error rate, avg latency (time range)
- `GET    /admin/analytics/routes/:id` — Per-route analytics
- `GET    /admin/analytics/consumers/:id` — Per-consumer analytics
- `GET    /admin/analytics/timeseries` — Time-bucketed request/latency/error data

**AI Features**
- `GET    /admin/docs/openapi` — Auto-generated OpenAPI 3.1 spec (JSON/YAML)
- `GET    /admin/docs` — Hosted documentation page (HTML)
- `POST   /admin/docs/regenerate` — Force re-generate docs from samples
- `GET    /admin/anomalies` — List anomaly events (filterable by time, route, type)
- `GET    /admin/anomalies/:id` — Anomaly details with context
- `GET    /admin/rate-limits/adaptive` — View learned baselines per consumer

**System**
- `GET    /admin/health` — Health check
- `GET    /admin/config` — Current gateway config
- `PUT    /admin/config/reload` — Hot reload config
- `GET    /metrics` — Prometheus metrics endpoint

### Proxy (port 8080)
- All incoming requests are proxied based on route config
- Gateway adds headers: `X-Request-Id`, `X-Response-Time`, `X-RateLimit-Limit`, `X-RateLimit-Remaining`

---

## Auto-Documentation Engine — Deep Dive

This is CortexAPI's flagship feature. Here's exactly how it works:

### Step 1: Traffic Sampling
```
For each route, capture N samples per hour (configurable, default 10).
Store: method, path, request headers, request body, response status, response body.
Redact sensitive fields (Authorization, passwords, tokens) before storage.
```

### Step 2: Schema Inference (pure Go)
```
For each route + method combination:
  1. Collect all request body samples → infer JSON schema
     - Detect types: string, number, integer, boolean, array, object
     - Detect formats: email, url, uuid, datetime, ip
     - Detect required vs optional (field present in >90% of samples = required)
     - Detect enums (field has <10 distinct values across samples)
     - Detect patterns (regex for common formats)
  2. Same for response bodies, per status code
  3. Infer path parameters from route pattern ("/users/:id" → id is a path param)
  4. Infer query parameters from sampled URLs
  5. Calculate confidence score per field (based on sample count)
```

### Step 3: LLM Enhancement
```
Send inferred schema + 3 sample request/response pairs to LLM:
  - "Given this API endpoint POST /api/users with this schema, generate:
     1. A one-line summary of what this endpoint does
     2. A detailed description
     3. Human-readable names and descriptions for each parameter
     4. Example values for each field"

Cache LLM output. Re-generate only when schema changes significantly.
Cost: ~$0.01 per endpoint per regeneration (using Claude Haiku / GPT-4o-mini).
```

### Step 4: OpenAPI Assembly
```
Combine inferred schemas + LLM descriptions into OpenAPI 3.1 spec.
Include: paths, schemas, parameters, request bodies, responses, examples.
Output as JSON and YAML.
```

### Step 5: Documentation UI
```
Render the OpenAPI spec as a beautiful, interactive documentation page.
Features: try-it-out playground, code samples (curl, JS, Python), search.
Always up-to-date — regenerates on a schedule or on-demand.
```

---

## Anomaly Detection — Deep Dive

### Isolation Forest (implemented in Go)

The algorithm:
1. Build a forest of random binary trees from historical traffic features
2. Each tree recursively splits data on random features at random thresholds
3. Anomalies are isolated quickly (short path length) because they're different from normal data
4. Score = average path length across all trees (shorter = more anomalous)

**Features extracted per minute per route:**
- `request_count` — total requests
- `error_rate` — 4xx + 5xx / total
- `latency_p50`, `latency_p95`, `latency_p99`
- `avg_request_size`, `avg_response_size`
- `unique_consumers` — consumer diversity

**Training:** Retrain every 24 hours on last 7 days of data. ~1000 trees, 256 samples per tree.

**Scoring:** Every minute, score the latest feature vector. If anomaly score > threshold (0.7), create an anomaly event.

**Classification:** After detection, classify the anomaly type:
- `traffic_spike` — request_count >> baseline
- `error_surge` — error_rate >> baseline
- `latency_anomaly` — latency_p95 >> baseline
- `pattern_shift` — multiple features shifted

---

## Dashboard Pages

| Page                     | Description                                                |
|--------------------------|------------------------------------------------------------|
| `/`                      | Overview: request volume graph, error rate, top routes     |
| `/routes`                | Route management: list, create, edit, delete               |
| `/routes/:id`            | Route detail: analytics, traffic, config                   |
| `/consumers`             | Consumer management: list, create, usage stats             |
| `/analytics`             | Deep analytics: time series, latency distributions, geo    |
| `/anomalies`             | Anomaly timeline with drill-down and context               |
| `/rate-limits`           | Adaptive rate limit viewer: per-consumer baseline graphs   |
| `/docs`                  | Auto-generated API documentation (Mintlify-style)          |
| `/docs/openapi`          | Raw OpenAPI spec download (JSON/YAML)                      |
| `/settings`              | Gateway config, LLM API key, webhook URLs                  |

---

## Performance Targets

| Metric                | Target          | How                                        |
|-----------------------|-----------------|---------------------------------------------|
| Throughput            | 30,000+ req/s   | Go reverse proxy, zero-alloc hot path       |
| Added latency (p99)  | <1ms             | Lock-free config, async logging             |
| Memory                | <100MB           | sync.Pool buffers, bounded log channels     |
| Startup time          | <1s              | Embedded SQLite, no external deps at boot   |
| Config reload         | <100ms           | atomic.Value swap, no restart               |
| Anomaly detection     | <5s to detect    | Per-minute feature extraction, instant score |

---

## Configuration (YAML)

```yaml
# cortexapi.yaml
proxy:
  listen: ":8080"
  read_timeout: 30s
  write_timeout: 30s
  max_body_size: "10MB"

admin:
  listen: ":9090"
  auth:
    type: "basic"          # basic | jwt
    username: "admin"
    password: "${ADMIN_PASSWORD}"

database:
  driver: "sqlite"         # sqlite | clickhouse
  dsn: "./data/cortexapi.db"

redis:
  address: "localhost:6379"
  password: ""
  db: 0

ai:
  provider: "anthropic"    # anthropic | openai
  api_key: "${AI_API_KEY}"
  model: "claude-haiku-4-5-20251001"
  auto_docs:
    enabled: true
    sample_rate: 10        # samples per route per hour
    regenerate_interval: "6h"
    redact_headers:
      - "Authorization"
      - "Cookie"
    redact_body_fields:
      - "password"
      - "token"
      - "secret"
  anomaly_detection:
    enabled: true
    threshold: 0.7
    training_window: "7d"
    retrain_interval: "24h"
    alert_webhook: "${ALERT_WEBHOOK_URL}"
  adaptive_rate_limit:
    enabled: true
    learning_window: "7d"
    buffer_multiplier: 1.5  # baseline * 1.5 = limit
    min_samples: 100        # minimum samples before adaptive kicks in

logging:
  level: "info"
  format: "json"

metrics:
  enabled: true
  listen: ":9100"
```

---

## Development Phases

### Phase 1: Core Gateway (Weeks 1-2)
- [ ] Go project setup with `chi` router
- [ ] Reverse proxy with configurable routes
- [ ] Middleware chain: auth (JWT + API key), CORS, request-size, logger
- [ ] Redis sliding window rate limiter (Lua scripts)
- [ ] SQLite for config + request logs (WAL mode)
- [ ] Admin API: routes CRUD, consumers CRUD, health check
- [ ] Prometheus metrics endpoint
- [ ] Docker Compose: gateway + Redis
- [ ] Benchmark: verify 30K+ req/s with `wrk` or `hey`

### Phase 2: AI Features (Weeks 3-4)
- [ ] Async log pipeline (buffered channel → SQLite writer)
- [ ] Traffic sampler: capture N samples/hour per route
- [ ] Schema inference engine (JSON bodies → inferred types/patterns)
- [ ] LLM integration: generate endpoint descriptions from schema + samples
- [ ] OpenAPI 3.1 spec generator (kin-openapi)
- [ ] Isolation Forest implementation in Go
- [ ] Feature extraction pipeline (per-minute aggregation)
- [ ] Anomaly scoring + event creation + webhook alerts
- [ ] Adaptive rate limit learner (rolling baseline computation)

### Phase 3: Dashboard + Polish (Weeks 5-6)
- [ ] React + TypeScript + Vite project
- [ ] Overview dashboard with real-time charts
- [ ] Route management UI
- [ ] Analytics deep-dive page
- [ ] Anomaly timeline with drill-down
- [ ] Adaptive rate limit visualization
- [ ] Auto-generated documentation viewer (Mintlify-inspired)
- [ ] Try-it-out API playground in docs
- [ ] Dark mode (matches the gateway's vibe)
- [ ] README, architecture diagram, demo GIF

---

## Repo Structure

```
cortexapi/
├── cmd/
│   └── cortexapi/
│       └── main.go              # Entry point
├── internal/
│   ├── proxy/
│   │   ├── proxy.go             # Reverse proxy core
│   │   ├── router.go            # Radix tree route matching
│   │   └── middleware/
│   │       ├── chain.go         # Middleware chain orchestration
│   │       ├── auth_jwt.go
│   │       ├── auth_apikey.go
│   │       ├── ratelimit.go     # Static + adaptive
│   │       ├── cors.go
│   │       ├── cache.go
│   │       ├── circuit_breaker.go
│   │       ├── retry.go
│   │       └── logger.go
│   ├── admin/
│   │   ├── server.go            # Admin API server
│   │   ├── routes.go            # Route CRUD handlers
│   │   ├── consumers.go         # Consumer handlers
│   │   ├── analytics.go         # Analytics handlers
│   │   └── docs.go              # Documentation handlers
│   ├── ai/
│   │   ├── autodoc/
│   │   │   ├── sampler.go       # Traffic sampling
│   │   │   ├── schema.go        # JSON schema inference
│   │   │   ├── llm.go           # LLM description generation
│   │   │   └── openapi.go       # OpenAPI spec assembly
│   │   ├── anomaly/
│   │   │   ├── forest.go        # Isolation Forest implementation
│   │   │   ├── features.go      # Feature extraction
│   │   │   └── detector.go      # Anomaly detection orchestrator
│   │   └── adaptive/
│   │       ├── learner.go       # Baseline learning
│   │       └── limiter.go       # Adaptive rate limit decisions
│   ├── store/
│   │   ├── sqlite.go            # SQLite operations
│   │   ├── redis.go             # Redis rate limit operations
│   │   └── migrations/
│   ├── config/
│   │   ├── config.go            # YAML config parsing
│   │   └── reload.go            # Hot reload logic
│   └── pipeline/
│       └── logger.go            # Async log pipeline
├── dashboard/                    # React frontend
│   ├── src/
│   │   ├── pages/
│   │   ├── components/
│   │   └── lib/
│   └── package.json
├── scripts/
│   ├── benchmark.sh             # wrk/hey benchmark suite
│   └── seed.sh                  # Seed sample routes for demo
├── deploy/
│   ├── Dockerfile
│   ├── Dockerfile.dashboard
│   └── docker-compose.yml
├── cortexapi.example.yaml       # Example config
├── Makefile
└── README.md
```

---

## Competitive Positioning

| Feature                        | Kong  | Tyk   | KrakenD | APISIX | CortexAPI |
|--------------------------------|-------|-------|---------|--------|-----------|
| High-performance proxy         | Yes   | Yes   | Yes     | Yes    | Yes       |
| Auto-docs from live traffic    | No    | No    | No      | No     | **Yes**   |
| Anomaly detection (built-in)   | No    | No    | No      | No     | **Yes**   |
| Adaptive rate limiting         | No    | No    | No      | No     | **Yes**   |
| Zero-config setup              | No    | No    | Partial | No     | **Yes**   |
| Single binary                  | No    | No    | Yes     | No     | **Yes**   |
| Embedded DB (no Postgres/Cassandra) | No | No  | Yes     | No     | **Yes**   |
| Beautiful dashboard            | Yes   | Yes   | No      | Yes    | **Yes**   |

---

## Demo Script (for portfolio/interviews)

1. "Let me show you CortexAPI. I'll set up an API gateway with zero config."
2. Start gateway with `docker compose up` — one command
3. Add a route via dashboard: `POST /api/users → http://upstream:3000`
4. Send 100 requests with `hey` — show real-time analytics updating
5. Open Auto-Docs tab: "The gateway analyzed my traffic and generated this complete API documentation — I never wrote a single line of OpenAPI YAML."
6. Show anomaly detection: fire a burst of 500 requests → anomaly detected within seconds, Slack alert sent
7. Show adaptive rate limiting: "This consumer normally does 50 req/min. The gateway learned that and set the limit to 75. When I tried to burst 200, it throttled intelligently."
8. Show Prometheus metrics: "Fully observable, Grafana-ready."
9. "All of this in a single Go binary under 100MB of memory."

---

## Success Metrics (Portfolio Impact)

- Auto-docs feature is genuinely novel — no competitor does this
- Pure Go Isolation Forest demonstrates algorithm implementation skills
- 30K+ req/s benchmark proves production-grade performance
- Clean codebase with separation: proxy / AI / admin / dashboard
- Single `docker compose up` to run everything
- Can explain distributed systems concepts: rate limiting algorithms, anomaly detection, schema inference
