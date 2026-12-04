#!/usr/bin/env bash
set -euo pipefail
mkdir -p /workspace /var/log/crawlablite /root/.crawlablite
exec python /app/tools/state_lock.py crawlablite-server server
