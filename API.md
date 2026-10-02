# Distributed Tracing System — API Documentation

This document covers every HTTP endpoint exposed by the three public-facing services in this system.

---

## Base URLs

| Service       | Base URL                  | Purpose                                    |
|---------------|---------------------------|--------------------------------------------|
| API Gateway   | `http://localhost:3001`   | Entry point — accepts transfer requests    |
| Collector     | `http://localhost:4317`   | Write-only — receives spans from services  |
| Query API     | `http://localhost:8080`   | Read-only — serves the React dashboard     |

---

## 1. API Gateway

The API Gateway is the client-facing entry point. It receives transfer requests, generates a `trace_id`, orchestrates calls to Auth → Account → Transaction services, and emits its own root span.

### `POST /transfer`

Initiates a banking transfer between two users.

**Request Body**

```json
{
  "from":   "acc_001",
  "to":     "acc_002",
  "amount": 5000
}
```

| Field    | Type     | Required | Description                        |
|----------|----------|----------|------------------------------------|
| `from`   | `string` | ✅       | Sender's account / user ID         |
| `to`     | `string` | ✅       | Receiver's account / user ID       |
| `amount` | `int32`  | ✅       | Amount to transfer (integer units) |

**Success Response — `200 OK`**

```json
{
  "trace_id": "a3f1c2d4-...",
  "message":  "Transfer successful",
  "amount":   5000
}
```

**Error Responses**

| Status | Condition                                      | Body                                    |
|--------|------------------------------------------------|-----------------------------------------|
| `400`  | Invalid request body                           | `{"error": "Invalid request body"}`     |
| `400`  | Auth service rejected the user                 | `{"error": "Authentication failed"}`    |
| `400`  | Sender has insufficient funds                  | `{"error": "Insufficient funds"}`       |
| `400`  | Transfer execution failed                      | `{"error": "Transfer failed"}`          |
| `500`  | Could not reach Auth Service                   | `{"error": "Unable to connect to authentication service"}` |
| `500`  | Could not reach Account Service                | `{"error": "Could not connect to account service"}` |
| `500`  | Could not reach Transaction Service            | `{"error": "Failed to connect to transaction service"}` |

> [!NOTE]
> Every successful request produces **5 spans** in TimescaleDB, all sharing the same `trace_id` returned in the response body. You can use this `trace_id` to look up the full waterfall in the Query API.

---

## 2. Collector Service

The Collector is a **write-only** internal service. Microservices call it directly after completing their work to record their span. It is not meant to be called by clients or the dashboard.

### `POST /api/v1/collect`

Receives and persists a single span to TimescaleDB.

**Request Body**

```json
{
  "span_id":        "span_4f8a9b2c",
  "trace_id":       "a3f1c2d4-...",
  "parent_span_id": "span_001",
  "service_name":   "auth-service",
  "operation_name": "VerifyUser",
  "start_time":     "2026-09-28T10:00:00.000Z",
  "end_time":       "2026-09-28T10:00:00.095Z",
  "duration_ms":    95,
  "status":         "OK",
  "error_message":  "",
  "http_method":    "",
  "http_status":    0
}
```

| Field            | Type      | Required | Description                                             |
|------------------|-----------|----------|---------------------------------------------------------|
| `span_id`        | `string`  | ✅       | Unique ID for this span                                 |
| `trace_id`       | `string`  | ✅       | Shared ID grouping all spans for one request            |
| `parent_span_id` | `string`  | ❌       | ID of the calling service's span. `null` for root span |
| `service_name`   | `string`  | ✅       | Name of the emitting service                            |
| `operation_name` | `string`  | ✅       | Name of the operation (e.g. `"VerifyUser"`)             |
| `start_time`     | `RFC3339` | ✅       | When the operation started                              |
| `end_time`       | `RFC3339` | ✅       | When the operation finished                             |
| `duration_ms`    | `int64`   | ✅       | Total duration in milliseconds                          |
| `status`         | `string`  | ✅       | One of: `"OK"`, `"ERROR"`, `"TIMEOUT"`                 |
| `error_message`  | `string`  | ❌       | Error detail, empty string if none                      |
| `http_method`    | `string`  | ❌       | HTTP method (API Gateway only, e.g. `"POST"`)           |
| `http_status`    | `int`     | ❌       | HTTP status code (API Gateway only, e.g. `200`)         |

