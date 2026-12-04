#!/usr/bin/env bash
# Explicitly expose ONE existing host CIFS mount without moving it or its files.
set -euo pipefail
[[ "$EUID" == 0 ]] || { echo 'Run on the Docker host as root.' >&2; exit 1; }
source="${1:-}"; alias="${2:-}"
[[ "$source" == /* && "$alias" =~ ^[a-z0-9][a-z0-9_-]{0,47}$ ]] || { echo 'Usage: sudo bash scripts/import-network-mount.sh /existing/host/mount nas-alias' >&2; exit 1; }
root=/var/lib/crawlablite-host/mounts
mountpoint -q "$root" || { echo 'Enable network mounts first.' >&2; exit 1; }
source=$(realpath -e -- "$source")
case "$source/" in "$root/"*) echo 'Source already belongs to the management root.' >&2; exit 1;; esac
[[ "$(findmnt -rn --mountpoint "$source" -o FSTYPE)" == cifs ]] || { echo 'Source must be an existing CIFS mount point, not an arbitrary local directory.' >&2; exit 1; }
target="$root/$alias"
[ ! -L "$target" ] || { echo 'Refusing a symlink target.' >&2; exit 1; }
mountpoint -q "$target" && { echo 'Target already has a mount; nothing was changed.' >&2; exit 1; }
if [ -d "$target" ] && [ -n "$(find "$target" -mindepth 1 -maxdepth 1 -print -quit)" ]; then echo 'Target contains local files; refusing to cover them.' >&2; exit 1; fi
mkdir -p "$target"
mount --bind "$source" "$target"
echo 'Imported as a separate bind. Original host mount and NAS files are unchanged.'
echo 'Refresh the Mounts page; edit the discovered entry to save its display name.'
