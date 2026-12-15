# Local acceptance checks

This session uses the original frontend repository on dev4 with Vite and the backend image built from develop. Docker project cucm-local runs the API, role picker and a separate PostgreSQL volume. No live LINE, cloud database or S3 credentials are used. This setup is machine-local and excluded from version control.

1. Open [the role picker](http://127.0.0.1:5174/). Select a role to set a 12-hour synthetic session and open [the frontend](http://127.0.0.1:5173/). Do not switch between localhost and 127.0.0.1.
2. Return to the picker to switch roles. Refresh other tabs after switching. Use a separate browser profile for concurrent accounts.
3. Check [direct health](http://127.0.0.1:8080/health) and [proxied health](http://127.0.0.1:5173/api/health). Both should return status ok.

| Account | Try |
| --- | --- |
| Admin | Dashboard, attendance round, group G01 and review queue |
| GROUP P001 | Assigned group, roster and emergency contacts |
| ACTIVITY P002 | Create and open a demo activity |
| WELFARE P003 | Staff home and schedule. Confirm restricted actions are unavailable |
| Participant N002 | View G01 and submit evidence to the open demo activity |
| Unlinked participant | Preview N001, cancel or confirm. Confirmation persists in the local database |

After a submission, switch to Admin to review it and check that points are applied once. Avoid uploading any real personal data. The picker cannot test LIFF, LINE delivery, remote S3 or public HTTPS. Use staging for those checks.

## Restart on this machine

From the backend repository run `docker compose -f .cache/local/compose.yaml up -d`. The ignored files and images must still exist. Run Vite from the sibling frontend repository in a separate PowerShell session.

```powershell
$env:VITE_BACKEND_PROXY_TARGET = 'http://127.0.0.1:8080'
$env:VITE_API_BASE_URL = '/api'
$env:VITE_LIFF_ID = ' '
npm.cmd run dev -- --host 127.0.0.1 --port 5173 --strictPort
```

To stop the isolated services, run `docker compose -f .cache/local/compose.yaml stop` from the backend. This preserves the volume. Stop foreground Vite with Ctrl+C. For the initial background launch, inspect the PID recorded in .cache/local/vite.pid and verify its command line matches the Vite process before stopping it. Never deploy the local picker or expose it on a public interface.
