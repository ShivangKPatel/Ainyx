# Ainyx Backend

A simple Go + Fiber backend with Postgres, SQLC, Zap logging, and Docker.

## Features
- Users API: create, get by id, list with pagination
- Automatic database creation (if missing) and table migration on startup
- Request ID middleware: injects `X-Request-ID` header
- Logger middleware: logs method, path, and request duration
- Unit tests for age calculation and user response mapping
- Docker support

## Prerequisites
- Go 1.22+
- Postgres running and accessible (default: `127.0.0.1:5432`)
- Optional: Docker

## Configuration
Configure via environment variables (defaults shown):

- `APP_PORT=3000`
- `DB_URL=postgres://postgres:admin@127.0.0.1:5432/ainyx`

You can also create a `.env` file in the project root.

## Run locally
```bash
# from the project root
go build ./...
GOENV=dev APP_PORT=3000 DB_URL=postgres://postgres:admin@127.0.0.1:5432/ainyx go run cmd/server/main.go
```
The server will:
- Ensure the `ainyx` database exists (create if missing)
- Apply migration `db/migrations/001_create_users.sql` (idempotent)

## API

### Create User
POST `/api/users`
```json
{
  "name": "Alice",
  "dob": "2000-01-02"
}
```
Response `201 Created`:
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "2000-01-02T00:00:00Z",
  "age": 25
}
```

### Get User by ID
GET `/api/users/:id`

### List Users (Pagination)
GET `/api/users?limit=10&offset=0`
Response:
```json
{
  "items": [ {"id":1, "name":"Alice", "dob":"2000-01-02T00:00:00Z", "age":25} ],
  "limit": 10,
  "offset": 0,
  "count": 1
}
```

## Docker
Build and run:
```bash
# build image
docker build -t ainyx-backend .

# run container (expects Postgres reachable at host)
docker run --rm -p 3000:3000 \
  -e APP_PORT=3000 \
  -e DB_URL=postgres://postgres:admin@host.docker.internal:5432/ainyx \
  ainyx-backend
```
On Linux, replace `host.docker.internal` with your host IP (e.g., `172.17.0.1`).

## Tests
```bash
go test ./...
```

## Notes
- If you’re using pgAdmin, connect to the same Postgres server/port as `DB_URL`.
- The migration is idempotent (`CREATE TABLE IF NOT EXISTS`) so it’s safe to run on every start.
