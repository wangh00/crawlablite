#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
mkdir -p images
images=(crawlablite:local)
if ! { [ -f .crawlablite-portable ] && grep -q '^role=worker$' .crawlablite-portable; }; then images+=(crawlablite-mongo:4.2); fi
# A fixed environment is optional for legacy images, required when declared.
# Save it too so an offline host can build the next release without downloading.
base=$(docker image inspect --format '{{index .Config.Labels "org.crawlablite.runtime-environment.ref"}}' crawlablite:local)
if [ -n "$base" ] && [ "$base" != '<no value>' ]; then
  expected=$(docker image inspect --format '{{index .Config.Labels "org.crawlablite.runtime-environment.id"}}' crawlablite:local)
  actual=$(docker image inspect --format '{{.Id}}' "$base")
  kind=$(docker image inspect --format '{{index .Config.Labels "org.crawlablite.runtime-environment"}}' "$base")
  [ "$actual" = "$expected" ] && [ "$kind" = 1 ] || { echo 'Runtime environment identity mismatch; refusing export.' >&2; exit 1; }
  images+=("$base")
fi
# Atomic replacement; no partial bundle is used after an interrupted export.
docker image save -o images/crawlablite-images.tar.tmp "${images[@]}"
mv images/crawlablite-images.tar.tmp images/crawlablite-images.tar
chmod 600 images/crawlablite-images.tar
