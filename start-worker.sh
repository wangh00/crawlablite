#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
[ -f .env ] || { echo 'Configure .env with master addresses and the original node key first.' >&2; exit 1; }
if grep -q '^CRAWLABLITE_GRPC_KEY=replace-with' .env; then echo 'Set the original Master gRPC key first.' >&2; exit 1; fi
bash scripts/prepare-data.sh worker
chmod 600 .env
if [ -f images/crawlablite-images.tar ] && ! docker image inspect crawlablite:local >/dev/null 2>&1; then docker image load -i images/crawlablite-images.tar; fi
bash scripts/generate-timezone.sh worker
compose=(docker compose -f docker-compose.worker.yml -f docker-compose.timezone.generated.yml)
# Only joins a controller on this physical host; never imports a remote NAS
# configuration or grants mount privileges to an independent Worker host.
if [ -f /var/lib/crawlablite-host/compose.mounts.yml ]; then
  bash scripts/generate-network-mounts.sh worker
  compose+=(-f docker-compose.mounts.generated.yml)
fi
"${compose[@]}" up -d --wait --wait-timeout 180
umask 077
printf 'layout=1\nrole=worker\narchitecture=%s\n' "$(uname -m)" > .crawlablite-portable
