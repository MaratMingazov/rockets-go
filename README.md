# Rockets (Go) 🚀

![UI](docs/UI.png)

**[Live demo](https://maratmingazov.github.io/rockets-go/)** — the same Go handlers compiled to WebAssembly: they run in your browser,
with in-memory storage instead of PostgreSQL.

A Go service that consumes rocket state-change messages — which arrive **out of order** and **at least once** — and
exposes the current state of every rocket through a REST API.

It is a port of the [Kotlin / Spring Boot version](../rockets) of the same challenge, written to learn Go: the behaviour
and the API are the same, the code follows Go idioms instead of Spring's.

## Quick start

**Prerequisites:** Docker with Compose v2. Go 1.27+ only to run the service or the tests outside Docker.

**1. Start PostgreSQL, the service and monitoring — from a clean state**

```bash
make down && docker compose down -v      # remove containers and the database volume of a previous run
make up                                  # build the image, start postgres, app, prometheus, grafana
```

Or run the service on the host and only the infrastructure in Docker:

```bash
make db-up                               # postgres, prometheus, grafana
make run                                 # go run ./cmd/rockets with DATABASE_URL from the Makefile
```

The service listens on **http://localhost:8088**.

**2. Run the test program**

```bash
task/darwin_arm64/rockets launch "http://localhost:8088/messages"                 # as in the task: default values
task/darwin_arm64/rockets launch "http://localhost:8088/messages" -m 5000         # a quick run
task/darwin_arm64/rockets launch "http://localhost:8088/messages" -c 25           # 25 concurrent workers
```

By default it sends 100 000 messages with 3 concurrent workers and no delay. The messages come from a fixed seed, so
**clear the database before each run** (`docker compose down -v`), otherwise every message is a duplicate.
On macOS, if the binary is killed immediately: `xattr -d com.apple.quarantine task/darwin_arm64/rockets`.

**3. Look at the rockets**

```bash
curl -s localhost:8088/rockets                                          # all rockets, newest launch first
curl -s 'localhost:8088/rockets?sort=speed&order=desc'                  # fastest first
curl -s 'localhost:8088/rockets?status=LAUNCHED&minSpeed=10000'         # fast rockets still flying
curl -s localhost:8088/rockets/<channel>                                # one rocket (channel from the list above)
```

**4. Watch it**

- Grafana: http://localhost:3000/d/rockets — throughput, latency percentiles, errors, connection pool, goroutines
  (no login; local use only).
- Prometheus: http://localhost:9090/targets — the service must be `UP`.

**5. Stop**

```bash
make down                    # keep the database volume
docker compose down -v       # also delete the data
```

## API

| Method | Path | Purpose | Success | Errors |
|---|---|---|---|---|
| `POST` | `/messages` | Receive a rocket message (used by the test program) | `202` | `400`, `500` |
| `GET` | `/rockets/{channel}` | Current state of one rocket (`404` if unknown or not launched yet) | `200` | `400`, `404` |
| `GET` | `/rockets` | All rockets, sorted and filtered | `200` | `400` |
| `GET` | `/health` | Health check | `200` | |
| `GET` | `/metrics` | Metrics for Prometheus | `200` | |

`GET /rockets` parameters: `sort` = `speed` | `type` | `mission` | `status` | `launchedAt` (default),
`order` = `asc` | `desc` (default), `status` = `LAUNCHED` | `EXPLODED`, `minSpeed` / `maxSpeed` (inclusive).

All API errors are returned as [RFC 9457 Problem Details](https://www.rfc-editor.org/rfc/rfc9457)
(`application/problem+json`):

```json
{ "type": "about:blank", "title": "Bad Request", "status": 400,
  "detail": "\"sort\" must be one of speed, type, mission, status, launchedAt, was \"name\"",
  "instance": "/rockets" }
```

A panic in a handler is turned into the same `500` Problem Details (`"Internal error"`), with the stack trace in the
log only.

## Architecture

![Architecture](docs/Architecture.jpg)

One stateless service in front of PostgreSQL. All state lives in the database, so the service can be restarted
or run as several instances (see [Scaling](#scaling)).

How it works, and why:
- every message is stored in an **event log** (`rocket_events`) and applied to the rocket's state strictly in
  `messageNumber` order, tracked by a per-rocket **cursor** (`last_applied_message_number`): early messages wait for
  the gap to be filled, duplicates are dropped;
- concurrent requests for the same rocket are serialised by a **PostgreSQL row lock** (`SELECT ... FOR UPDATE`);
  different rockets run in parallel. Without the lock two transactions miss each other's inserts and a message stays
  unapplied — the concurrency test fails in every run when the lock is removed;
- processing is **synchronous, in one transaction**: `202 Accepted` is returned only after `COMMIT`, so together with
  the sender's redelivery on non-2xx it gives at-least-once end to end.

Stack: Go 1.27 standard library (`net/http`, `encoding/json`, `log`), PostgreSQL 17 via `pgx/v5` + `pgxpool`,
migrations with `goose` embedded into the binary, `prometheus/client_golang`, tests with `testing` +
`testcontainers-go`. No web framework and no DI container.

### Packages

```
cmd/rockets         wiring: pool, migrations, store, service, HTTP server, graceful shutdown
internal/api        HTTP: routes, request parsing, responses, middleware (recover, metrics)
internal/service    the transaction and the cursor / buffer algorithm
internal/store      SQL (pgx); the same code runs on the pool or inside a transaction
internal/codec      message type + JSON payload ⇄ domain event
internal/domain     Rocket, events, ApplyMessage — plain Go, no HTTP, no SQL
internal/pgmetrics  connection pool metrics for Prometheus
```

Imports only point down: `api` does not know `store`, `domain` depends on nothing. `api` declares the small interfaces
it needs (`MessageReceiver`, `RocketReader`); `main` passes the implementations. Reading starts at
`cmd/rockets/main.go` and `Routes()` in `internal/api/handler.go`.

### Processing a message

```mermaid
sequenceDiagram
    participant C as Test program
    participant API as api.Handler
    participant S as service.Service
    participant DB as PostgreSQL

    C->>API: POST /messages
    API->>API: validate and parse (400 on error)
    API->>S: Receive(ctx, message)
    S->>DB: BEGIN (5 s timeout)
    S->>DB: INSERT rocket (PENDING) ON CONFLICT DO NOTHING
    S->>DB: SELECT rocket FOR UPDATE (waits if another request holds this rocket)
    alt number ≤ cursor
        Note over S: duplicate of an applied message — nothing to write
    else
        S->>DB: INSERT event ON CONFLICT DO NOTHING
        alt already stored
            Note over S: duplicate of a buffered message
        else number > cursor + 1
            Note over S: a gap before it — stays in the buffer
        else number = cursor + 1
            S->>S: apply it in memory
            S->>DB: SELECT buffered events after the cursor
            S->>S: apply them while numbers are consecutive
            S->>DB: UPDATE rocket (state + cursor)
        end
    end
    S->>DB: COMMIT
    API-->>C: 202 Accepted
```

A message that arrives early is only stored; the request that fills the gap applies it.

## Failure handling

The sender redelivers a message until it gets a `2xx`. The service is built so that redelivery is always safe:

- **Atomic.** A message is stored and applied in one transaction. On any error — or a panic, or the 5 s timeout —
  everything is rolled back and the client gets `500`. `202` is sent only after `COMMIT`.
- **Idempotent.** A redelivered message is dropped by the cursor (already applied) or by the primary key (still
  buffered). This also covers the ambiguous cases: committed but the `202` got lost, or the connection dropped during
  `COMMIT`.
- **Nothing is lost while a message is failing.** Later messages of that rocket wait in the buffer behind the gap;
  once the redelivered message succeeds, it fills the gap and applies them.
- **Graceful shutdown.** On `SIGTERM` / `SIGINT` the server stops accepting connections and waits up to 7 s for
  requests in flight (longer than the 5 s transaction timeout, shorter than Docker's 10 s before `SIGKILL`).

## Testing

```bash
go test ./...            # needs a running Docker: testcontainers starts its own PostgreSQL per package
go test -short ./...     # unit and HTTP tests only, no Docker
go test -race ./...      # with the race detector
```

54 test functions (179 cases with subtests), a few seconds:

- **Unit** — the state transition rules (`ApplyMessage`), message parsing and validation, JSON round trip of every
  event type; no HTTP, no database.
- **HTTP** (`httptest`) — the whole router with fake dependencies: `202`, every kind of `400` / `404` / `500` as
  Problem Details, panic → `500`, the metrics a request produces.
- **Integration, real PostgreSQL** — the store's SQL and the service's ordering scenarios (reverse order, a gap filled
  later, duplicates, rollback on error), compared with in-order delivery of the same messages.
- **Concurrency** — 8 goroutines deliver shuffled messages with duplicates for one and for two rockets; the final
  state and the event log must equal in-order delivery. Green under `-race`, red in every run without `FOR UPDATE`.

## Load test

The test program, the service, PostgreSQL and monitoring share one laptop — the numbers are relative.

These runs were made with **the service on the host** (`make run`, pool of 12 connections) and PostgreSQL inside
Docker Desktop's VM, so every SQL statement — about five per message — crosses Docker's port forwarding.
The Kotlin numbers were measured with the service in Compose next to the database, so **they are not directly
comparable**; see the note below the table.

**3 workers (default):**

<p>
  <img src="docs/Load3Workers.png" width="100%" alt="Throughput and latency, 3 workers">
</p>
<p>
  <img src="docs/PgPool3Workers.png" width="49%" alt="Connection pool, 3 workers">
  <img src="docs/Goroutines3Workers.png" width="49%" alt="Goroutines, 3 workers">
</p>

**25 workers:**

<p>
  <img src="docs/Load25Workers.png" width="100%" alt="Throughput and latency, 25 workers">
</p>
<p>
  <img src="docs/PgPool25Workers.png" width="49%" alt="Connection pool, 25 workers">
  <img src="docs/Goroutines25Workers.png" width="49%" alt="Goroutines, 25 workers">
</p>

| | 3 workers (default) | 25 workers |
|---|---|---|
| 100 000 messages in | ~70 s (~1 300 msg/s) | ~40 s (~2 500 msg/s) |
| Latency p50 / p95 / p99 | 1.8 / 3.5 / 4.8 ms | 8.6 / 22.5 / 24.5 ms |
| Connection pool (12): in use | 3 | 12 — saturated for the whole run |
| Goroutines | 16 | ~60 |
| Errors | 0 | 0 |

- **The default load is far from the limits:** three requests at a time, three connections in use, nobody waits.
- **At 25 workers the connection pool is saturated**, as in the Kotlin version: 8× the workers give 1.9× the
  throughput and 5× the p99. Here each connection is held longer because of the network hop to the VM.
- **The network hop dominates.** With the service in Compose next to PostgreSQL, the 25-worker run held about
  5 650 msg/s before it was cut by connection errors (see [Known issues](#known-issues)) — on par with the Kotlin
  version's 5 600 msg/s.

Correctness under load was checked with the race detector: `GOFLAGS=-race make run`, 20 000 messages, 25 workers —
no data races; all 20 000 messages applied, none left in the buffer, no rocket below its launch speed.

## Go vs Kotlin

| | Go | Kotlin / Spring Boot |
|---|---|---|
| Docker image | 21.5 MB (`distroless/static`, one static binary) | 575 MB (JRE + Spring Boot) |
| Web layer | `net/http` + two hand-written middlewares | Spring MVC, `@RestControllerAdvice` |
| Wiring | constructors called in `main` | DI container |
| Transactions | explicit `Begin` / `Commit` / `defer Rollback` | `@Transactional` |
| Migrations | `goose` as a library, SQL embedded with `//go:embed` | Flyway |
| Metrics | own registry, histogram middleware, pool collector | Actuator + Micrometer |
| Errors | values, wrapped with `%w`, mapped to Problem Details in the handler | exceptions, `@ExceptionHandler` |

## Scaling

The service is stateless and serialises per rocket **in the database**, so several instances behind a load balancer
work without changes. Further steps, in the order they pay off — each one triggered by a measurement:

| Step | What | Relieves |
|---|---|---|
| 1. Less work per message | In the common case a transaction runs 5 statements; 3 are enough (don't re-insert an existing rocket row, don't query an empty buffer). | Connections and row locks are held for less time — the only lever for a single rocket's throughput |
| 2. Pool size by experiment | Measure 10 / 20 / 40 connections at the target load; bigger is not automatically better for PostgreSQL | The queue for connections — the first bottleneck above |
| 3. N instances + PgBouncer | Load balancer in front; PgBouncer in transaction mode keeps PostgreSQL's connection count low | Service CPU |
| 4. Reads off the primary | `GET` from a read replica or a short-lived cache | Dashboard reads competing with writes |
| 5. Kafka, partitioned by `channel` | `POST` appends to a topic and returns `202`; one consumer per partition applies a rocket's messages in order without lock waits, and in batches | Write load on the database; accepting messages while the database is down |
| 6. Shard by `channel` | A natural shard key: no transaction spans two rockets | The limits of a single primary |

## Known issues

- **Connection errors at 25 workers with the service in Compose.** After ~40 s at ~5 650 msg/s the test program gets
  `EOF` on `POST /messages`; the requests never reach the handlers (no log lines, no `5xx` in the metrics), the
  service keeps running. Under investigation — the main suspect is Docker Desktop's port forwarding under this
  connection rate.

## Accepted limitations

Left out on purpose in favour of a simpler solution — and what would change the decision:

- **One service, no message broker.** The sender's redelivery already gives at-least-once with this design.
  Kafka pays off when the primary's write throughput becomes the limit (step 5 in [Scaling](#scaling)).
- **No gap timeout.** A message that never arrives holds back the later messages of its rocket. Fine under
  at-least-once; if a sender could lose messages: skip a gap after a timeout (`received_at` is stored) and alert.
- **Invalid messages get `400` and are redelivered forever.** A real integration would park them in a dead-letter
  table and answer `2xx`.
- **The event log grows forever** — partition or archive it by time once it matters.
- **No pagination** on `GET /rockets` — not needed for ~20 rockets; the response object allows adding it.
- **Differences from the Kotlin version:** unknown paths and wrong methods get the `ServeMux` default `404` / `405`
  in `text/plain` (statuses and `Allow` are right); a too large body gets `400`, not `413`; the request
  `Content-Type` is not checked.
- **Pool metrics have averages, not percentiles.** `pgxpool` exposes totals only, so the time to get a connection is
  an average, and the time a connection is held is not measured.
- **No authentication; metrics and Grafana are open.** Local setup; in production: auth at the gateway, a separate
  port for metrics, credentials from a secrets manager.
