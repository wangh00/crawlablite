#!/usr/bin/env bash
# One-shot host preparation. No NAS credentials, background process or Docker API.
set -euo pipefail
[[ "$(uname -s)" == Linux && "$EUID" == 0 ]] || { echo 'Network mounts require rootful Docker on Linux and host root initialization.' >&2; exit 1; }
root=/var/lib/crawlablite-host/mounts
state=/var/lib/crawlablite-host/mount-state
runtime=/var/lib/crawlablite-host/mount-runtime
for dir in /var/lib/crawlablite-host "$root" "$state" "$runtime"; do
  [ ! -L "$dir" ] || { echo 'Refusing a symlink in host mount state.' >&2; exit 1; }
done
mkdir -p "$root" "$state" "$runtime"
chmod 700 /var/lib/crawlablite-host "$state" "$runtime"
chmod 755 "$root"
if ! grep -qw cifs /proc/filesystems; then
  command -v modprobe >/dev/null || { echo 'Host CIFS support is missing; install the matching kernel modules/kmod first.' >&2; exit 1; }
  modprobe cifs
fi
grep -qw cifs /proc/filesystems || { echo 'Host kernel does not support CIFS.' >&2; exit 1; }
if ! mountpoint -q "$root"; then
  mount --bind "$root" "$root"
  mount --make-private "$root"
fi
type=$(findmnt -rn --mountpoint "$root" -o FSTYPE)
[[ "$type" != cifs && "$type" != nfs && "$type" != nfs4 ]] || { echo 'The management root must be local, not a NAS filesystem.' >&2; exit 1; }
if ! findmnt -rn --mountpoint "$root" -o PROPAGATION | grep -qw shared; then
  mount --make-rshared "$root"
fi
echo 'Local shared mount root is ready.'
