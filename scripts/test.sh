#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# No production DSN or MongoDB is used by these isolated tests.
go test ./core/resultsink ./core/task/stats ./core/grpc/server ./core/task/handler ./core/task/log ./core/spider/admin ./core/sys_exec -timeout 90s
go test ./core/controllers -run 'TestResultTaskScope|TestDataSourceBinding' -timeout 30s
go test ./core/models/service -run TestCollectionMetadata -timeout 30s
PYTHONPATH="$PWD/sdk/python" python3 -m unittest discover -s sdk/python/tests -v
python3 tools/test_inspect_storage.py
# Optional real MySQL tests are opt-in and create only dedicated temporary tables.
