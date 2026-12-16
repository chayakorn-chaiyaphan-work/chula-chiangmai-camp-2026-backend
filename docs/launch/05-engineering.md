# 5. Engineering backlog

## P1 before launch

- [x] [Operator enrollment](operator.md) verifies the active account, LINE subject and staff roster. Test assignments and revocation on synthetic accounts.
- [x] Test admin bootstrap, repeat assignment, recovery and disabling a previous admin in isolation.
- [ ] Confirm mentor cardinality. Today one staff member per group is enforced. If multiple mentors are approved, update constraints, import checks, responses, emergency contact selection, UI and tests together.
- [x] Support the [18 roster departments](departments.md) plus legacy ORGANIZER. Reconcile actual staff counts before launch.
- [ ] Run end-to-end journeys with both repositories. Check payloads and errors for login, group access, profile privacy, QR attendance, presence, evidence, review, scores, rankings, faculty reveal, announcements, audit, exports, view-as and closure.
- [ ] Test real private S3 uploads, authenticated downloads, rejection outside the group, legacy database reads and failed-upload cleanup. Confirm object keys and NULL content in new rows. Plan legacy backfill if needed.

## P2 and operations

- [x] Add CSV import with the same headers, validation, duplicate checks and preview semantics as Excel. Test Thai UTF-8 and leading zeros.
- [x] Add group import for code, name and color. Validate duplicate group codes and existing roster references.
- [ ] Approve retention period and deletion scope. Test personal data and object cleanup on disposable fixtures. Expired preview cleanup is already implemented.
- [ ] Test database and object restore. Record recovery objectives, owners and rollback steps.
- [ ] Configure monitoring for uptime, API errors, slow requests, disk, memory, database capacity, S3 errors and LINE queue failures. Redact personal data.
- [ ] Agree on expected peak concurrency and acceptable latency. Load test simultaneous login, check-in, uploads and result release on staging. Verify no duplicate writes. Resize or retest when thresholds fail.

**Exit** Resolve P1 issues and document any deferred P2 items with owner and due date. Confirm recovery and peak-load readiness before launch.
