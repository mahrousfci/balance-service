# Balance Service

A Golang + PostgreSQL service for processing user balance transactions from third-party providers.

## Architecture

```
cmd/server/main.go          — entrypoint, DB connection, migration runner
internal/
  handler/handler.go        — HTTP routing and request parsing
  service/service.go        — business logic layer
  repository/repository.go  — all database operations
  model/model.go            — shared types
migrations/001_init.sql     — schema + predefined users (id 1, 2, 3)
```

**Database schema:**

| Table          | Purpose                                     |
|----------------|---------------------------------------------|
| `users`        | Stores user balance (non-negative enforced) |
| `transactions` | Idempotency log, unique on `transaction_id` |

Balance updates are done inside a **serializable transaction** with `SELECT … FOR UPDATE` row locking, ensuring correctness under concurrent load (20–30 rps easily handled by pgx connection pool with 50 max connections).

---

## Running

### Prerequisites
- Docker + Docker Compose (v2)

### Start

```bash
docker compose up -d
```

That's it. The service will be available at **http://localhost:8080**.  
Postgres data is persisted in a named Docker volume (`pg_data`).

### Stop

```bash
docker compose down          # keep data
docker compose down -v       # also remove DB volume
```

---

## API

### POST `/user/{userId}/transaction`

Updates a user's balance.

**Headers:**

| Header        | Required | Values                    |
|---------------|----------|---------------------------|
| `Source-Type` | Yes      | `game`, `server`, `payment` |
| `Content-Type`| Yes      | `application/json`        |

**Body:**

```json
{
  "state": "win",
  "amount": "10.15",
  "transactionId": "some-unique-id"
}
```

| Field           | Type   | Notes                                 |
|-----------------|--------|---------------------------------------|
| `state`         | string | `win` (increase) or `lose` (decrease) |
| `amount`        | string | Positive, up to 2 decimal places      |
| `transactionId` | string | Must be globally unique               |

**Responses:**

| Status | Meaning                                  |
|--------|------------------------------------------|
| `200`  | Success (or already-processed duplicate) |
| `400`  | Bad request (invalid fields/headers)     |
| `404`  | User not found                           |
| `422`  | Insufficient balance                     |
| `500`  | Internal error                           |

**Success body:**
```json
{
  "userId": 1,
  "balance": "9.00",
  "message": "ok"
}
```

---

### GET `/user/{userId}/balance`

Returns the current balance.

**Response `200`:**
```json
{
  "userId": 1,
  "balance": "9.00"
}
```

---

## Testing

### Automated smoke tests

```bash
# service must be running first
bash scripts/test.sh
# or against a custom URL:
bash scripts/test.sh http://localhost:8080
```

### Manual curl examples

```bash
# Check balance (users 1, 2, 3 exist by default)
curl http://localhost:8080/user/1/balance

# Win transaction
curl -X POST http://localhost:8080/user/1/transaction \
  -H "Source-Type: game" \
  -H "Content-Type: application/json" \
  -d '{"state":"win","amount":"10.15","transactionId":"tx-001"}'

# Lose transaction
curl -X POST http://localhost:8080/user/1/transaction \
  -H "Source-Type: payment" \
  -H "Content-Type: application/json" \
  -d '{"state":"lose","amount":"1.15","transactionId":"tx-002"}'

# Duplicate (idempotent — returns 200 with "already processed")
curl -X POST http://localhost:8080/user/1/transaction \
  -H "Source-Type: game" \
  -H "Content-Type: application/json" \
  -d '{"state":"win","amount":"10.15","transactionId":"tx-001"}'

# Health check
curl http://localhost:8080/health
```

---

## Design notes

- **Idempotency**: `transaction_id` has a `UNIQUE` constraint. Duplicate requests are detected at the DB level and return `200` (already processed) without re-applying the balance change.
- **Non-negative balance**: enforced both in application logic (returns `422`) and with a `CHECK` constraint in the DB.
- **Concurrency**: `SELECT … FOR UPDATE` serialises concurrent writes per user; pgx pool (50 conns) handles burst load well above 30 rps.
- **Extensibility**: `source_type` is a Postgres `ENUM` — adding new values requires a single `ALTER TYPE` migration and adding the constant to `model.go`.
