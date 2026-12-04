#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
count="${1:-0}"
[[ "$count" =~ ^(0|[1-9][0-9]?)$ ]] && (( count <= 64 )) || { echo 'Worker count must be 0..64' >&2; exit 1; }
umask 077
file=docker-compose.workers.generated.yml
if (( count == 0 )); then printf 'services: {}\n' > "$file"; exit 0; fi
printf 'services:\n' > "$file"
for ((i=1;i<=count;i++)); do
  mkdir -p "data/workers/worker-$i/metadata" "data/workers/worker-$i/workspace"
  cat >> "$file" <<EOF
  worker-$i:
    extends:
      file: docker-compose.worker-template.yml
      service: worker
    environment:
      CRAWLABLITE_NODE_NAME: worker-$i
    volumes:
      - {type: bind, source: ./data/workers/worker-$i/metadata, target: /root/.crawlablite, bind: {create_host_path: false}}
      - {type: bind, source: ./data/workers/worker-$i/workspace, target: /workspace, bind: {create_host_path: false}}
EOF
done