**Success Response — `201 Created`**

Returns the span object that was just inserted.

**Error Responses**

| Status | Condition                        | Body                                                              |
|--------|----------------------------------|-------------------------------------------------------------------|
| `400`  | Malformed JSON body              | `{"error": "Invalid request body", "code": "INVALID_REQUEST"}`   |
| `500`  | Database insertion failed        | `{"error": "Failed to insert span", "code": "INSERTION_FAILED"}` |

---

### `GET /api/v1/health`

Health check for the Collector Service.

**Response — `200 OK`**

```json
{ "status": "ok" }
```

---

## 3. Query API

The Query API is a **read-only** service consumed by the React dashboard. It provides trace lookups, span trees, and aggregated statistics.

---

### Traces

#### `GET /api/v1/traces`

Returns a paginated list of traces, with optional filters.

**Query Parameters**

| Parameter | Type       | Description                                              |
|-----------|------------|----------------------------------------------------------|
| `status`  | `string`   | Filter by status: `OK`, `ERROR`, or `TIMEOUT`            |
| `service` | `string`   | Filter by root service name (e.g. `"api-gateway"`)       |
| `from`    | `RFC3339`  | Filter traces that started on or after this timestamp    |
| `to`      | `RFC3339`  | Filter traces that started on or before this timestamp   |
| `page`    | `int`      | Page number for pagination (default: `1`)                |
| `limit`   | `int`      | Number of results per page (default: `20`)               |

**Example Request**

```
GET /api/v1/traces?status=ERROR&limit=10&page=1
```

**Success Response — `200 OK`**

```json
{
  "total": 84,
  "traces": [
    {
      "trace_id":       "a3f1c2d4-...",
      "root_service":   "api-gateway",
      "total_duration": 450,
      "span_count":     5,
      "status":         "OK",
      "started_at":     "2026-09-28T10:00:00Z"
    }
  ]
}
```

**Error Responses**

| Status | Condition               | Body                                                           |
|--------|-------------------------|----------------------------------------------------------------|
| `400`  | Invalid query parameter | `{"error": "Invalid search parameter", "code": "INVALID_REQUEST"}` |
| `500`  | Database query failed   | `{"error": "Failed to retrieve traces", "code": "QUERY_FAILED"}` |

---

#### `GET /api/v1/traces/:id`

Returns a full trace object with all spans structured as a **nested tree** (used by the waterfall view).

**Path Parameter**

| Parameter | Type     | Description       |
|-----------|----------|-------------------|
| `id`      | `string` | The `trace_id`    |

**Success Response — `200 OK`**

```json
{
  "trace_id":       "a3f1c2d4-...",
  "root_service":   "api-gateway",
  "total_duration": 450,
  "span_count":     5,
  "status":         "OK",
  "started_at":     "2026-09-28T10:00:00Z",
  "spans": [
    {
      "span_id":        "span_001",
      "trace_id":       "a3f1c2d4-...",
      "parent_span_id": null,
      "service_name":   "api-gateway",
      "operation_name": "POST /transfer",
      "start_time":     "2026-09-28T10:00:00Z",
      "end_time":       "2026-09-28T10:00:00.450Z",
      "duration_ms":    450,
      "status":         "OK",
      "error_message":  "",
      "http_method":    "POST",
      "http_status":    200,
      "children": [
        {
          "span_id":        "span_002",
          "service_name":   "auth-service",
          "operation_name": "VerifyUser",
          "duration_ms":    95,
          "status":         "OK",
          "children": []
        }
      ]
    }
  ]
}
```

**Error Responses**

| Status | Condition             | Body                                                              |
|--------|-----------------------|-------------------------------------------------------------------|
| `404`  | `trace_id` not found  | `{"error": "Trace not found", "code": "NOT_FOUND"}`              |
| `500`  | Database query failed | `{"error": "Failed to retrieve span", "code": "INTERNAL_SERVER_ERROR"}` |

---

#### `GET /api/v1/traces/:id/spans`

Returns a **flat array** of all spans for a trace in time order. Useful for table views and debugging.

**Path Parameter**

