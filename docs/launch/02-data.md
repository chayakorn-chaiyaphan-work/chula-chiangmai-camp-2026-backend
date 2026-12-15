# 2. PostgreSQL and runtime configuration

- [ ] Provision separate Supabase staging and production projects. Confirm capacity, backup coverage and project availability throughout camp.
- [ ] Verify a direct or session pooler connection using verified TLS. Confirm the migration user can create pgcrypto. Keep the runtime database private.
- [ ] Back up existing data. Restore the backup into a disposable project and compare record counts before touching production.
- [ ] Inspect the applied migration version. Review 000002 (drops buddy_pairs), 000013 (renumbers codes), 000014 (expires previews) and 000015 (external image references). Obtain approval for legacy data loss and plan QR reissue.
- [ ] Test all 15 migrations on an empty database and the upgrade path on a copy. Use the release migration step once per environment. Never reset the production schema or rerun old migrations manually.
- [ ] Follow [the host setup](../../deploy/README.md). Create separate JWT secrets of at least 32 random bytes. Populate database, LINE and AWS settings in protected host files. Verify SITE_ORIGIN and secure cookie behavior.
- [ ] Implement and rehearse first-admin provisioning per phase 5. Verify a normal account cannot access admin APIs. Record who can recover access.

**Exit** Capture migration version, restore evidence, admin access checks and backup owner. Do not commit environment files.
