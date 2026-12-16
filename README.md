# Chula Chiang Mai Camp 2026 Backend

Production-oriented Go Fiber API for camp registration, LINE LIFF authentication, groups, scores, staff work profiles, activities, and LINE announcements.

## Stack

- Go 1.26 and Fiber v3
- PostgreSQL (Supabase compatible)
- `pgxpool` and generated `sqlc` queries
- Versioned migrations with `golang-migrate`
- LINE Login ID-token verification and Messaging API webhook verification
- Signed JWT session in an `HttpOnly` cookie
- Docker Compose deployment for AWS Lightsail with Caddy and private S3

## Requirements

- Go 1.26+
- PostgreSQL 14+
- LINE Login channel and Messaging API channel
- `sqlc` is only needed when changing SQL queries or the schema

## Configuration

Copy `.env.example` to `.env` for local development. Both the API and migration command load `.env` from the current working directory when it exists. Values already set in the process environment take precedence. In deployed environments, provide configuration through the platform environment; a `.env` file is optional.

| Variable | Description |
|---|---|
| `PORT` | HTTP listen port, normally `8080` |
| `DATABASE_URL` | Supabase PostgreSQL direct or session pooler URL with verified TLS |
| `LINE_CHANNEL_ID` | LINE Login channel ID used to verify LIFF ID tokens |
| `LINE_CHANNEL_SECRET` | Optional Messaging API channel secret used for webhook signatures |
| `LINE_CHANNEL_ACCESS_TOKEN` | Optional Messaging API channel access token |
| `LINE_LIFF_ID` | Optional LIFF app ID that enables `GET /dev/liff` in development only |
| `JWT_SECRET` | Random secret of at least 32 bytes |
| `APP_ENV` | `development`, `test`, `staging`, or `production` |
| `CORS_ALLOWED_ORIGINS` | Comma-separated frontend origin allowlist |

All variables except `LINE_LIFF_ID` are required. Percent-encode reserved characters in the database password (for example, `#` becomes `%23`). `SUPABASE_URL` and `SUPABASE_KEY` are Data API credentials and are not used by this backend. Never commit `.env` or real LINE or Supabase credentials.

## Local Setup

Create a PostgreSQL database, copy `.env.example` to `.env`, fill in the local values, then run from the backend directory:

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

For Login only, leave LINE_CHANNEL_SECRET and LINE_CHANNEL_ACCESS_TOKEN empty. Announcements stay in the web app. To enable inbound events separately, configure the secret and set the public webhook URL to:

```text
https://YOUR_API_HOST/api/line/webhook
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

Use the [task index](FIGMA_BACKEND_PLAN.md) for feature ownership and the [frontend reference](docs/design/API_REFERENCE.md) for requested payloads. The backend mounts paths at the root. Configure the browser proxy to strip /api, forward cookies and preserve Origin. Use credentials on authenticated requests.

- Public entry points include GET /health, optional POST /line/webhook and POST /auth/line. POST /auth/logout ends a session.
- Call GET /me after login. Unlinked participants use POST /link/preview and POST /link/confirm before accessing camp data.
- Staff access depends on the authenticated role and roster departments. GROUP mentors and ACTIVITY staff have additional scoped operations. Existing staff accounts migrate with their assignments. Imported staff codes do not grant a LINE account staff privileges.
- Admin attendance replaces self check-in. Use /schedule for staff and /admin/activities for activity management. Legacy registration, directory, group assignment and score write aliases are retired.

### Import a roster

Use N001–N999 for participants and P001–P999 for staff. Enter codes as text. A blank code on a new row defaults to the lowest available number, skipping explicit codes in the same upload. Faculty results reference an existing N code. Migration 000013 renumbers existing coded records and invalidates pending import previews. Export the updated roster and reissue QR codes after migration.

For LINE onboarding, send the same JSON body such as `{"code":"N001"}` to POST /link/preview and, only after the user confirms the displayed identity, POST /link/confirm. Only the latest preview for the account is valid for 15 minutes. On 409 PREVIEW_REQUIRED, preview again. Public roster numbers and self-confirmation cannot establish ownership.

Create groups first. Download GET /admin/imports/template?type=participants, fill the first worksheet without changing headers, and send multipart fields file and type to POST /admin/imports/preview. Supported types are participants, staff and faculty_results. Review errors and counts before POST /admin/imports/{importId}/commit with the same admin session. Previews expire after one day. Store code exports securely.

### Operations

Migration 000014 invalidates pending previews. After deployment, retired roster numbers stay unavailable. Repeat the preview after any roster change affecting the selected person. Blank optional profile and group cells preserve existing values on roster updates. A background task clears expired import payloads and LINE previews on startup and every 15 minutes. This does not purge live records.

Set `EVIDENCE_BUCKET` and `AWS_REGION` to store new images in private S3. Authenticated GET /evidence/:id also reads existing database images. Camp closure restricts access and retains records. Automatic deletion is disabled pending a retention decision.

Run the [verification steps](docs/plan/verify.md) against a disposable PostgreSQL database. Never point integration tests at production.

## Migrations

Check the target migration version and back up existing data before upgrading. Migration 000002 drops buddy_pairs. Obtain approval for that data loss before applying it to an existing environment. Migration 000004 copies registered participants and existing staff into camp_people. New camp writes use this roster. Rolling back the schema may discard later writes.

Apply migrations before releasing a new API revision:

```powershell
go run ./cmd/migrate up
```

Rollback one migration only when intentionally required:

```powershell
go run ./cmd/migrate down
```

For Supabase, prefer the direct or session-pooler connection for migrations. The runtime pool is compatible with the transaction pooler because named prepared statements are disabled.

## Docker and AWS Lightsail

See the [remaining launch checklist](docs/launch/README.md) for local testing, infrastructure, data, releases, LINE integration, engineering priorities and roster preparation.

Build and run locally:

```powershell
docker build -t chula-camp-api .
docker run --rm -p 8080:8080 --env-file .env chula-camp-api
```

The image includes `/app/api`, `/app/migrate`, and `/app/migrations`. Run migrations once per release.

See [the deployment guide](deploy/README.md) for the frontend build, Caddy, Compose, S3 policy, GitHub environments and rollback.
