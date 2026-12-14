# M9e. Reports, audit and view-as

Frames 4.24–4.26. Use M0 identity and audit helpers with M5–M7 data. Add JSON/XLSX reports for `meals`, `medical`, `scores`, `roster`, and `checkins`. Audit each export and expose filtered audit history. Test real and effective identities, denied exports, business writes blocked during preview, and successful exit.

## Open decisions

- **View-as exit** The reference bans writes while previewing and documents `DELETE /admin/view-as` as the exit. Treat that endpoint as an Admin session control for the initiating actor. Confirm exact expiry with the frontend.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [x] `GET /admin/reports/{type}` · 1638–1656
- [x] `POST /admin/view-as` · 1657–1676
- [x] `DELETE /admin/view-as` · 1677–1688
- [x] `GET /admin/audit` · 1689–1709
