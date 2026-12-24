#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

export PATH="${HOME}/go/bin:${PATH}"
export CGO_ENABLED="${CGO_ENABLED:-1}"
export GOFLAGS="${GOFLAGS:--tags=sqlite_fts5}"

load_env() {
  if [[ -f .env ]]; then
    set -a
    # shellcheck disable=SC1091
    source .env
    set +a
  fi
}

version_ldflags() {
  local commit tag
  # rev-parse prints "HEAD" to stdout even when it fails (e.g. no commits yet);
  # use --verify and assign outside $() so a failed rev-parse cannot append "unknown".
  commit="$(git rev-parse --verify HEAD 2>/dev/null)" || commit="unknown"
  tag="$(git describe --tags --exact-match 2>/dev/null || true)"
  printf '%s' "-X github.com/flamendless/ggbc/internal/version.Commit=${commit} -X github.com/flamendless/ggbc/internal/version.Tag=${tag}"
}

DB_PATH="${DB_PATH:-./data/ggbc.db}"
export DB_PATH

cmd_generate() {
  echo "generate: buf..."
  go tool buf generate
  echo "generate: sqlc..."
  go tool sqlc generate
  echo "generate: templ..."
  go tool templ generate ./web/templates/...
  echo "generate: enums..."
  go generate ./internal/enums/...
}

cmd_goose() {
  load_env
  mkdir -p "$(dirname "$DB_PATH")"
  go tool goose -dir db/migrations sqlite3 "$DB_PATH" "$@"
}

cmd_migrate() {
  load_env
  mkdir -p "$(dirname "$DB_PATH")"
  cmd_goose "up"
}

cmd_dev() {
  load_env
  cmd_generate
  cmd_migrate
  mkdir -p data uploads
  go run -ldflags "$(version_ldflags)" ./cmd/server
}

cmd_build() {
  load_env
  cmd_generate
  mkdir -p bin
  go build -ldflags "$(version_ldflags)" -o bin/ggbc-server ./cmd/server
  go build -ldflags "$(version_ldflags)" -o bin/ggbc-create-user ./cmd/create_user
}

cmd_test() {
  go test ./... -race -count=1
}

cmd_lint() {
  go tool buf lint
  go vet ./...
}

cmd_precommit() {
  "${ROOT}/scripts/pre-commit.sh"
}

cmd_create_user() {
  load_env
  cmd_migrate
  go run ./cmd/create_user "$@"
}

usage() {
  cat <<EOF
Usage: ./scripts/run.sh <command>

Commands:
  dev          generate, migrate, run server
  build        generate and build binaries
  generate     buf + sqlc + templ + enums
  migrate      apply goose migrations
  test         go test ./...
  lint         buf lint + go vet
  precommit    run pre-commit checks
  create-user  run create_user CLI (pass args after --)
EOF
}

main() {
  local cmd="${1:-}"
  shift || true
  case "$cmd" in
    dev) cmd_dev ;;
    build) cmd_build ;;
    generate) cmd_generate ;;
    migrate) cmd_migrate ;;
    goose) cmd_goose "$@" ;;
    test) cmd_test ;;
    lint) cmd_lint ;;
    precommit) cmd_precommit ;;
    create-user) cmd_create_user "$@" ;;
    -h|--help|help|"") usage ;;
    *) echo "unknown command: $cmd" >&2; usage; exit 1 ;;
  esac
}

main "$@"
