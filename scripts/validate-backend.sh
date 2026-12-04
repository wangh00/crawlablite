#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go build -trimpath -o "${TMPDIR:-/tmp}/crawlablite-validate" ./backend
