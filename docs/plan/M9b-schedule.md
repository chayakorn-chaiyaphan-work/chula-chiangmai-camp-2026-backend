# M9b. Main activity management

Frame 4.11 and 4.13–4.14. Extend `internal/modules/activities` using the M7 schedule contract. Validate day, times, location, departments, notes, and status. Verify Admin edits and removal appear correctly in staff schedule reads.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [ ] `GET /admin/activities` · 1044–1061 · existing
- [ ] `POST /admin/activities` · 1062–1078 · existing
- [ ] `PATCH /admin/activities/{id}` · 1079–1101 · existing
- [ ] `DELETE /admin/activities/{id}` · 1102–1118
