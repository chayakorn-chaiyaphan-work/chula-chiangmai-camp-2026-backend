# M7. Staff home, main schedule, and directory

**Depends on** M0–M2. Complete dashboard data after M4 and M6. **Figma** 2.1–2.11, 3.3–3.6, 4.22. **Start with** `internal/modules/staff`, `internal/modules/groups`, `internal/modules/profiles`, and activity queries.

- [ ] Add staff home, schedule, and the `GROUP`-only assigned-group roster. Expose main activity day, start/end time, location, department, notes, and status. Coordinate Admin schedule writes with M9.
- [ ] Add combined, participant, and staff directory views with search, filters, tag counts, and the all-person meal summary. Add authorized detail routes with field-level visibility and exactly one audit entry per authorized detail read. Migrate callers off broad legacy profile routes.
- **Accept when** group mentors get their own group, ordinary staff cannot use department-only controls, list payloads omit restricted fields, and detail access is scoped and audited.

## Open decisions

- **Directory and sensitive profile scope** The API reference says all staff can call the directory. The roles document leaves other departments open and the agent notes propose `GROUP`/`ACTIVITY` as the default. Follow the narrower scope for unconfirmed departments, and resolve the Figma health-visibility wording before granting broader detail access. This does not restrict the separate all-staff `/presence` route.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [ ] `GET /staff/home` · 299–310
- [ ] `GET /schedule` · 311–328
- [ ] `GET /staff/my-group/participants` · 329–347
- [ ] `GET /directory` · 348–369
- [ ] `GET /directory/participants/{id}` · 370–388
- [ ] `GET /directory/staff/{id}` · 389–406
