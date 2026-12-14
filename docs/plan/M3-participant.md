# M3. Participant group, rankings, and announcement reads

**Depends on** M0 and roster/group identity from M1–M2. **Figma** 1.1, 1.4–1.8. **Start with** `internal/modules/groups`, `internal/modules/profiles`, `internal/modules/scores`, announcement queries.

- [ ] Update `/groups/me` with one mentor and their emergency-call number, basic member summaries, total, and rank. Add the group-scoped member route with the `FriendProfile` fields. Prevent legacy profile routes from exposing extra fields during transition.
- [ ] Return `{visible, entries}` for rankings, with empty entries when hidden from participants and a null participant group rank when required. Return only published announcements addressed to the caller, pinned first. Implement the associated settings and publication writes with M5 and M9.
- **Accept when** cross-group profile reads fail, peer responses omit private fields, and hidden rankings and unrelated announcements stay out of participant responses.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [ ] `GET /groups/me` · 172–183 · existing
- [ ] `GET /groups/me/members/{userId}` · 184–202
- [ ] `GET /scoreboard` · 262–273 · existing
- [ ] `GET /announcements` · 274–298 · existing
