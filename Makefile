.PHONY: generate migrate test build dev lint

export CGO_ENABLED ?= 1
export GOFLAGS ?= -tags=sqlite_fts5

generate:
	./scripts/run.sh generate

migrate:
	./scripts/run.sh migrate

test:
	go test ./... -race -count=1

build:
	./scripts/run.sh build

dev:
	./scripts/run.sh dev

lint:
	./scripts/run.sh lint