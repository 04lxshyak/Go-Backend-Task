# User DOB API

RESTful Go API for managing users with a stored date of birth and dynamically calculated age.

## Tech Stack

- GoFiber
- PostgreSQL
- SQLC
- Uber Zap
- go-playground/validator

## Project Structure

```text
cmd/server/main.go
config/
db/migrations/
db/query/
db/sqlc/
internal/
  handler/
  repository/
  service/
  routes/
  middleware/
  models/
  logger/
```

## Run With Docker

```bash
docker compose up --build
```

The API runs on `http://localhost:8080`.

## Run Locally

1. Start PostgreSQL and create a database named `user_api`.
2. Apply the migration:

```bash
psql "postgres://postgres:postgres@localhost:5432/user_api?sslmode=disable" -f db/migrations/000001_create_users.up.sql
```

3. Set environment variables:

```bash
cp .env.example .env
```

4. Run the server:

```bash
go run ./cmd/server
```

## SQLC

SQLC configuration is in `sqlc.yaml`, with queries in `db/query/users.sql`.

Regenerate the DB layer after query changes:

```bash
sqlc generate
```

## Endpoints

### Create User

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'
```

### Get User By ID

```bash
curl http://localhost:8080/users/1
```

### Update User

```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","dob":"1991-03-15"}'
```

### Delete User

```bash
curl -X DELETE http://localhost:8080/users/1
```

### List Users

```bash
curl "http://localhost:8080/users?page=1&limit=20"
```

## Testing

```bash
go test ./...
```

## Notes

- `dob` is stored as a PostgreSQL `DATE`.
- `age` is calculated at response time using Go's `time` package.
- Responses include a `requestId` header.
- Request duration is logged through Zap middleware.
