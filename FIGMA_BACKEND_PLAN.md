# Backend plan · develop

M0 through M10 have backend implementations. Checked API rows indicate registered operations. Use the remaining boxes for acceptance review. The route test compares methods and normalized paths for 82 camp operations. Login and logout are wired separately in cmd/api. Matching a path does not verify its complete response contract.

Local checks cover fresh migrations through 000012, a synthetic participant upgrade from 000003, Excel upload and commit, participant linking, image submission and approval, and scoped access. See internal/modules/camp for integration tests. LINE delivery uses a test double. Live frontend, LINE and production upgrade validation remain outstanding.

Before rollout, confirm staff onboarding, evidence storage capacity, retention and the treatment of legacy data. See the [migration notes](README.md#migrations).

Open only the matching task. Each checklist points to the relevant line range in [API_REFERENCE.md](docs/design/API_REFERENCE.md) v0.2.0-design. Search by method and path if lines move. Check [shared rules](docs/plan/shared.md) for cross-cutting changes and [verification](docs/plan/verify.md) before closing work.

| Task | Scope |
| --- | --- |
| [M0](docs/plan/M0-foundation.md) | Response contracts, authorization, and audit |
| [M1](docs/plan/M1-imports.md) | Roster, camp codes, and Excel imports |
| [M2](docs/plan/M2-line-linking.md) | LINE linking and My Profile |
| [M3](docs/plan/M3-participant.md) | Participant group, rankings, and announcement reads |
| [M4](docs/plan/M4-special-activities.md) | Special activities and evidence |
| [M5](docs/plan/M5-scores.md) | Group scoring and ranking controls |
| [M6](docs/plan/M6-attendance.md) | Attendance and presence |
| [M7](docs/plan/M7-staff.md) | Staff home, main schedule, and directory |
| [M8](docs/plan/M8-faculty-results.md) | Faculty results and simultaneous release |
| [M9a](docs/plan/M9a-dashboard.md) | Dashboard and search |
| [M9b](docs/plan/M9b-schedule.md) | Main activity management |
| [M9c](docs/plan/M9c-announcements.md) | Announcements and LINE delivery |
| [M9d](docs/plan/M9d-accounts.md) | Groups, mentors, accounts and profile edits |
| [M9e](docs/plan/M9e-audit.md) | Reports, audit and view-as |
| [M9f](docs/plan/M9f-settings.md) | Camp settings, feature switches and closure |
| [M10](docs/plan/M10-legacy.md) | Retire legacy APIs and reconcile migrations |
