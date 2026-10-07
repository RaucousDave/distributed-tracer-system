# Distributed Tracer

A distributed tracing system built from scratch, modeled on Jaeger and Zipkin. A sample banking app (API gateway plus four gRPC microservices) emits spans to a collector, stores them in TimescaleDB hosted on Neon, and serves them through a query API to a React dashboard with trace waterfalls and stats.

## How it works

```
Client
  |
  v
API Gateway (:3001) --gRPC--> auth (:50054) -> account (:50053)
                              -> transaction (:50052) -> notification (:50051)
  |  each service emits spans via REST
  v
Collector (:4317) --> Neon Postgres (:5432 logical, connection string based)
  |
  v
Query API (:8080) --> React dashboard (:3000)
```

One `POST /transfer` produces up to 6 spans sharing one `trace_id`: gateway root, auth, account, transaction, and two notifications. Auth fails 10 percent of the time on purpose; account, notification, and transaction fail 5 percent each, so the dashboard has real error traces to show.

## Services and ports (local)

| Service | Port | Speaks |
|---|---|---|
| Frontend dashboard | 3000 | Browser |
| API gateway | 3001 | REST in, gRPC out |
| Query API | 8080 | REST |
| Collector | 4317 | REST |
| Auth / account / transaction / notification | 50054 / 50053 / 50052 / 50051 | gRPC (internal) |

The database is Neon (hosted). Nothing runs in Docker.

## Prerequisites

- Go 1.22+
- Node.js LTS
- `psql` (or use the Neon SQL editor in the browser)
- Ports 3000, 3001, 4317, 50051-50054, 8080 free
- A Neon project with a `tracing` database (already set up)

## Setup

### 1. Database migration

Run once against your Neon database. The migration creates the `spans` table, creates the hypertable when the TimescaleDB extension is present, and skips it on plain Postgres where the indexes are enough.

```bash
psql "postgres://<user>:<password>@<host>/tracing?sslmode=require" < migrations/001_create_migrations.sql
```

Verify:

```bash
psql "postgres://<user>:<password>@<host>/tracing?sslmode=require" -c "SELECT count(*) FROM spans;"
```

### 2. Environment

The Go services read `DATABASE_URL` from the environment (each service also loads its local `.env` file if present). Point it at Neon. Note `sslmode=require`: Neon refuses non-SSL connections.

Windows PowerShell:

```powershell
$env:DATABASE_URL="postgres://<user>:<password>@<host>/tracing?sslmode=require"
```

### 3. Run the backend

One terminal per service, in this order. The gateway goes last since it dials the others.

```bash
# collector (needs DATABASE_URL)
cd collector && go run .
# query API (needs DATABASE_URL)
cd query-api && go run .
# banking services (no DB needed, they call the collector)
cd services/notification-service && go run .
cd services/transaction-service && go run .
cd services/account-service && go run .
cd services/auth-service && go run .
# gateway last
cd services/api-gateway && go run .
```

Each service directory has an `.air.toml`, so `air` gives hot reload where installed. On Windows, if `air` reports `tmp\main.exe` as not recognized, the build failed first: run `go build ./...` in that service directory to see the real compiler error.

Service to service addresses default to `localhost` (`AUTH_ADDR`, `ACCOUNT_ADDR`, `TRANSACTION_ADDR`, `NOTIFICATION_ADDR`, `COLLECTOR_URL`), so no extra config is needed for local runs.

### 4. Run the frontend

```bash
cd frontend
npm install
npm run dev
```

Vite serves on `:3000` and proxies `/api` to `localhost:8080`, so the dashboard works against the local query API with no extra setup. Production builds use `VITE_API_URL` (see `src/api/client.ts`), defaulting to `http://localhost:8080/api/v1`.

### 5. Fire a transfer

```bash
curl -X POST http://localhost:3001/api/v1/transfer \
  -H "Content-Type: application/json" \
  -d '{"from":"acc_003","to":"acc_004","amount":8000}'
```

