#!/usr/bin/env bash
# One-time conversion from this project's five legacy named volumes to ./data.
set -euo pipefail
cd "$(dirname "$0")/.."
[ "${1:-}" == --apply ] || { echo 'Usage: bash scripts/migrate-volumes.sh --apply (stops this project; preserves original volumes)' >&2; exit 1; }
[ -f .env ] || { echo 'Restore the original .env before converting.' >&2; exit 1; }
[ ! -e data ] || { echo 'data/ already exists; refusing to merge/overwrite.' >&2; exit 1; }
volumes=(crawlablite_mongo_data crawlablite_master_metadata crawlablite_master_files crawlablite_master_workspace crawlablite_master_logs)
parts=(mongo metadata files workspace logs)
for v in "${volumes[@]}"; do docker volume inspect "$v" >/dev/null; done
# Do not pretend a cold copy is safe while pending/running tasks exist.
docker exec -i crawlablite-mongo-1 sh -c 'exec mongo --quiet --username "$MONGO_APP_USERNAME" --password "$MONGO_APP_PASSWORD" --authenticationDatabase crawlablite crawlablite' <<'JS'
if (db.tasks.count({status:{$in:["running","pending"]}})>0) {print("Wait for active tasks first");quit(42);}
quit(0);
JS
# Only convert if these are still the actual mounts, not stale retained volumes.
[ "$(docker inspect crawlablite-mongo-1 --format '{{range .Mounts}}{{if eq .Destination "/data/db"}}{{.Name}}{{end}}{{end}}')" == crawlablite_mongo_data ] || exit 1
[ "$(docker inspect crawlablite-master-1 --format '{{range .Mounts}}{{if eq .Destination "/root/.crawlablite"}}{{.Name}}{{end}}{{end}}')" == crawlablite_master_metadata ] || exit 1
bash stop.sh
[ "$(docker inspect crawlablite-mongo-1 --format '{{.State.ExitCode}}')" == 0 ] || { echo 'Mongo did not shut down cleanly; do not copy.' >&2; exit 1; }
umask 077
stage=$(mktemp -d "$PWD/data.import.XXXXXX")
for i in "${!volumes[@]}"; do
  v="${volumes[$i]}"; part="${parts[$i]}"; mkdir -p "$stage/$part"
  docker run --rm --network none --user 0 --entrypoint bash \
    --mount "type=volume,src=$v,dst=/source,readonly,volume-nocopy" \
    --mount "type=bind,src=$stage/$part,dst=/target" \
    crawlablite:local -c 'set -euo pipefail; tar --numeric-owner -cpf - -C /source . | tar --numeric-owner -xpf - -C /target'
  # Compare contents, symlinks, UID/GID and permissions before committing the staged directory.
  docker run --rm --network none --user 0 --entrypoint python \
    --mount "type=volume,src=$v,dst=/source,readonly,volume-nocopy" \
    --mount "type=bind,src=$stage/$part,dst=/target,readonly" \
    --mount "type=bind,src=$PWD/tools/verify_tree.py,dst=/verify.py,readonly" \
    crawlablite:local /verify.py /source /target
  echo "Verified $v -> data/$part"
done
mkdir -p "$stage/mongo-config" "$stage/workers"
mv "$stage" data
{
 echo 'layout=1';echo 'role=master';echo "architecture=$(uname -m)"
 [ ! -f data/metadata/result-sink.key ] || echo 'result_sink_key_required=1'
} > .crawlablite-portable
chmod 600 .env .crawlablite-portable
echo 'Converted into ./data. Original volumes are retained. Start with bash start.sh 0 start lite.'
