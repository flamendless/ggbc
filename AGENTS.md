# AGENTS.md - GGBC Developer Guide

Gospel of Grace Baptist Church website - Go SSR + ConnectRPC + SQLite.

## Setup

Go builds require **CGO** and the **`sqlite_fts5`** build tag (set automatically by `./scripts/run.sh` and `Makefile`).

```bash
go mod download
cp .env.example .env
./scripts/run.sh generate
./scripts/run.sh migrate
./scripts/run.sh create-user -- -bootstrap -email pastor@example.com -password 'changeme123'
./scripts/run.sh dev
```

## Commands (`./scripts/run.sh`)

| Command | Description |
|---------|-------------|
| `dev` | generate → migrate → run server |
| `build` | generate → build binaries to `bin/` |
| `generate` | buf + sqlc + templ + enum stringer |
| `migrate` | goose up |
| `test` | `go test ./... -race` |
| `lint` | buf lint + go vet |
| `precommit` | gitleaks + fmt + vet + test |
| `create-user` | CLI user management |

Always use `go tool` for codegen tools (buf, sqlc, templ, goose, stringer).

## Conventions

- Domain values: typed enums in `internal/enums/` (go stringer + `ParseXToEnum`)
- Never compare raw strings in services - use enums
- DB stores `enum.String()` as UPPERCASE TEXT
- UTC in database; display timezone from client/env
- Schema changes: goose migration → sqlc queries → `sqlc generate`
- Proto changes: edit `api/proto/` → `buf lint` → `buf generate`
- Audit every mutating service method before success return
- `tbl_` prefix on all tables

## NEVER auto-apply migrations in agent sessions - user runs `./scripts/run.sh migrate`.
