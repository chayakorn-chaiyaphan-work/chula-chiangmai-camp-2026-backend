# M9f. Camp settings, feature switches and closure

Frames 4.9, 4.27–4.28. Coordinate with M0, M5 and M6. Apply feature switches and verify settings affect the relevant reads and writes.

- [ ] Implement the API's exact camp-close confirmation and `403 CAMP_CLOSED` for participant/staff access after closing, while retaining Admin access. Specify retention and private evidence cleanup separately. Implement and test cleanup on test fixtures only once retention and deletion scope are agreed.

## Open decisions

- **Production retention** Thirty days is a proposed default. Confirm retained fields, cleanup timing, and evidence handling before enabling deletion.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [ ] `GET /admin/settings` · 1710–1720
- [ ] `PATCH /admin/settings` · 1721–1738
- [ ] `POST /admin/camp/close` · 1739–1760