| Parameter | Type     | Description    |
|-----------|----------|----------------|
| `id`      | `string` | The `trace_id` |

**Success Response — `200 OK`**

```json
{
  "trace_id": "a3f1c2d4-...",
  "spans": [
    {
      "span_id":        "span_001",
      "service_name":   "api-gateway",
      "operation_name": "POST /transfer",
      "duration_ms":    450,
      "status":         "OK"
    },
    {
      "span_id":        "span_002",
      "service_name":   "auth-service",
      "operation_name": "VerifyUser",
      "duration_ms":    95,
      "status":         "OK"
    }
  ]
}
```

**Error Responses**

| Status | Condition             | Body                                                               |
|--------|-----------------------|--------------------------------------------------------------------|
| `404`  | `trace_id` not found  | `{"error": "Trace not found", "code": "NOT_FOUND"}`               |
| `500`  | Database query failed | `{"error": "Failed to retrieve spans", "code": "INTERNAL_SERVER_ERROR"}` |

---

### Stats

#### `GET /api/v1/stats/summary`

Returns high-level aggregated statistics across all traces.

**Success Response — `200 OK`**

```json
{
  "total_traces":   10432,
  "total_spans":    51234,
  "avg_duration_ms": 312,
  "error_rate":     8
}
```

| Field             | Type  | Description                           |
|-------------------|-------|---------------------------------------|
| `total_traces`    | `int` | Total number of traces recorded       |
| `total_spans`     | `int` | Total number of spans recorded        |
| `avg_duration_ms` | `int` | Average trace duration in ms          |
| `error_rate`      | `int` | Percentage of traces with ERROR status |

**Error Response**

| Status | Condition             | Body                                                                 |
|--------|-----------------------|----------------------------------------------------------------------|
| `500`  | Database query failed | `{"error": "Failed to retrieve summary", "code": "INTERNAL_SERVER_ERROR"}` |

---

#### `GET /api/v1/stats/service`

Returns a per-service breakdown of span counts, average duration, and error counts.

**Success Response — `200 OK`**

```json
[
  {
    "service_name":    "transaction-service",
    "span_count":      10432,
    "avg_duration_ms": 380,
    "error_count":     12
  },
  {
    "service_name":    "auth-service",
    "span_count":      10432,
    "avg_duration_ms": 95,
    "error_count":     87
  }
]
```

**Error Response**

| Status | Condition             | Body                                                                          |
|--------|-----------------------|-------------------------------------------------------------------------------|
| `500`  | Database query failed | `{"error": "Failed to retrieve service summary", "code": "INTERNAL_SERVER_ERROR"}` |

---

#### `GET /api/v1/stats/errors`

Returns error counts grouped by hour, useful for charting error spikes over time.

**Success Response — `200 OK`**

```json
[
  {
    "hour":       "2026-09-28T10:00:00Z",
    "time_count": 34
  },
  {
    "hour":       "2026-09-28T11:00:00Z",
    "time_count": 12
  }
]
```

**Error Response**

| Status | Condition             | Body                                                                       |
|--------|-----------------------|----------------------------------------------------------------------------|
| `500`  | Database query failed | `{"error": "Failed to retrieve hourly stats", "code": "INTERNAL_SERVER_ERROR"}` |

---

## Status Codes Reference

| Value     | Meaning                                        |
|-----------|------------------------------------------------|
| `OK`      | Operation completed successfully               |
| `ERROR`   | Operation failed (e.g. auth failure, DB error) |
| `TIMEOUT` | Operation exceeded its time budget             |

---

## gRPC Services (Internal)

These services are **not exposed over HTTP** — they communicate internally over gRPC on the following ports. They are documented here for reference.

| Service              | Port    | RPC Method        | Called By          |
|----------------------|---------|-------------------|--------------------|
| Auth Service         | `:50054`| `VerifyUser`      | API Gateway        |
| Account Service      | `:50053`| `CheckBalance`    | API Gateway        |
| Transaction Service  | `:50052`| `ExecuteTransfer` | API Gateway        |
| Notification Service | `:50051`| `SendAlert`       | Transaction Service|

See [`services/proto/banking.proto`](./services/proto/banking.proto) for the full gRPC contract definitions.
