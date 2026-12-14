# M9a. Dashboard and search

Frames 4.1 and 4.10. Use M4 and M6 data in `internal/modules/admin`. Return pending submissions, attendance totals, missing counts by group and staff, presence, and current activity. Search people and groups. Verify summaries against source records and deny non-Admin access.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [ ] `GET /admin/dashboard` · 601–612
- [ ] `GET /admin/search` · 613–630
