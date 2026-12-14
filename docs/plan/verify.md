# Backend verification

- Run `go test ./...`, `go build ./...`, `go vet ./...`, and `git diff --check` for implementation work. Use repo conventions and synthetic fixtures.
- Update `sqlc.yaml` when its schema list changes and regenerate from source with `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate`. Test fresh and upgrade migrations on local/test PostgreSQL. For integration checks set `RUN_DATABASE_INTEGRATION_TEST=1` and point `DATABASE_URL` to test PostgreSQL.
- Cover authorization by role, department, and record scope, documented statuses/JSON shapes, concurrency at write boundaries, transaction rollback, and server-time transitions. Use the API Reference for contract checks until the matching OpenAPI file is available.
- At completion, record changed routes, migrations, Figma frames, verification results, and remaining contract questions. Update README for new configuration, migration, and import instructions.
