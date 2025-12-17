### 1) SQLC for DB Access
- Chosen to generate type-safe query code from SQL files.
- This makes the domain model explicit (e.g., `users` table) and reduces runtime SQL errors.
- Queries live in `db/sqlc` (generated) and `db/migrations` (hand-written DDL).

### 2) pgtype.Date Handling
- sqlc models use `pgtype.Date` for `dob`.
- Incoming JSON `dob` is parsed as `YYYY-MM-DD` and mapped to `pgtype.Date{Time: t, Valid: true}` to avoid sending NULL values.
- Age is calculated from `time.Time` extracted via `u.Dob.Time`.

### 3) Repository Return Types
- The repository returns `*db.User` for create, and `db.User` for read/list, matching usage:
  - `Create` returns a pointer since it is newly created and directly returned to the handler.
  - `Get` and `List` return values (`db.User`) consistent with sqlc generation.
- Handlers dereference where needed (e.g., `ToUserResponse(*user)`)

### 4) Automatic DB & Table Creation on Startup
- On startup, the app ensures the target database exists:
  - Parse `DB_URL` -> connect to `postgres` database on same server -> `CREATE DATABASE "<target>"` if missing.
  - Ignore duplicate errors to remain idempotent.
- After connecting to the target DB, run `db/migrations/001_create_users.sql` which uses `CREATE TABLE IF NOT EXISTS` to be idempotent.
- Rationale: keep dev setup minimal without introducing a full migration tool. This can be swapped for `golang-migrate` later.

### 5) Middleware
- `RequestID`: injects `X-Request-ID` response header and stashes it in `Locals` for downstream logging.
- `Logger`: measure duration and log method/path/duration with Zap.
- Rationale: simple observability primitives for debugging and support.

### 6) Pagination Response Shape
- `GET /api/users` responds with `{ items, limit, offset, count }`.
- Rationale: light-weight pagination metadata without adding total count queries.

### 7) Docker Support
- Simple Dockerfile (multi-step minimal) to build and run the server.
- README explains using `host.docker.internal` (or host IP) for DB connectivity.

## Error Fixes Addressed
- Type mismatch: returning `sqlc.User` vs `*sqlc.User`. Fixed by returning pointer from create and dereferencing in handler.
- `dob` as string vs `pgtype.Date`: parse input and set `Valid: true` to avoid NULL.
- Missing route for `GET /api/users`: implemented `List` handler and registered route.
- Missing relation (42P01): added idempotent migration and auto-run on startup.

## Testing
- Unit tests for `CalculateAge` and `ToUserResponse` in `internal/service/user_service_test.go`.
- Focused on pure functions to avoid DB dependencies.

## Summary
The choices prioritize simplicity, type safety, and developer experience: sqlc for queries, pgtype for dates, Fiber for rapid API, and Zap for visibility. The small amount of startup logic removes manual DB prep friction and enables an easy local and Docker run story.