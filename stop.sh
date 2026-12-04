#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
if [ -f .crawlablite-portable ] && grep -q '^role=worker$' .crawlablite-portable; then
  docker compose -f docker-compose.worker.yml stop -t 120
  exit 0
fi
compose=(docker compose -f docker-compose.yml)
[ -f docker-compose.workers.generated.yml ] && compose+=(-f docker-compose.workers.generated.yml)
"${compose[@]}" --profile '*' stop -t 120
