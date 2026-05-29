# Orders API — Russ Bassett Corporation

A secure, lightweight RESTful API for managing project orders, built in Go using only the standard library (`net/http`, `encoding/json`, `crypto/rand`). Requires **Go 1.22+**.

---

## Table of Contents

- [Features](#features)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Running Locally](#running-locally)
- [Running with Docker](#running-with-docker)
- [Authentication](#authentication)
- [API Reference](#api-reference)
- [Running Tests](#running-tests)
- [Environment Variables](#environment-variables)

---

## Features

- Full CRUD for project orders (`POST`, `GET`, `PUT`, `DELETE`)
- List orders with optional status filtering
- Input validation with descriptive error responses
- API key authentication via `X-API-Key` header
- Thread-safe in-memory storage (no database required)
- Zero external dependencies — pure standard library
- Multi-stage Dockerfile for a minimal production image
- Comprehensive unit tests for all endpoints

---

## Project Structure

```
orders-api/
├── main.go                 # Entry point: server setup, routing, middleware wiring
├── go.mod                  # Go module definition
├── Dockerfile              # Multi-stage build
├── docker-compose.yml      # Local Docker Compose config
├── models/
│   └── order.go            # Order domain model and request/response types
├── store/
│   └── store.go            # Thread-safe in-memory order repository
├── handlers/
│   ├── orders.go           # HTTP handlers for all order endpoints
│   └── orders_test.go      # Unit tests for all handlers
└── middleware/
    └── auth.go             # API key authentication middleware
```

---

## Prerequisites

- [Go 1.22+](https://go.dev/dl/)  *(for standard-library routing with `PathValue`)*
- [Docker](https://docs.docker.com/get-docker/) *(optional, for containerised runs)*

---

## Running Locally

```bash
# Clone the repository
git clone https://github.com/sbaniya091/orders-api.git
cd orders-api

# Run the server (uses default API key: russ-bassett-secret-key)
go run .

# Override API key or port
API_KEY=my-secret PORT=9090 go run .
```

The server starts on `http://localhost:8080` by default.

---

## Running with Docker

### Using Docker Compose (recommended)

```bash
docker compose up --build
```

### Using Docker directly

```bash
# Build the image
docker build -t orders-api .

# Run the container
docker run -p 8080:8080 \
  -e API_KEY=russ-bassett-secret-key \
  orders-api
```

---

## Authentication

All endpoints require the `X-API-Key` header.

```
X-API-Key: russ-bassett-secret-key
```

Requests without a valid key receive `401 Unauthorized`:

```json
{ "error": "unauthorized: missing or invalid X-API-Key header" }
```

---

## API Reference

### Order Model

| Field           | Type   | Description                                      |
|-----------------|--------|--------------------------------------------------|
| `id`            | string | UUID v4 — auto-generated                         |
| `client_name`   | string | Name of the client placing the order             |
| `project_type`  | string | Type of project (e.g. "Console System", "Rack")  |
| `status`        | enum   | `Pending` \| `In Progress` \| `Completed`        |
| `delivery_date` | string | Target delivery date — ISO 8601 (`YYYY-MM-DD`)   |
| `created_at`    | string | UTC timestamp — set on creation                  |
| `updated_at`    | string | UTC timestamp — updated on every change          |

---

### POST /orders — Create an order

**Request**

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -H "X-API-Key: russ-bassett-secret-key" \
  -d '{
    "client_name":  "Acme Corp",
    "project_type": "Console System",
    "status":       "Pending",
    "delivery_date":"2025-12-31"
  }'
```

**Response** `201 Created`

```json
{
  "id":            "3f2a1b4c-...",
  "client_name":   "Acme Corp",
  "project_type":  "Console System",
  "status":        "Pending",
  "delivery_date": "2025-12-31T00:00:00Z",
  "created_at":    "2025-05-28T14:00:00Z",
  "updated_at":    "2025-05-28T14:00:00Z"
}
```

| Field          | Required | Notes                                              |
|----------------|----------|----------------------------------------------------|
| `client_name`  | Yes      |                                                    |
| `project_type` | Yes      |                                                    |
| `delivery_date`| Yes      | Format: `YYYY-MM-DD`                               |
| `status`       | No       | Defaults to `Pending` when omitted                 |

---

### GET /orders — List all orders

```bash
# All orders
curl http://localhost:8080/orders \
  -H "X-API-Key: russ-bassett-secret-key"

# Filter by status
curl "http://localhost:8080/orders?status=In%20Progress" \
  -H "X-API-Key: russ-bassett-secret-key"
```

**Response** `200 OK` — JSON array (empty array when no orders match)

---

### GET /orders/{id} — Retrieve an order

```bash
curl http://localhost:8080/orders/3f2a1b4c-... \
  -H "X-API-Key: russ-bassett-secret-key"
```

**Responses**
- `200 OK` — order JSON
- `404 Not Found` — `{ "error": "order not found" }`

---

### PUT /orders/{id} — Update an order

All fields are optional. Only supplied fields are changed (partial update semantics).

```bash
curl -X PUT http://localhost:8080/orders/3f2a1b4c-... \
  -H "Content-Type: application/json" \
  -H "X-API-Key: russ-bassett-secret-key" \
  -d '{ "status": "In Progress", "delivery_date": "2026-03-01" }'
```

**Responses**
- `200 OK` — updated order JSON
- `400 Bad Request` — validation failure
- `404 Not Found`

---

### DELETE /orders/{id} — Delete an order

```bash
curl -X DELETE http://localhost:8080/orders/3f2a1b4c-... \
  -H "X-API-Key: russ-bassett-secret-key"
```

**Responses**
- `204 No Content` — deleted successfully
- `404 Not Found`

---

### Error Response Format

All errors use a consistent envelope:

```json
{ "error": "descriptive error message here" }
```

---

## Running Tests

```bash
go test ./...
```

Expected output:

```
ok  github.com/sbaniya091/orders-api/handlers   0.XXXs
```

Run with verbose output to see each test case:

```bash
go test ./... -v
```

---

## Environment Variables

| Variable  | Default                    | Description                      |
|-----------|----------------------------|----------------------------------|
| `PORT`    | `8080`                     | TCP port the server listens on   |
| `API_KEY` | `russ-bassett-secret-key`  | Required `X-API-Key` header value|

> **Note:** Change `API_KEY` to a strong secret value in any non-local deployment.
