#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if command -v gitleaks >/dev/null 2>&1; then
  gitleaks protect --staged --no-banner
fi

gofmt -w $(git diff --cached --name-only --diff-filter=ACM | grep '\.go$' || true)

go vet ./...
go test ./... -race -count=1
