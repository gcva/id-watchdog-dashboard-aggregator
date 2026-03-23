# ID Watchdog Dashboard Aggregator

A Backend for Frontend (BFF) API that aggregates user profile and todo data from [dummyjson.com](https://dummyjson.com).

## Prerequisites

- [Go](https://golang.org/dl/) 1.26.1 or higher

## Running Locally

1. Clone the repository:

```bash
git clone <repo-url>
cd id-watchdog-dashboard-aggregator
```

2. Install dependencies:

```bash
go mod download
```

3. Run the server:

```bash
go run ./cmd/main.go
```

The server will start on port **8080**.

## Usage

```
GET http://localhost:8080/dashboard/:id
```

Valid user IDs: `1` through `8`

**Example:**

```bash
curl http://localhost:8080/dashboard/1
```

**Example response:**

```json
{
  "id": 1,
  "full_name": "Terry Medhurst",
  "status": "Rookie",
  "pending_task_count": 2,
  "next_urgent_task": "Do something important",
  "error_warning": null
}
```

## Testing

Run all tests:

```bash
go test ./...
```

Run tests for a specific package:

```bash
go test ./internal/service/...
go test ./internal/handler/...
go test ./internal/client/...
```