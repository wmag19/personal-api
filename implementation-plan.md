# Fitness Metrics API v1 Implementation Plan

## Goal and scope

Build a development-only, single-user fitness metrics API. The first release is
limited to reliable Daily Record writes and reads.

Out of scope: habits, functional UI work, Grafana, aggregations, CLI tooling,
authentication, deletion, and field-clearing behavior.

The v1 Metric Value catalog is fixed: `weight_kg`, `muscle_mass_kg`, `steps`,
and `sleep_score`. Adding another metric requires a deliberate schema and
contract change.

## HTTP API

### Routes

- `POST /api/v1/metrics`
- `GET /api/v1/metrics?from=YYYY-MM-DD&to=YYYY-MM-DD`

All dates use UTC and the `YYYY-MM-DD` format. `record_date` identifies the UTC
calendar day a value was observed, so historical records can be added later. An
omitted `record_date` in a POST request defaults to the current UTC date. Future
dates are rejected with `422`; all valid non-future historical dates are
accepted.

### POST daily record

`POST /api/v1/metrics` atomically upserts the Daily Record identified by
`record_date`. It always returns `200 OK` with the complete post-merge record.
Values observed at different times on that date merge into the same Daily
Record.

Supported request fields:

```json
{
  "record_date": "2026-09-29",
  "weight_kg": 82.4,
  "muscle_mass_kg": 38.1,
  "steps": 10000,
  "sleep_score": 85
}
```

Partial-update rules:

- Omitted Metric Value fields preserve their existing stored value.
- Explicit `null` values are rejected.
- A request must include at least one metric field.
- No deletion or individual field-clearing behavior is available in v1.
- Corrections replace the current Metric Value. The API retains `updated_at` but
  does not retain amendment history.
- Metric Values have no source or measurement-method metadata. Record a metric
  consistently with the same device or method when its trend comparability
  matters.
- A sleep score belongs to the Daily Record for the date reported by its source;
  clients must apply one source-date convention consistently.

Validation:

- `weight_kg` and `muscle_mass_kg` are positive JSON numbers with at most two
  decimal places.
- `steps` is an integer from `0` through `2147483647`.
- `sleep_score` is an integer from `0` through `100`.
- Bodies are limited to 16 KiB.
- Reject malformed JSON, unknown fields, trailing JSON values, and explicit
  `null` values.

### GET Daily Record range

`GET /api/v1/metrics` requires inclusive `from` and `to` dates.

- The maximum range is 366 days.
- Return only stored records, ordered by ascending `record_date`.
- Return `[]` when no records match.
- Return `400` for missing, malformed, reversed, or oversized ranges.

### Responses and errors

Metric responses always include every metric key. Missing stored values are
returned as `null`; an explicit zero step count is returned as `0`.

Use structured JSON errors:

```json
{
  "error": {
    "code": "invalid_metric",
    "message": "weight must be greater than zero",
    "fields": {
      "weight": "must be greater than zero"
    }
  }
}
```

- Use `400` for malformed requests and invalid range parameters.
- Use `422` for syntactically valid requests that fail metric validation.
- Use `500` only for unexpected storage or server failures.

## Database and migrations

- Rewrite the existing initial Goose migration as the v1 schema baseline.
- This is a development-only reset: developers reset their local database
  rather than migrate from the incomplete current schema.
- Keep one unique daily record per UTC `record_date`.
- Store `weight_kg` and `muscle_mass_kg` as `NUMERIC(6,2)`.
- Store `steps` as PostgreSQL `INTEGER`.
- Store `sleep_score` as a checked integer from `0` through `100`.
- Retain nullable metric columns to support partial daily records.
- Add and return `created_at` and `updated_at`; update `updated_at` on every
  successful upsert.
- Add SQLC queries for atomic partial upsert and bounded date-range reads.

Use Goose embedded in the API process:

1. Retry the database connection for up to 60 seconds.
2. Run embedded migrations once connected.
3. Exit with an error if migrations fail.

The first release assumes a single API replica starts at a time. Add migration
locking before scaling to multiple replicas.

Commit SQLC-generated Go files. Pin and document the SQLC version and
generation command, then verify generated-code drift in CI.

## Runtime and operations

- Add a multi-stage Docker image for the API.
- Add an `app` service to Docker Compose.
- Keep PostgreSQL internal to the Compose network; do not publish its port.
- Bind the development API publicly on all host interfaces. It is intentionally
  development-only and unauthenticated.
- Read configuration from environment variables.
- Treat `.env` as an optional local-development convenience.
- Commit `.env.example` but do not commit credentials or secret defaults.

Expose:

- `GET /healthz` for unconditional process liveness.
- `GET /readyz` for a bounded database readiness ping.
- `GET /health` as a backward-compatible health alias.

Use JSON `slog` request logs containing request ID, method, path, status, and
duration. Do not log metric values or request bodies.

Support graceful shutdown on `SIGINT` and `SIGTERM`: stop accepting new work,
allow up to 10 seconds for in-flight requests, then close the database pool.

Configure HTTP server timeouts:

- Read-header timeout: 5 seconds
- Read timeout: 10 seconds
- Write timeout: 15 seconds
- Idle timeout: 60 seconds

## Tests, CI, and documentation

- Replace the current minimal handler test with table-driven tests for valid
  writes, partial updates, strict JSON parsing, validation, range behavior,
  errors, and response shapes.
- Add Testcontainers PostgreSQL integration tests that run real Goose
  migrations and verify constraints, SQL queries, and upsert behavior.
- Add GitHub Actions for pushes and pull requests that run:
  - `gofmt` verification
  - `go vet ./...`
  - `go test ./...`
  - SQLC generated-code drift verification
- Document the API contract, request/response/error examples, configuration,
  Compose startup, migrations, reset workflow, and development-only exposure
  in the README.
- Defer OpenAPI until a generated client or functional UI requires it.
