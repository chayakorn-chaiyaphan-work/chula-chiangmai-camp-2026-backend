# Lightsail deployment

Use the [domain and Cloudflare checklist](cloudflare.md) to prepare DNS and verify HTTPS before enabling the proxy.

The backend repository owns the release. Each release pairs one backend SHA with one frontend SHA. This workflow is manual. Use a separate AMD64 or ARM64 Ubuntu Lightsail host per environment, or configure distinct Compose project names, ports and an outer proxy before sharing one host. Keep separate databases, buckets and secrets. The default configuration expects one environment per host.

## Before the first release

1. Publish both reviewed commits to their repositories. The frontend must include the N/P code changes on top of dev4. Record the full approved SHA. Put the workflow on the default backend branch to enable manual dispatch. Use develop for staging and main for production.
2. Allocate a static IP. Point the site DNS record at it. Allow inbound TCP 80 and 443. Allow SSH only from trusted deployment sources. The runner must have SSH reachability. Use a trusted runner with fixed egress if required. Keep ports 8080 and 5432 private.
3. Install Docker Engine and Compose v2 with --wait support. Create /opt/camp owned by the deploy user with mode 0700. Docker access grants control over this machine. Use a dedicated key and verify the host key out of band.
4. Create a private S3 bucket with public access blocked and default encryption. Scope the app identity to the evidence/ prefix using [the example policy](s3-policy.json). Replace the bucket name. Configure AWS_REGION for that bucket. Never expose AWS or LINE secrets in VITE variables. The API streams authorized reads, so browsers need no S3 permissions. For local development without EVIDENCE_BUCKET, new images remain in PostgreSQL. Compose requires a bucket.
5. Copy .env.example to /opt/camp/.env and backend.env.example to /opt/camp/backend.env on the host, edit the values and set permissions to 0600. Use LF line endings. SITE_ORIGIN must be an unquoted HTTPS origin without a trailing slash. Set CAMP_ENV to staging or production. Generate a random JWT_SECRET of at least 32 bytes. Use a direct or session pooler PostgreSQL connection with verified TLS. Percent-encode password characters in URLs. Do not put production credentials in the repository.
6. Back up PostgreSQL and test the migration path on a copy. Migration 000002 drops buddy_pairs, 000013 renumbers existing codes, 000014 invalidates previews and 000015 preserves old image content. Obtain approval for legacy data changes and reissue codes where needed. Provision the first admin separately. No user becomes staff just by entering a P code.
7. Use the same LINE_CHANNEL_ID and VITE_LIFF_ID across local, staging and production. See [LINE setup](../docs/launch/04-line.md).

## GitHub Actions

Configure environments staging and production with allowed branches and required reviewers. Use these environment variables and secrets.

| Type | Names |
| --- | --- |
| Variables | FRONTEND_SHA (40 lowercase hex characters), VITE_LIFF_ID, SSH_HOST, SSH_USER |
| Secrets | FRONTEND_READ_TOKEN (only for a private frontend repository, contents read), SSH_KEY (private key), SSH_KNOWN_HOSTS (verified OpenSSH entry) |

Run **Build and deploy camp stack** manually from the matching branch. Leave deploy unchecked for a registry-only release. The job verifies both projects and publishes two GHCR packages with linux/amd64 and linux/arm64 manifests using the automatic GITHUB_TOKEN. Allow packages write for this repository. SSH settings are needed only for installation.

- ghcr.io/<owner>/camp-backend:<backend-sha>-<frontend-sha>
- ghcr.io/<owner>/camp-frontend:<backend-sha>-<frontend-sha>

Inspect each index with docker buildx imagetools inspect and the full image reference. The job summary includes the immutable index digests. Check package visibility before granting access.

Select deploy to also install on Lightsail. The job checks uname -m over SSH, pulls the matching verified digests and transfers only those images to /opt/camp. The server needs no registry credentials. The release script validates Caddy, runs migrations, starts services and checks HTTPS. Runtime secrets stay on the host.

## Local build check

From deploy/, copy the two example files to .env and backend.env using disposable values. Set VITE_LIFF_ID to the shared LIFF ID. The build uses the sibling chula-chiangmai-camp-2026-frontend repository by default. Check out dev4 there before building for staging. Set FRONTEND_DIR only for a different checkout. The runtime Compose file uses the resulting local tags.

```bash
docker compose -f compose.yaml -f compose.build.yaml config -q
docker compose -f compose.yaml -f compose.build.yaml build backend frontend
docker compose run --rm --no-deps migrate up
docker compose up -d --wait
```

## Verify and recover

- Verify a deep link returns the React app, GET /api/health returns JSON and GET /api/me without a cookie returns 401. Confirm LINE sign-in, N001 preview and confirmation, P001 check-in, private image submission, authorized download and denial from another group. Use synthetic staging data only.
- Verify new evidence rows have object_key and NULL content. Existing bytea images stay readable and are not automatically copied. Reconcile unreferenced objects after uncertain commits or interrupted uploads. Back up the bucket separately. Only remove objects according to the agreed retention policy.
- Keep the last working Docker tags and deployment files. To revert application images after a successful release, use the tag in .release.previous. After a failed release, use .release. Restore matching Compose and Caddy files, then run `RELEASE="$(cat .release.previous)" docker compose up -d --wait` with the appropriate file. Update RELEASE in .env after verification. Check schema compatibility first. Never roll migrations back automatically. Migration 000015 refuses rollback while external objects are referenced.
- Monitor disk space, queue errors, backup health and AWS credits. A single host has no failover and deployment may briefly interrupt requests.
