# M5. Group scoring and ranking controls

**Depends on** M0, group identity, and shared score rules with M4. **Figma** 1.8, 4.7–4.9, 4.31. **Start with** `internal/modules/scores`, `internal/database/queries/scores.sql`, and the settings schema.

- [ ] Support atomic score batches, filtered score history, append-only reversal, and direct adjustment with `newTotal` or `delta`, required reason, and `expectedTotal`. Compare against the current total within the write transaction and return `409 TOTAL_CHANGED` on a stale total. A reversal creates an opposite event and a repeat returns `409 ALREADY_REVERSED`.
- [ ] Enforce `scoresLocked` for every mutation, including submission approval and temporary compatibility routes. Return `423 SCORES_LOCKED`. Apply `scoreboardVisible` to both participant read surfaces in M3.
- **Accept when** batches roll back fully, concurrent adjustments cannot overwrite each other, and score history records each change once.

## API checklist

[API reference](../design/API_REFERENCE.md) line ranges follow each operation. An existing route still needs contract tests.

- [x] `POST /admin/score-batches` · 873–891
- [x] `GET /admin/scores` · 892–910 · existing
- [x] `POST /admin/scores/{id}/reverse` · 911–938
- [x] `POST /admin/groups/{id}/score-adjustments` · 939–967
