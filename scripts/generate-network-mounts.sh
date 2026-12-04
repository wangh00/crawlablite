#!/usr/bin/env bash
# Generate only configuration. No mount, credentials, daemon or Docker mutation.
set -euo pipefail
cd "$(dirname "$0")/.."
count="${1:-0}"
if [[ "$count" != worker ]]; then
  [[ "$count" =~ ^(0|[1-9][0-9]?)$ ]] && (( count <= 64 )) || { echo 'Worker count must be 0..64, or worker for a standalone same-host consumer.' >&2; exit 1; }
fi
umask 077
file=docker-compose.mounts.generated.yml
tmp=$(mktemp "${file}.tmp.XXXXXX")
trap 'rm -f -- "$tmp"' EXIT
printf 'services:\n' > "$tmp"
if [[ "$count" != worker ]]; then
  cat >> "$tmp" <<'EOF'
  master:
    cap_add: [SYS_ADMIN, DAC_READ_SEARCH]
    security_opt: [apparmor=unconfined]
    environment:
      CRAWLABLITE_MOUNTS_ENABLED: "1"
      CRAWLABLITE_MOUNTS_ROLE: controller
      CRAWLABLITE_MOUNTS_ROOT: /mnt/crawlablite
      CRAWLABLITE_MOUNTS_STATE: /var/lib/crawlablite-mount-state
      CRAWLABLITE_MOUNTS_RUNTIME: /var/lib/crawlablite-mount-runtime
    volumes:
      - type: bind
        source: /proc/1/ns/net
        target: /run/crawlablite-host-netns
        read_only: true
        bind: {create_host_path: false}
      - type: bind
        source: /var/lib/crawlablite-host/mounts
        target: /mnt/crawlablite
        bind: {create_host_path: false, propagation: rshared}
      # Keep existing crawlers working. This alias only consumes host mounts;
      # its root stays read-only while NAS child mounts retain their own modes.
      - type: bind
        source: /var/lib/crawlablite-host/mounts
        target: /mnt/storage
        read_only: true
        bind: {create_host_path: false, propagation: rslave, recursive: writable}
      - type: bind
        source: /var/lib/crawlablite-host/mount-state
        target: /var/lib/crawlablite-mount-state
        bind: {create_host_path: false}
      - type: bind
        source: /var/lib/crawlablite-host/mount-runtime
        target: /var/lib/crawlablite-mount-runtime
        bind: {create_host_path: false}
    tmpfs:
      - /run/crawlablite-mounts:mode=0700
EOF
fi
consumer() {
  cat >> "$tmp" <<EOF
  $1:
    environment:
      CRAWLABLITE_MOUNTS_ENABLED: "1"
      CRAWLABLITE_MOUNTS_ROLE: consumer
      CRAWLABLITE_MOUNTS_ROOT: /mnt/crawlablite
      CRAWLABLITE_MOUNTS_RUNTIME: /var/lib/crawlablite-mount-runtime
    volumes:
      - type: bind
        source: /var/lib/crawlablite-host/mounts
        target: /mnt/crawlablite
        read_only: true
        bind: {create_host_path: false, propagation: rslave, recursive: writable}
      - type: bind
        source: /var/lib/crawlablite-host/mounts
        target: /mnt/storage
        read_only: true
        bind: {create_host_path: false, propagation: rslave, recursive: writable}
      - type: bind
        source: /var/lib/crawlablite-host/mount-runtime
        target: /var/lib/crawlablite-mount-runtime
        read_only: true
        bind: {create_host_path: false}
EOF
}
if [[ "$count" == worker ]]; then
  consumer worker
else
  for ((i=1;i<=count;i++)); do consumer "worker-$i"; done
fi
mv -- "$tmp" "$file"
