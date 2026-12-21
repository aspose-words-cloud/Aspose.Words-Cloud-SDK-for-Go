#!/usr/bin/env bash
set -euo pipefail

sdk_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd -- "$sdk_root/${1:?A test directory is required}"

# Install the report converter outside the module so its go.mod stays unchanged.
go install github.com/jstemmer/go-junit-report/v2@latest
go test ./tests/... -v -timeout 1h 2>&1 | go-junit-report > "$sdk_root/testReport.xml"
