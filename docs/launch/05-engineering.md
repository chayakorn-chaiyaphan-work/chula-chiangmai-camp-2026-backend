# 5. Engineering backlog

## P1 before launch

- [ ] Specify and implement staff LINE enrollment with verified account assignment, revocation and audit. Test ordinary staff, GROUP, ACTIVITY and combined departments.
- [ ] Provide an operator-only first-admin bootstrap and recovery procedure. Test repeat execution and prevent privilege assignment by public roster codes.
- [ ] Confirm mentor cardinality. Today one staff member per group is enforced. If multiple mentors are approved, update constraints, import checks, responses, emergency contact selection, UI and tests together.
- [ ] Confirm all 18 department labels against the source roster. Map them to stable codes in both repos, templates, filters and targeting. Keep enhanced permissions limited to the approved departments.
- [ ] Run end-to-end journeys with both repositories. Check payloads and errors for login, group access, profile privacy, QR attendance, presence, evidence, review, scores, rankings, faculty reveal, announcements, audit, exports, view-as and closure.
- [ ] Test real private S3 uploads, authenticated downloads, rejection outside the group, legacy database reads and failed-upload cleanup. Confirm object keys and NULL content in new rows. Plan legacy backfill if needed.

## P2 and operations

- [ ] Add CSV import with the same headers, validation, duplicate checks and preview semantics as Excel. Test Thai UTF-8 and leading zeros.
- [ ] Add group import for code, name and color. Validate duplicate group codes and existing roster references.
- [ ] Approve retention period and deletion scope. Test personal data and object cleanup on disposable fixtures. Expired preview cleanup is already implemented.
- [ ] Test database and object restore. Record recovery objectives, owners and rollback steps.
- [ ] Configure monitoring for uptime, API errors, slow requests, disk, memory, database capacity, S3 errors and LINE queue failures. Redact personal data.
- [ ] Agree on expected peak concurrency and acceptable latency. Load test simultaneous login, check-in, uploads and result release on staging. Verify no duplicate writes. Resize or retest when thresholds fail.

**Exit** Resolve P1 issues and document any deferred P2 items with owner and due date. Confirm recovery and peak-load readiness before launch.
