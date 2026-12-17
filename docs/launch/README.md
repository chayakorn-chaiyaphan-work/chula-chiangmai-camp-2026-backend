# CUCM 26 launch checklist

Updated 2026-12-17. Track remaining work here. Open only the relevant phase and the [deployment runbook](../../deploy/README.md). Mark a box complete after recording the environment, date, commit pair and evidence. Never attach secrets or real roster data.

| Phase | Scope | Start when |
| --- | --- | --- |
| [1](01-infrastructure.md) | Lightsail, budget, DNS, S3 | Cost owner approves |
| [2](02-data.md) | Supabase, migrations, first admin | Test database provisioned |
| [3](03-release.md) | GitHub Actions, staging, rollback, production | 1 and 2 ready for staging |
| [4](04-line.md) | LINE Login and LIFF | Check settings now, test on the configured HTTPS origin |
| [4A](04a-line-oa.md) | LINE Official Account, add-friend QR and Rich Menu | Prepare now, publish after live LIFF checks |
| [5](05-engineering.md) | Product decisions, fixes, acceptance tests | Start P1 now |
| [6](06-roster.md) | Rosters, schedule and launch data | Start synthetic fixtures now |

**Phase 1** Use the paired commit IDs in the GitHub Actions summary to identify a release. Local checks use a disposable database and synthetic credentials. Real LINE sign-in, private S3, deployment, production backups and device acceptance remain separate launch gates. See [operator procedures](operator.md) and [department codes](departments.md).

**Release order** Run phases 1, 2 and 5 in parallel. Deploy staging via phase 3. Exercise phase 4 and synthetic phase 6 data. Resolve P1 issues and run the load and recovery tests. Finish phase 3 production deployment before importing approved real data.

**Local session** On the current development machine open [the role picker](http://127.0.0.1:5174/) before [the app](http://127.0.0.1:5173/). Use 127.0.0.1 consistently for the session cookie. The picker exists only in this local sandbox. It is excluded from Git and Docker builds. See [local checks](local.md).
