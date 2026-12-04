#!/bin/bash
set -e
umask 077
tmp=$(mktemp -d /tmp/crawlablite-mongo-init.XXXXXX)
printf '%s' "$MONGO_APP_USERNAME" > "$tmp/user"
printf '%s' "$MONGO_APP_PASSWORD" > "$tmp/password"
mongo --quiet --host 127.0.0.1 "$MONGO_INITDB_DATABASE" <<EOF
var appUser=cat("$tmp/user"), appPassword=cat("$tmp/password");
if (!appUser || !appPassword) {quit(1);}
db.createUser({user:appUser,pwd:appPassword,roles:[{role:"readWrite",db:"crawlablite"}]});
EOF
