# Camp domain and Cloudflare checklist

Production uses one public hostname. Caddy serves the frontend at / and strips /api before forwarding requests to the backend. No separate API hostname is needed.

## Before AWS is ready

1. Ask the camp team whether it controls a domain. If so, request a spare hostname such as camp.example.org from its DNS administrator. Keep the parent zone with its owner. Otherwise have the organization register a domain and record the account owner, renewal date, and recovery contact. Check both registration and renewal prices.
2. For a new domain, use [Cloudflare Registrar](https://developers.cloudflare.com/registrar/get-started/register-domain/) or [connect an external registrar](https://developers.cloudflare.com/dns/zone-setups/full-setup/setup/). For an existing zone preserve all records including mail, verify DNSSEC migration requirements, and coordinate any nameserver change with the owner. Wait for Active status.
3. Choose one canonical hostname. Replace the example below in deploy/.env and the server's /opt/camp/.env. Use HTTPS with no path or trailing slash.

       SITE_ORIGIN=https://camp.example.org

   Compose passes this value to Caddy and backend CORS. Keep VITE_API_BASE_URL=/api. Use the same hostname for the LIFF endpoint (/) and LINE webhook (/api/line/webhook). Keep staging on its own hostname and server.

## Once the server has a static public IPv4 address

| Type | Name within the zone | Content | Proxy at first launch | TTL |
| --- | --- | --- | --- | --- |
| A | camp for camp.example.org, or @ for example.org | Actual static IPv4 | DNS only | Auto |

Create only the chosen record. Check for conflicting A, AAAA or CNAME records before making changes. Record prior values for rollback. Do not publish a placeholder IP. Use the server IP for SSH_HOST, independent of web proxy settings.

1. Verify the DNS answer matches the server IP. Allow public TCP 80 and 443 to Caddy. Keep the database and backend ports private. Complete the [release steps](README.md) so [Caddy can obtain a certificate](https://caddyserver.com/docs/automatic-https).
2. Check the commands below using the real hostname. Expect the web page to load and the API to return status ok. Never disable TLS verification.

       nslookup camp.example.org 1.1.1.1
       curl -fsS -o /dev/null https://camp.example.org/
       curl -fsS https://camp.example.org/api/health

3. If enabling the [Cloudflare proxy](https://developers.cloudflare.com/dns/proxy-status/), verify the edge certificate is active and the origin certificate is valid. Use [Full (strict)](https://developers.cloudflare.com/ssl/origin-configuration/ssl-modes/full-strict/). Coordinate zone-wide settings with the owner. Configure a Cache Rule with Bypass cache for the app API, using the actual host in this expression.

       (http.host eq "camp.example.org" and starts_with(http.request.uri.path, "/api/"))

4. Switch the web record to Proxied. Repeat the HTTPS checks and test LINE login, webhook delivery, and authenticated image access. DNS should now return Cloudflare addresses. If proxying fails, revert to DNS only while investigating, provided direct HTTPS is still working. For a failed DNS cutover restore the prior record values.
