# M9d. Groups, mentors, accounts and profile edits

Frames 4.12, 4.17–4.18 and 4.20–4.23. Use M1–M2 identity and M7 data scopes. Start in `internal/modules/admin`, `groups`, `staff` and `profiles`.

- [ ] Add group detail/edits and mentor assignment, participant moves, account creation and edits, suspension, LINE unlink, participant code regeneration, and participant/staff profile edits. Enforce the one-mentor-per-group rule. Audit changes and invalidate or revalidate affected access as appropriate.

Verify concurrent mentor assignments preserve one mentor per group, moves update access, and revoked links and codes stop working.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [ ] `GET /admin/groups` · 1263–1274 · existing
- [ ] `POST /admin/groups` · 1275–1295 · existing
- [ ] `GET /admin/groups/{id}` · 1296–1313
- [ ] `PATCH /admin/groups/{id}` · 1314–1339
- [ ] `PUT /admin/groups/{id}/mentor` · 1340–1366
- [ ] `POST /admin/participants/{id}/move` · 1367–1391
- [ ] `GET /admin/users` · 1455–1475 · existing
- [ ] `POST /admin/users` · 1476–1493
- [ ] `PATCH /admin/users/{id}` · 1494–1522
- [ ] `POST /admin/users/{id}/unlink-line` · 1523–1539
- [ ] `GET /admin/participants/{id}` · 1540–1556
- [ ] `PATCH /admin/participants/{id}` · 1557–1580
- [ ] `POST /admin/participants/{id}/regenerate-code` · 1581–1597
- [ ] `GET /admin/staff/{id}` · 1598–1614
- [ ] `PATCH /admin/staff/{id}` · 1615–1637
