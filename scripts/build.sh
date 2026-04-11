#!/usr/bin/env bash
set -euo pipefail

# build.sh — builds the Vue frontend then compiles the Go binary.

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

echo "==> Building frontend..."
cd web/frontend
pnpm install --frozen-lockfile
pnpm build
cd "$REPO_ROOT"

echo "==> Building backend..."
cd backend
go build -o "$REPO_ROOT/trace-hub" ./cmd/agent/
cd "$REPO_ROOT"

echo "==> Done. Run ./trace-hub to start."
·