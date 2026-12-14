# M0. Response contracts, authorization, and audit

**Start with** `cmd/api/main.go`, `internal/response`, `internal/middleware/auth.go`, `internal/session`, `internal/database/audit.go`.

- [x] Reuse session and auth middleware. Add shared department checks, effective-identity scoping for view-as, an injectable clock, and centralized audit helpers. Preserve the real Admin actor during view-as, deny business writes with `403 READ_ONLY_IMPERSONATION`, and let the initiating Admin exit through the documented session control.
- [x] Align the JSON envelope and documented errors. Include `meta.serverTime` and use the frontend validation and authentication codes. Allow credentialed CORS requests for all contracted methods, including `DELETE`.
- **Accept when** LINE login and logout still work, contracted JSON and 204 responses match the reference, denied roles/departments are covered, and view-as writes are rejected.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [x] `POST /auth/line` · 60–78 · existing
- [x] `POST /auth/logout` · 79–88 · existing

## Verification

Go tests, build, vet and diff checks passed locally. Handler tests use fake LINE and account services. Middleware tests inject signed-session claims through a fake parser. M9e still owns view-as issuance, exit routing and audit history. Department guards are ready for protected routes in M4 and M7. Live proxy, LINE and PostgreSQL integration remain unverified.
