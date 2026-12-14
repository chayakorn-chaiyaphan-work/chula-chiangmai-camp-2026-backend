# M1. Roster, camp codes, and Excel imports

**Depends on** M0. **Figma** 4.19, 4.20, 4.23, 4.29. **Start with** `migrations/`, `sqlc.yaml`, participant/staff queries and profiles.

- [ ] Support roster entries before LINE linking. Map the existing account and profile records to the new roster shape and preserve stable references for group membership and existing data. Extend existing tables where possible. Treat the handoff SQL as a model example and follow repo migration conventions.
- [ ] Provide templates and multipart preview plus transactional commit for `participants`, `staff`, and `faculty_results`. Preview may save import metadata and must leave live roster and results untouched. Commit only valid rows. Handle duplicate matches, repeat commits, and the documented `generateCodes` option. Implement the faculty import with M8 if its result schema is delivered there.
- [ ] Generate unique `CC-` / `ST-` codes with five cryptographically random characters from `ABCDEFGHJKMNPQRSTUVWXYZ23456789`. Ensure old codes stop working after a permitted regeneration.
- **Accept when** preview reports row/field errors and create/update counts, import preserves existing links, valid rows commit once, and code generation meets the format and uniqueness rules.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [x] `GET /admin/imports/template` · 1392–1408
- [x] `POST /admin/imports/preview` · 1409–1429
- [x] `POST /admin/imports/{id}/commit` · 1430–1454
