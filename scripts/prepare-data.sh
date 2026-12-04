#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
role="${1:-master}"
if [ -f .crawlablite-portable ]; then
  arch=$(sed -n 's/^architecture=//p' .crawlablite-portable)
  if [ -n "$arch" ] && [ "$arch" != "$(uname -m)" ]; then
    echo 'Physical Mongo data came from another CPU architecture; use a logical database migration instead.' >&2; exit 1
  fi
fi
[[ "$role" == master || "$role" == worker ]] || exit 2
if [ ! -f .env ]; then
  if [ -f .crawlablite-portable ] || { [ -d data ] && [ -n "$(find data -type f -print -quit)" ]; }; then
    echo 'Existing portable state: restore the original .env; do not regenerate passwords.' >&2; exit 1
  fi
fi
if [[ "$role" == master ]]; then
  if docker volume inspect crawlablite_mongo_data >/dev/null 2>&1 && [ ! -f data/mongo/WiredTiger ]; then
    echo 'Legacy named volume found: migrate its data first; see docs/PORTABLE.md.' >&2; exit 1
  fi
  if [ -f .crawlablite-portable ]; then
    [ -f data/mongo/WiredTiger ] && [ -f data/metadata/config.json ] || {
      echo 'Portable installation is missing its MongoDB/identity files; restore data/ first.' >&2; exit 1;
    }
    if grep -q '^result_sink_key_required=1$' .crawlablite-portable; then
      [ -f data/metadata/result-sink.key ] || { echo 'Missing original result-sink.key.' >&2; exit 1; }
    fi
  fi
  if [ -f .crawlablite-portable ] && grep -q '^api_jwt_key_required=1$' .crawlablite-portable; then
    [ -f data/metadata/api-jwt.key ] || { echo 'Missing original api-jwt.key.' >&2; exit 1; }
  fi
  dirs=(data data/mongo data/mongo-config data/metadata data/files data/workspace data/logs)
else
  if [ -f .crawlablite-portable ] && [ ! -f data/metadata/config.json ]; then
    echo 'Portable worker identity missing; restore data/ first.' >&2; exit 1
  fi
  dirs=(data data/metadata data/workspace)
fi
umask 077
mkdir -p "${dirs[@]}"
# Container entrypoint sets Mongo ownership; never chmod/chown all Mongo files here.
chmod 700 data data/metadata
