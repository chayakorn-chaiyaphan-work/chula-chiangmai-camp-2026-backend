# 1. AWS infrastructure

- [ ] Confirm the AWS account owner, plan eligibility, credit expiry and expected spend. Configure billing alerts with recipients and thresholds. Confirm notifications arrive.
- [ ] Provision Ubuntu 24.04 on AMD64 or ARM64 Lightsail in Singapore. Start with 2 GB RAM and resize after load testing. Assign a static IP. Isolate staging from production.
- [ ] Allow public TCP 80 and 443. Limit SSH to trusted deployment sources. Verify the Actions runner can connect. Keep 8080 and PostgreSQL private.
- [ ] Install Docker Engine and Compose with --wait support. Prepare /opt/camp and a dedicated deployment identity. Verify the SSH host fingerprint independently.
- [ ] Provision separate private S3 buckets. Block all public access, enable encryption and scope IAM permissions to evidence/* using [the policy template](../../deploy/s3-policy.json). Verify unauthenticated reads fail.
- [ ] Point DNS at the correct environment. Remove stale records. Confirm public DNS resolution before starting Caddy.
- [ ] After staging deployment, verify HTTP redirects, browser-trusted HTTPS, a deep link and /api/health. Check certificate persistence across a proxy restart.

**Exit** Record site origins, regions, resource names, budget owner and smoke-test results. Keep credentials out of this file.
