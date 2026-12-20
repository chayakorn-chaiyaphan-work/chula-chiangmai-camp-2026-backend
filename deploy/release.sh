#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export RELEASE=${1:?release tag required}
[[ "$RELEASE" =~ ^[a-f0-9]{40}-[a-f0-9]{40}$ ]]
test -s .env && test -s backend.env
docker compose config -q
docker compose run --rm --no-deps proxy caddy validate --config /etc/caddy/Caddyfile
docker compose run --rm --no-deps migrate up
docker compose up -d --wait --wait-timeout 120 backend frontend proxy
docker compose exec -T proxy caddy reload --config /etc/caddy/Caddyfile
origin=$(sed -n 's/^SITE_ORIGIN=//p' .env)
[[ "$origin" == https://* ]]
for endpoint in / /api/health; do
  curl -fsS --retry 10 --retry-all-errors --retry-delay 5 --max-time 10 "$origin$endpoint" -o /dev/null
done
curl -fsS --max-time 10 "$origin/api/health" | grep -Eq '"status" *: *"ok"'
if [[ ${CAMP_MONITOR:-0} == 1 ]]; then docker compose up -d monitor; fi
if [[ -s .release ]]; then cp .release .release.previous; fi
printf '%s\n' "$RELEASE" > .release
sed -i "s/^RELEASE=.*/RELEASE=$RELEASE/" .env
