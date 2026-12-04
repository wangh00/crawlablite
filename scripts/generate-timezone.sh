#!/usr/bin/env bash
# Re-evaluated on the Docker host at each Linux startup; never packages its zone.
set -euo pipefail
cd "$(dirname "$0")/.."
role="${1:-master}"; count="${2:-0}"
[[ "$role" == master || "$role" == worker ]] || { echo 'Role must be master or worker.' >&2; exit 2; }
[[ "$count" =~ ^(0|[1-9][0-9]?)$ ]] && (( count <= 64 )) || { echo 'Worker count must be 0..64.' >&2; exit 2; }
follow="${CRAWLABLITE_HOST_TIMEZONE:-1}"
[[ "$follow" == 0 || "$follow" == 1 ]] || { echo 'CRAWLABLITE_HOST_TIMEZONE must be 0 or 1.' >&2; exit 2; }
file=docker-compose.timezone.generated.yml
umask 077
if [[ "$(uname -s)" != Linux || "$follow" == 0 ]]; then
  printf 'services: {}\n' > "$file"
  echo 'Host timezone mount disabled; existing image/TZ configuration is unchanged.'
  exit 0
fi
[ -f /etc/localtime ] && [ -r /etc/localtime ] || { echo 'Host /etc/localtime is missing/unreadable. Configure it, or explicitly set CRAWLABLITE_HOST_TIMEZONE=0.' >&2; exit 1; }
printf 'services:\n' > "$file"
node() {
  cat >> "$file" <<EOF
  $1:
    volumes:
      - {type: bind, source: /etc/localtime, target: /etc/localtime, read_only: true, bind: {create_host_path: false}}
EOF
}
if [[ "$role" == worker ]]; then node worker; else
  node master
  for ((i=1;i<=count;i++)); do node "worker-$i"; done
fi
echo 'Execution nodes follow this Docker host via read-only /etc/localtime (no fixed TZ).'
echo 'If the host timezone changes later, drain tasks and recreate nodes to reload it reliably.'