Response looks like:

```json
{ "trace_id": "62d50171-...", "message": "Transfer successful", "amount": 8000 }
```

Amounts above 10000 return `400 Insufficient funds` (the demo balance is fixed).

## Testing walkthrough

1. Start every service above and the frontend.
2. Send a few transfers under 10000, one over 10000, and several repeats (auth fails randomly, so repeats surface `ERROR` traces).
3. Open http://localhost:3000:
   - Stats shows totals, average duration, error rate, slowest services (transaction should lead).
   - Traces lists each transfer with root service, duration, span count, and status. Partial traces show `unknown` root; those are failed transfers that never emitted a gateway span, which is expected.
   - Open a healthy trace: 1 root with auth, account, and transaction beneath it, notifications nested under transaction.
4. Query API directly:

```bash
curl "http://localhost:8080/api/v1/traces?limit=5"
curl http://localhost:8080/api/v1/traces/<trace_id>
curl http://localhost:8080/api/v1/stats/summary
```

Full endpoint reference lives in [API.md](./API.md). Design tokens and page specs live in [frontend/design.md](./frontend/design.md). Animation audit plans live in [frontend/plans/](./frontend/plans/).

## Deploying (free tier)

Recommended split, all free:

| Piece | Where | Plan |
|---|---|---|
| Frontend | Vercel | Free static hosting, set `VITE_API_URL` to the deployed query API URL at build time |
| Gateway, collector, query API | Render | Free web services from this repo (native Go runtime, no Dockerfile needed), set `DATABASE_URL` and the `*_ADDR` / `COLLECTOR_URL` vars per service |
| Auth, account, transaction, notification | Render | Free private services so gRPC stays on Render's private network |
| Database | Neon | Already hosted, free tier |

Notes:

- Render free services sleep after inactivity, so the first request after idle takes a while to wake. Fine for a demo, not for production.
- The gateway and query API need public URLs; the four gRPC services and the collector only need to be reachable by the other services, so deploy those as private services.
- Internal addresses must use Render hostnames (e.g. `AUTH_ADDR=auth-service:50054`, `COLLECTOR_URL=http://collector:4317/api/v1/collect`), not `localhost`.
- The migration runs unchanged against Neon. The hypertable step applies itself only when the TimescaleDB extension is present.

## Project layout

```
collector/            write path: POST /api/v1/collect -> Neon
query-api/            read path: traces, trace tree, flat spans, stats
services/
  api-gateway/        REST entry: POST /api/v1/transfer, fans out over gRPC
  auth-service/       VerifyUser, 10 percent random failures
  account-service/    CheckBalance, fixed 10000 demo balance
  transaction-service/ ExecuteTransfer, slow by design, calls notification twice
  notification-service/ SendAlert
  utils/              span type plus fire and forget collector emitter
  proto/              shared gRPC contracts (banking.proto)
frontend/             Vite + React 19 + TanStack Query dashboard
migrations/           spans table schema (Timescale-aware, plain Postgres safe)
```

## Troubleshooting

- **Dashboard empty after a transfer.** Span emission is async fire and forget. Wait a second and refresh. If still empty, check the collector logs and confirm `COLLECTOR_URL` reaches it.
- **`400` with a success looking body.** Fixed: the gateway used to write the error response but return nil, so the handler kept going and overwrote the body. Helpers now return sentinel errors and the handler halts.
- **`500` on `stats/summary`.** Was a scan mismatch: the query returned a decimal error rate into an int field. The query now returns percent as int.
- **Neon connection refused.** Neon requires SSL. Use `sslmode=require` in `DATABASE_URL`, not `disable`.
- **Collector `DATABASE_URL`.** Local format is `postgres://tracer:secret@localhost:5432/...` only if you self-host Postgres; against Neon use your project connection string with `sslmode=require`.
