# M6. Attendance and presence

**Depends on** M1–M2. **Figma** 2.5–2.6, 4.4, 4.4b, 4.5–4.6, 4.10. **Start with** `cmd/api/main.go`, existing activity check-in code for comparison, and new attendance/presence queries.

- [ ] Add Admin-defined rounds, current-round totals, missing lists, and attendance by code/QR or person ID. Resolve the current round when omitted. Count participants and staff separately. Duplicate attendance in the same round returns `409 ALREADY_CHECKED_IN` with the documented original time. Cancellation keeps the row and records the actor.
- [ ] Record attendance and a presence event of `in_camp` in one transaction. Record status history and require a note for `temporarily_out` and `left_camp` with `422 NOTE_REQUIRED`. Participants can start as `not_arrived`. Staff has no `not_arrived` status under the handoff rule. Expose filtered read summaries to staff and Admin.
- **Accept when** both person types use the same round without duplicate counts, attendance and presence roll back together, and status edits require the right role and notes.

## Open decisions

- **Canonical OpenAPI and Figma gaps** Proceed with unambiguous flows using the supplied reference. Reconcile exact schemas and status codes against canonical OpenAPI once available. Figma shows a person preview before attendance confirmation, but the supplied API describes the write and no dedicated preview route. Confirm the lookup contract before adding a path.
- **Attendance defaults and cancellations** Keep rounds data-driven. Two rounds per day is a proposed setting default. Confirm actual staff participation by round and the effect of an attendance cancellation on presence history.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [ ] `GET /presence` · 407–439
- [ ] `GET /admin/checkin-rounds` · 727–737
- [ ] `POST /admin/checkin-rounds` · 738–758
- [ ] `GET /admin/checkin-rounds/current` · 759–770
- [ ] `GET /admin/checkin-rounds/{id}/missing` · 771–790
- [ ] `POST /admin/checkins` · 791–817
- [ ] `DELETE /admin/checkins/{id}` · 818–835
- [ ] `POST /admin/presence` · 836–854
- [ ] `GET /admin/presence/{type}/{id}/history` · 855–872
