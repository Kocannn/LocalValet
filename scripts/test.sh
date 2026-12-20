#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

echo "==> [1/3] Frontend typecheck & build"
npm --prefix frontend run build

echo "==> [2/3] Go tests (domain, infrastructure, usecase, platform subpackages, root)"
go test -timeout 30s \
  . \
  ./internal/domain/... \
  ./internal/infrastructure/... \
  ./internal/usecase/... \
  ./internal/platform/linux/dns \
  ./internal/platform/linux/project \
  ./internal/platform/linux/ssl \
  ./internal/platform/linux/vhost

echo "==> [3/3] Wails production build"
wails build -tags webkit2_41

echo "All checks passed."
