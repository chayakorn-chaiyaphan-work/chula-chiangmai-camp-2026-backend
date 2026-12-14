# M2. LINE linking and My Profile

**Depends on** M0–M1. **Figma** Group 0, 1.6, 2.11, 3.6. **Start with** `internal/modules/auth` and roster/link queries.

- [ ] Implement participant `/link/preview` and `/link/confirm`. Preview returns the documented limited identity fields. Confirm links atomically to the verified LINE identity. Rate-limit attempts by account and IP and return the contracted `429 TOO_MANY_ATTEMPTS` details. Distinguish `CODE_NOT_FOUND`, `CODE_ALREADY_LINKED`, and `ALREADY_LINKED`.
- [ ] Extend `GET /me` with the documented link state, participant and staff code fields, staff departments/group, and profile data. Ensure an unlinked session can reach onboarding without accessing linked-person data.
- **Accept when** a participant links to their existing roster entry, simultaneous claims cannot both succeed, repeat sign-in opens the right shell, and the owner receives the code used for their QR. Staff QR attendance can ship before staff self-linking is agreed.

Confirm the last previewed participant code within 15 minutes using the same signed-in account. A missing, different or expired preview returns `409 PREVIEW_REQUIRED`. This is self-confirmation, not proof of identity.

## Open decisions

- **Staff self-linking and code distribution** `P001`–`P999` codes and QR are planned for attendance. The supplied `/link/*` describes participant linking. Treat Staff self-linking and how codes are distributed as open.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [x] `GET /me` · 89–100 · existing
- [x] `POST /link/preview` · 101–123
- [x] `POST /link/confirm` · 124–157
