# Ecom API

A small e-commerce API built as part of my Go learning journey.

The project focuses on the backend foundations behind a simple commerce flow: listing products, placing orders, validating stock, writing order data to PostgreSQL, and keeping database access type-safe with `sqlc`.

## What This Project Covers

- HTTP routing with `go-chi/chi`
- Request middleware for logging, recovery, timeouts, request IDs, and client IP handling
- PostgreSQL access with `pgx`
- Type-safe query generation with `sqlc`
- Database migrations with Goose
- A small service layer between HTTP handlers and database queries
- JSON request decoding with unknown-field protection
- Transaction-based order creation

## Tech Stack

- Go
- PostgreSQL
- Docker Compose
- chi
- pgx
- sqlc
- Goose

## Project Structure

```text
.
|-- cmd/
|   |-- api.go              # HTTP router, middleware, routes, server setup
|   `-- main.go             # App bootstrap and database connection
|-- internal/
|   |-- adapters/
|   |   `-- postgresql/
|   |       |-- migrations/ # Database schema migrations
|   |       `-- sqlc/       # SQL queries and generated Go code
|   |-- json/               # JSON read/write helpers
|   |-- orders/             # Order handler, service, and request types
|   `-- products/           # Product handler and service
|-- docker-compose.yaml
|-- go.mod
`-- sqlc.yaml
```

## API Endpoints

### Health Check

```http
GET /health
```

Example response:

```text
all good!
```

### List Products

```http
GET /products
```

Returns all products in the database.

Example:

```bash
curl http://localhost:8080/products
```

### Place Order

```http
POST /orders
```

Creates an order and stores its order items inside a database transaction.

Example request:

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "customerId": 1,
    "items": [
      {
        "productId": 1,
        "quantity": 2
      }
    ]
  }'
```

Example validation behavior:

- Returns `400 Bad Request` when the customer ID is missing
- Returns `400 Bad Request` when no order items are provided
- Returns `404 Not Found` when a product does not exist
- Returns `400 Bad Request` when a product does not have enough stock
- Returns `201 Created` when the order is created successfully

## Database Model

The API currently uses three tables:

- `products`: stores product name, price, available quantity, and creation time
- `orders`: stores customer orders
- `order_items`: stores the products, quantity, and captured item price for each order

Order item prices are stored as `price_cents` so the order keeps the price at the time of purchase instead of depending only on the latest product price.

## Local Setup

### 1. Start PostgreSQL

```bash
docker compose up -d
```

This starts PostgreSQL on local port `5422`.

Default connection string:

```text
host=localhost port=5422 user=postgres password=postgres dbname=ecom sslmode=disable
```

The app reads the database connection string from `GOOSE_DBSTRING` and falls back to the default above.

### 2. Run Migrations

If you have Goose installed:

```bash
goose -dir internal/adapters/postgresql/migrations postgres "$GOOSE_DBSTRING" up
```

If `GOOSE_DBSTRING` is not set, use the default connection string:

```bash
goose -dir internal/adapters/postgresql/migrations postgres "host=localhost port=5422 user=postgres password=postgres dbname=ecom sslmode=disable" up
```

### 3. Generate sqlc Code

Run this after changing `queries.sql` or the database schema:

```bash
sqlc generate
```

### 4. Run the API

```bash
go run ./cmd
```

The API starts at:

```text
http://localhost:8080
```

### 5. Run Tests

```bash
go test ./...
```

At the time of writing, the project compiles successfully, but there are no dedicated test files yet.

## Example Development Flow

1. Add or update a migration in `internal/adapters/postgresql/migrations`.
2. Add or update a SQL query in `internal/adapters/postgresql/sqlc/queries.sql`.
3. Run `sqlc generate`.
4. Call the generated query from a service.
5. Expose the behavior through a handler and route.
6. Run `go test ./...`.

## Current Limitations

This is still a learning project, so a few things are intentionally small or unfinished:

- Product stock is checked during order placement, but stock is not reduced yet after an order is created.
- There is no authentication or customer table yet.
- Product creation and product detail endpoints are not exposed yet.
- There are no automated handler or service tests yet.
- The order transaction currently creates the order and order items, but the next improvement should also check and persist stock updates safely.

## What I Learned

This project helped me practice how a Go backend is organized beyond a single file:

- How handlers, services, and database adapters can be separated
- How context flows from HTTP requests down into database calls
- How transactions protect multi-step writes
- How `sqlc` turns SQL into type-safe Go methods
- How small helper packages can keep handlers clean
- How migrations and generated query code fit into the development loop

## Roadmap

- Add stock decrementing inside the order transaction
- Add product creation and product detail endpoints
- Add request validation with clearer error responses
- Add table-driven tests for services and handlers
- Add seed data for easier local development
- Add authentication and customer management
- Add OpenAPI documentation
