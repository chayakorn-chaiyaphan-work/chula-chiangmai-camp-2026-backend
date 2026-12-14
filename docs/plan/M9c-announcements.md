# M9c. Announcements and LINE delivery

Frames 4.15–4.16. Extend `internal/modules/admin/announcements.go` and `internal/modules/line` with M3 audience rules, drafts, pins and editing. Separate publication from optional asynchronous LINE delivery. Track recipient count and outcome. Verify drafts send nothing, retries avoid duplicates across instances, and disabling LINE still publishes in-app.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [x] `GET /admin/announcements` · 1204–1221 · existing
- [x] `POST /admin/announcements` · 1222–1239 · existing
- [x] `PATCH /admin/announcements/{id}` · 1240–1262
