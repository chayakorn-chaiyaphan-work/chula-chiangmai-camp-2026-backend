# M4. Special activities and evidence

**Depends on** M0–M3 for identity, group scope, and access rules. Coordinate atomic scoring with M5. **Figma** 1.2–1.3, 3.1–3.3, 4.2–4.3, 4.13. **Start with** `internal/modules/activities` and activity queries. Keep main schedule and special-activity data distinct.

- [ ] Create drafts and support open, close, extend, and the documented Admin edit/deletion actions. On open set `openedAt` from server time and `closesAt = openedAt + durationMinutes`. Enforce expiry at the point of submission and in reads, independent of background jobs. Participants see only open/closed activities and their own group's submission.
- [ ] Accept multipart `text` and `images` as allowed by `evidenceTypes`. Validate file type, size, and count. Use private storage and short-lived URLs for authorized viewers. Enforce one submission per group/activity unless Admin allows a rejected submission to be retried. Reject late or duplicate submissions with the documented conflict codes.
- [ ] Add the review queue, detail, approval, rejection with a reason, and explicit resubmission controls. Approval and its unique score event must share a database transaction. Respect the score lock. Use a database constraint or equivalent transaction guarantee for concurrent reviews.
- **Accept when** draft visibility, deadline boundaries, group ownership, allowed retries, and rollback or duplicate approvals all have passing checks.

## Open decisions

- **Activity edits after opening** The handoff leaves edits and cross-author changes open. Use creator-plus-Admin access and title/details-only post-open edits as proposed defaults for activity staff. Confirm changes to points, duration, deletions, and any point ceiling before exposing them.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [x] `GET /special-activities` · 203–214
- [x] `GET /special-activities/{id}` · 215–232
- [x] `POST /special-activities/{id}/submissions` · 233–261
- [x] `GET /staff/special-activities` · 440–457
- [x] `POST /staff/special-activities` · 458–476
- [x] `PATCH /staff/special-activities/{id}` · 477–499
- [x] `POST /staff/special-activities/{id}/open` · 500–518
- [x] `POST /staff/special-activities/{id}/close` · 519–600
- [x] `GET /admin/submissions` · 631–648
- [x] `GET /admin/submissions/{id}` · 649–665
- [x] `POST /admin/submissions/{id}/approve` · 666–684
- [x] `POST /admin/submissions/{id}/reject` · 685–709
- [x] `POST /admin/submissions/{id}/allow-resubmit` · 710–726
- [x] `GET /admin/special-activities` · 1119–1137
- [x] `PATCH /admin/special-activities/{id}` · 1138–1160
- [x] `DELETE /admin/special-activities/{id}` · 1161–1178
- [x] `POST /admin/special-activities/{id}/extend` · 1179–1203
