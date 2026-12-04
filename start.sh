#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
workers="${1:-1}"; mode="${2:-start}"; target="${3:-standard}"
[[ "$workers" =~ ^(0|[1-9][0-9]?)$ ]] && (( workers <= 64 )) || { echo 'Worker count must be 0..64' >&2; exit 1; }
[[ "$mode" == start || "$mode" == build ]] && [[ "$target" == standard || "$target" == lite ]] || { echo 'Usage: bash start.sh [workers=1] [start|build] [standard|lite]' >&2; exit 1; }
command -v docker >/dev/null || { echo 'Docker CLI is required' >&2; exit 1; }
docker compose version
bash scripts/prepare-data.sh master
if [ ! -f .env ]; then
  umask 077
  random() { od -An -N32 -tx1 /dev/urandom | tr -d ' \n'; }
  sed -e "s/replace-with-a-random-secret/$(random)/" \
      -e "s/replace-with-random-mongo-admin-password/$(random)/" \
      -e "s/replace-with-random-mongo-app-password/$(random)/" .env.example > .env
  echo 'Created private .env with independent random secrets.'
fi
chmod 600 .env
if grep -q 'replace-with' .env; then echo 'Replace all credential placeholders first.' >&2; exit 1; fi
bash scripts/generate-workers.sh "$workers"
bash scripts/generate-timezone.sh master "$workers"
compose=(docker compose -f docker-compose.yml -f docker-compose.workers.generated.yml -f docker-compose.timezone.generated.yml)
if [ -f /var/lib/crawlablite-host/compose.mounts.yml ]; then
  bash scripts/prepare-network-mount-root.sh
  bash scripts/generate-network-mounts.sh "$workers"
  compose+=(-f docker-compose.mounts.generated.yml)
fi
[[ "$target" == lite ]] && compose+=(-f docker-compose.lite.yml)
if [ -f images/crawlablite-images.tar ]; then
  expected=$(tr -d '\r\n' < VERSION)
  current=$(docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.version"}}' crawlablite:local 2>/dev/null || true)
  if [ "$current" != "$expected" ] || ! docker image inspect crawlablite:local crawlablite-mongo:4.2 >/dev/null 2>&1; then
    docker image load -i images/crawlablite-images.tar
    imported=$(docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.version"}}' crawlablite:local)
    [ "$imported" == "$expected" ] || { echo 'Offline image bundle does not match VERSION; rebuild/export it first.' >&2; exit 1; }
  fi
fi
if [[ "$mode" == build ]]; then "${compose[@]}" build master mongo; fi
# New hosts may build missing images; existing/migrated hosts reuse the image tags.
"${compose[@]}" up -d --remove-orphans --wait --wait-timeout 180
umask 077
{
  echo 'layout=1'; echo 'role=master'; echo "architecture=$(uname -m)"
  if [ -f data/metadata/result-sink.key ]; then echo 'result_sink_key_required=1'; fi
  if [ -f data/metadata/api-jwt.key ]; then echo 'api_jwt_key_required=1'; fi
} > .crawlablite-portable
echo 'Started; persistent state is under ./data. Stop before copying the whole folder.'
echo 'UI: http://localhost:8080 (or CRAWLABLITE_PORT).'
