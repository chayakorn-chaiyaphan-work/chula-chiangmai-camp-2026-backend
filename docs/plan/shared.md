# Shared backend rules

**Target branch** `develop`. **Baseline** The current working tree, including uncommitted changes based on `89637ab`. This document describes planned work. A registered route is only an inventory finding until its contract and tests are verified.

## Frontend handoff summary

- Keep the Go/Fiber monolith, PostgreSQL, LINE LIFF, and the HttpOnly `camp_session` cookie. Use private object storage for submission images. The frontend uses `/api/*` through a proxy.
- Maintain three account roles, `admin`, `staff`, and `participant`. `GROUP` and `ACTIVITY` are department memberships under `staff`. A person with both departments receives both sets of permissions within the applicable record scope.
- Replace self-registration with Excel roster import and LINE linking. Remove Buddy and retire self-service activity check-in. Admin records camp attendance for both participants and staff. Camp attendance, presence history, main schedule entries, and special-activity submissions are distinct features.
- Activity staff manage special activities. Admin reviews submissions and controls group scoring. Faculty results are released to participants together at a server-controlled time. The participant-only emergency button uses the group mentor contact shown in Figma. Maps are outside the v2 scope.

## Sources and how to pick up work

1. Use the [Figma v2 canvas](https://www.figma.com/design/85V7Ra2mQ2BDjmvlebkceN/Chula-Chiangmai?node-id=10-69) for screen scope and user flows. Use the [API Reference v0.2.0-design](../design/API_REFERENCE.md) for the available methods, paths, field names, and response shapes. Use the [Backend Handoff](../design/BACKEND_HANDOFF.md) for business rules and the [roles matrix](../design/roles-permissions.md) for authorization.
2. The supplied reference points to `openapi.yaml`, `SCREEN_FEATURES.md`, and `FRONTEND_HANDOFF.md`. Those files were not in the supplied set or the repository. Record differences against the canonical OpenAPI when it becomes available. The [frontend agent notes](../design/FRONTEND_AGENT_NOTES.md) are provenance for the proposed milestones and defaults. This plan is the backend worklist.
3. On `develop`, inspect `git status --short --branch`, the relevant diff, and untracked source before editing. Preserve in-progress work. Start with the listed files, open the corresponding Figma frames and API sections, and finish one independently testable flow at a time.
4. If the sources disagree, record the difference in the affected task and proceed with unaffected work. Coordinate any externally visible contract change with the frontend team. Check off an endpoint after verifying its payloads, permissions, key errors, and tests.

## Shared contracts and access rules

- Keep existing LINE token verification and cookie handling. Confirm where the reverse proxy removes `/api` before changing Fiber route prefixes. JSON successes include `{"data": ..., "meta": {"serverTime": "<RFC3339>"}}`. Errors use `{"error": {"code": "...", "message": "...", "requestId": "...", "details": {...}}}` as applicable. Use documented bodyless `204` responses and raw XLSX responses.
- Check role, department, record ownership, and effective identity on the server. `GROUP` gets the assigned-group participant view. `ACTIVITY` gets special-activity management. Both have read access to the designed directory and presence screens. All staff may read presence. Apply the department limits in [M7](M7-staff.md) to the directory.
- Peer profiles contain basic fields only. Directory lists exclude phone numbers, emergency contacts, and camp codes. Authorized detail reads write a `view` audit entry. Exports write an `export` entry. Keep LINE tokens, cookies, codes, and personal contact and health information out of application logs.
- Use server time for attendance, activity windows, result publication, and audit timestamps. Support deterministic tests. Filter drafts and unreleased results before serialization. Store timestamps consistently and use `Asia/Bangkok` for camp-day boundaries.
- Keep score, presence, attendance, and audit history. Use score reversal entries and soft attendance cancellation. Commit changes and their audit records together. Review output fields against the named schema in the API reference.
