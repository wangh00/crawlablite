#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"; dest="${1:-}"; option="${2:-}"
[ -n "$dest" ] && [[ "$dest" == /* ]] || { echo 'Usage: bash scripts/pack-portable.sh /absolute/path/portable.tar.gz [--with-images]' >&2; exit 1; }
[[ -z "$option" || "$option" == --with-images ]] || exit 2
[ -f .env ] && [ -f .crawlablite-portable ] || { echo 'Missing .env or portable state marker' >&2; exit 1; }
[ -z "$(docker ps -q --filter "label=com.docker.compose.project=${COMPOSE_PROJECT_NAME:-crawlablite}")" ] || { echo 'Stop this project and all remote writers before packing (bash stop.sh).' >&2; exit 1; }
role=master; grep -q '^role=worker$' .crawlablite-portable && role=worker
bash scripts/prepare-data.sh "$role"
# Archive must be outside the project to avoid archiving itself or its temporary output.
parent=$(cd "$(dirname "$dest")" && pwd -P)
case "$parent/" in "$root/"*) echo 'Output must be outside the project directory.' >&2; exit 1;; esac
[ ! -e "$dest" ] && [ ! -e "$dest.partial" ] || { echo 'Refusing to overwrite an existing archive.' >&2; exit 1; }
[[ "$option" == --with-images ]] && bash scripts/export-images.sh
umask 077
tar --numeric-owner --exclude='./artifacts' --exclude='./node_modules' --exclude='./frontend/node_modules' \
  --exclude='./docker-compose.mounts.generated.yml' \
  --exclude='./frontend/dist' --exclude='./deployment/frontend' --exclude='./.git' --exclude='*/__pycache__' --exclude='*.pyc' \
  -czpf "$dest.partial" -C "$root" .
mv "$dest.partial" "$dest"
(cd "$parent" && sha256sum "$(basename "$dest")" > "$(basename "$dest").sha256")
echo "Packed source + private .env + data into $dest. Keep it private."
