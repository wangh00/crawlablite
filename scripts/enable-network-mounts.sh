#!/usr/bin/env bash
# Explicit, host-local opt-in. Does NOT rebuild/restart containers or mount a NAS.
set -euo pipefail
cd "$(dirname "$0")/.."
[[ "$(uname -s)" == Linux && "$EUID" == 0 ]] || { echo 'Run this script as root on the Debian Docker host.' >&2; exit 1; }
command -v systemctl >/dev/null || { echo 'This setup requires a systemd Linux host.' >&2; exit 1; }
host=/var/lib/crawlablite-host
[ ! -L "$host" ] || { echo 'Host state must not be a symlink.' >&2; exit 1; }
bash scripts/prepare-network-mount-root.sh
umask 077
install -d -m 755 /usr/local/lib/crawlablite
install -m 755 scripts/prepare-network-mount-root.sh /usr/local/lib/crawlablite/prepare-network-mount-root.sh
unit=/etc/systemd/system/crawlablite-mount-root.service
if [ -e "$unit" ] && ! grep -q 'X-Crawlablite-Mount-Root=1' "$unit"; then
  echo 'A different mount-root unit already exists; refusing to overwrite it.' >&2; exit 1
fi
cat > "$unit" <<'EOF'
[Unit]
Description=Crawlablite one-shot local mount-root preparation
X-Crawlablite-Mount-Root=1
After=local-fs.target
Before=docker.service

[Service]
Type=oneshot
ExecStart=/usr/local/lib/crawlablite/prepare-network-mount-root.sh
RemainAfterExit=yes

[Install]
WantedBy=multi-user.target
EOF
bash scripts/generate-network-mounts.sh 0
# This host-only file is also the opt-in marker. start.sh regenerates the
# effective overlay for its current Worker count, including future additions.
install -m 600 docker-compose.mounts.generated.yml "$host/compose.mounts.yml"
systemctl daemon-reload
systemctl enable crawlablite-mount-root.service
echo 'Prepared host-local mount support. No running container was changed.'
echo 'Wait for all same-host tasks to finish, then rebuild/recreate the nodes with your usual start.sh command.'
echo 'No resident helper process. Only Master gets mount capability; Workers consume the same host mounts without NAS credentials.'
