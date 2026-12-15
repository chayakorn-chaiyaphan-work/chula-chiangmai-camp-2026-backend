# 3. Release and recovery

- [ ] Review the [workflow](../../.github/workflows/deploy.yml) and land it on the backend default branch to enable manual dispatch. Keep production protected.
- [ ] Create staging and production GitHub environments with branch restrictions and reviewers. Set FRONTEND_READ_TOKEN, SSH_KEY and SSH_KNOWN_HOSTS as secrets. Set SSH_HOST, SSH_USER, VITE_LIFF_ID and FRONTEND_SHA as variables.
- [ ] Pin the reviewed frontend SHA. Initial staging candidate is 2ccc75949eb5f88040d63a940c827541cee65d79. Update after frontend changes. Record both full SHAs.
- [ ] Run Deploy camp stack on develop targeting staging. Verify Go tests, frontend tests, contract comparison, image creation, SSH transfer, migrations and health checks.
- [ ] Check /, /admin/dashboard, /api/health and unauthenticated /api/me. Expect HTML, HTML, JSON 200 and JSON 401 respectively. Verify sign-in through the proxy.
- [ ] Rehearse rollback on staging with a compatible prior image pair using [release recovery](../../deploy/README.md). Confirm the database remains intact. Restore the candidate afterward.
- [ ] Complete phases 4 and 5 and rehearse phase 6 with synthetic records. Resolve blockers before production.
- [ ] Merge approved changes into both main branches. Pin the reviewed frontend main SHA. Back up production and dispatch from backend main targeting production.
- [ ] Repeat smoke tests and verify monitoring. Record the release owner and rollback decision point. Proceed to real roster import only after sign-off.

**Stop** On failed migrations, health checks or authorization checks, hold the release. Do not automatically downgrade the database.
