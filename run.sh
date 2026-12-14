#!/usr/bin/env bash
# Build and run the Tapewise Turing Machine simulator (macOS / Linux).
#
#   ./run.sh                      interactive mode
#   ./run.sh -m pairs -i aabaa    any tapewise flags are passed through
#   ./run.sh test                 run the test suite instead
set -euo pipefail
cd "$(dirname "$0")"

if ! command -v go >/dev/null 2>&1; then
  echo "Go is not installed. Install it with:  brew install go"
  echo "or download it from https://go.dev/dl/  (Go 1.21 or newer)."
  exit 1
fi

if [ "${1:-}" = "test" ]; then
  exec go test ./...
fi

echo "Building tapewise with $(go version)..."
go build -o tapewise .
exec ./tapewise "$@"
