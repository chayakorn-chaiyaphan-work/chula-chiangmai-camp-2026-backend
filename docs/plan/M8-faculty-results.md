# M8. Faculty results and simultaneous release

**Depends on** M1–M2. **Figma** 1.1–1.1b, 4.29–4.30. **Start with** roster/import queries and camp settings.

- [ ] Support import and editing of three faculty fields per participant, missing counts, scheduled release, and release now. Use one server-controlled reveal time. The pending response omits `results` entirely. After release return the documented result or null. Edits after release are visible immediately and audited.
- **Accept when** before/at/after release tests pass against a controlled clock, participants receive only their own result, and Admin can see and fix missing rows.

## Open decisions

- **Faculty access and publication** Keep result access to the participant who owns it and Admin. Confirm whether additional details, re-hiding after release, other staff access, or LINE notifications are in scope before adding them.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [x] `GET /me/faculty-results` · 158–171
- [x] `GET /admin/faculty-results` · 968–987
- [x] `PUT /admin/faculty-results/{participantId}` · 988–1011
- [x] `PUT /admin/faculty-reveal` · 1012–1031
- [x] `POST /admin/faculty-reveal/now` · 1032–1043
