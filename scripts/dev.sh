#!/usr/bin/env bash
set -euo pipefail

# dev.sh — starts the Go backend in dev mode.
# Run web/frontend pnpm dev separately.

export GIN_MODE=debug

cd "$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/backend"
exec go run ./cmd/agent/
