# Chula Chiang Mai Camp 2026 Backend

Production-oriented Go Fiber API for camp registration, LINE LIFF authentication, groups, scores, Buddy/Budder pairing, activities, and LINE announcements.

## Stack

- Go 1.26 and Fiber v3
- PostgreSQL (Supabase compatible)
- `pgxpool` and generated `sqlc` queries
- Versioned migrations with `golang-migrate`
- LINE Login ID-token verification and Messaging API webhook verification
- Signed JWT session in an `HttpOnly` cookie
- Docker deployment for AWS App Runner

## Requirements

- Go 1.26+
- PostgreSQL 14+
- LINE Login channel and Messaging API channel
- `sqlc` is only needed when changing SQL queries or the schema

## Configuration

Copy `.env.example` to a local `.env` file and load the values into the process environment. The API intentionally does not load `.env` files itself.

| Variable | Description |
|---|---|
| `PORT` | HTTP listen port, normally `8080` |
| `DATABASE_URL` | Supabase PostgreSQL connection string; prefer the Session pooler for App Runner and use `sslmode=require` |
| `LINE_CHANNEL_ID` | LINE Login channel ID used to verify LIFF ID tokens |
| `LINE_CHANNEL_SECRET` | Messaging API channel secret used for webhook signatures |
| `LINE_CHANNEL_ACCESS_TOKEN` | Messaging API channel access token |
| `LINE_LIFF_ID` | Optional LIFF app ID that enables `GET /dev/liff` in development only |
| `JWT_SECRET` | Random secret of at least 32 bytes |
| `APP_ENV` | `development`, `test`, `staging`, or `production` |
| `CORS_ALLOWED_ORIGINS` | Comma-separated frontend origin allowlist |

All variables except `LINE_LIFF_ID` are required. Percent-encode reserved characters in the database password (for example, `#` becomes `%23`). `SUPABASE_URL` and `SUPABASE_KEY` are Data API credentials and are not used by this backend. Never commit `.env` or real LINE or Supabase credentials.

## Local Setup

Create a PostgreSQL database, load the environment variables, then run:

```powershell
go run ./cmd/migrate up
go run ./cmd/api
```

The liveness endpoint is available at `GET http://localhost:8080/health`.

Run checks with:

```powershell
go test ./...
go vet ./...
```

Regenerate query code after changing migrations or files in `internal/database/queries`:

```powershell
go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate
```

## LINE Configuration

Set the Messaging API webhook URL to:

```text
https://YOUR_API_HOST/line/webhook
```

The LIFF frontend sends its ID token to `POST /auth/line`:

```json
{
  "idToken": "LIFF_ID_TOKEN"
}
```

The backend verifies the token with LINE, creates the user session, and sets a signed JWT in an `HttpOnly` session cookie. The JSON response never contains the session token, and the backend never accepts a frontend-supplied LINE user ID as identity.

For an end-to-end local login check, set `LINE_LIFF_ID`, run with `APP_ENV=development`, and set the LIFF Endpoint URL to `https://YOUR_TUNNEL_HOST/dev/liff`. The development page uses the same `HttpOnly` cookie flow as the real frontend and is not registered in staging or production.

Keep the LINE Login channel and Messaging API channel under the same LINE provider. LINE user IDs are provider-scoped, so this is required when announcement recipients originate from LIFF authentication.

Recipients must also add the LINE Official Account as a friend. A successful Messaging API response means LINE accepted the request; it does not guarantee delivery to users who blocked or never added the account.

## API

Public routes:

- `GET /health`
- `POST /line/webhook`
- `POST /auth/line`

Authenticated routes:

- `POST /auth/logout`
- `GET /me`
- `POST /register` (`participant` only)
- `GET /groups/me`
- `GET /scoreboard`
- `GET /buddy/me`
- `GET /activities`
- `GET /announcements`

Admin-only routes:

- `GET /admin/users`
- `GET /admin/groups`
- `POST /admin/groups`
- `POST /admin/groups/assign`
- `GET /admin/scores`
- `POST /admin/scores`
- `GET /admin/buddy/generations`
- `POST /admin/buddy/generate`
- `GET /admin/activities`
- `POST /admin/activities`
- `PATCH /admin/activities/:id`
- `GET /admin/announcements`
- `POST /admin/announcements`

Authenticated browser requests must include credentials so the browser can send the session cookie:

```javascript
fetch("https://YOUR_API_HOST/me", {
  credentials: "include"
});
```

Bearer authentication is intentionally not supported. Cross-origin frontend requests require an exact origin in `CORS_ALLOWED_ORIGINS`; wildcard origins are rejected. State-changing browser requests are also checked against the configured origin allowlist.

Successful JSON responses include `data` and `meta.serverTime` (RFC3339 UTC). Logout returns HTTP 204 with an empty body. Missing or invalid sessions return HTTP 401 with `UNAUTHENTICATED`. Validation failures return HTTP 422 with field details.

```json
{
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "invalid request",
    "requestId": "...",
    "details": {}
  }
}
```

## Roles, Departments, and Groups

Authorization comes from `users.role`: `participant`, `staff`, or `admin`. Every `/admin/*` endpoint requires `admin`; `staff` does not inherit admin access.

`staff_roles` stores camp responsibilities. A staff/admin user can join a group only through a department whose `can_join_group` value is true. Participants must have an active registration. A user can belong to only one group.

After the first administrator signs in through LIFF, bootstrap the role in Supabase SQL Editor:

```sql
UPDATE users
SET role = 'admin'
WHERE id = 'USER_ID_RETURNED_BY_GET_ME';
```

Create departments and staff assignments through SQL during initial setup:

```sql
INSERT INTO departments (code, name, can_join_group)
VALUES ('GROUP_MENTOR', 'Group mentors', TRUE);

INSERT INTO staff_roles (user_id, department_id, position)
SELECT u.id, d.id, 'mentor'
FROM users u
JOIN departments d ON d.code = 'GROUP_MENTOR'
WHERE u.id = 'USER_ID_RETURNED_BY_GET_ME'
  AND u.role IN ('staff', 'admin');
```

Role and staff-role changes made through SQL are recorded by database audit triggers. Never place a raw LINE user ID in a migration.

## Score and Buddy Rules

Scores are append-only `score_events`; corrections use a new compensating event. The scoreboard is calculated from `SUM(points)`.

Buddy generation accepts either:

```json
{ "scope": "participant" }
```

or:

```json
{ "scope": "staff" }
```

Participants are paired only with participants. Staff and admins share a separate pool. Pairs contain two users, with one trio at the end when the pool size is odd. Previous generations remain as history.

## Migrations

Apply migrations before releasing a new API revision:

```powershell
go run ./cmd/migrate up
```

Rollback one migration only when intentionally required:

```powershell
go run ./cmd/migrate down
```

For Supabase, prefer the direct or session-pooler connection for migrations. The runtime pool is compatible with the transaction pooler because named prepared statements are disabled.

## Docker and AWS App Runner

Build and run locally:

```powershell
docker build -t chula-camp-api .
docker run --rm -p 8080:8080 --env-file .env chula-camp-api
```

The image includes `/app/api`, `/app/migrate`, and `/app/migrations`. Run migrations as a separate deployment step; do not run them automatically in every App Runner replica.

Configure App Runner health checks with `/health`, store secrets in AWS Secrets Manager or App Runner secrets, and set the container port to the same value as `PORT`.
