# GGBC

Website and admin panel for **Gospel of Grace Baptist Church** - a Go server-rendered app with a public landing page and authenticated admin area.

## Prerequisites

- [Go](https://go.dev/dl/) 1.26+
- Git

## Setup

```bash
go mod download
cp .env.example .env
./scripts/run.sh generate
./scripts/run.sh migrate
./scripts/run.sh create-user -- -bootstrap -email admin@example.com -password 'changeme123'
```

Edit `.env` as needed (database path, secrets, timezone, etc.). The bootstrap user is created only on first run when no users exist.

## Run

```bash
./scripts/run.sh dev
```

The server starts at `http://localhost:8080` by default (`PORT` in `.env`).

## Tech stack

| Layer | Technology |
|-------|------------|
| Language | Go |
| Rendering | [templ](https://templ.guide/) (SSR) |
| API | [ConnectRPC](https://connectrpc.com/) + Protocol Buffers |
| Database | SQLite ([goose](https://github.com/pressly/goose) migrations, [sqlc](https://sqlc.dev/) queries) |
| Auth | PASETO v4, Argon2id password hashing |
| Admin UI | [htmx](https://htmx.org/), [Pico CSS](https://picocss.com/) |
| Public site | Custom CSS, vanilla JS |
| Codegen | buf, sqlc, templ, go stringer |

## AI / LLM disclaimer

Parts of this project were developed with assistance from AI and large language model (LLM) tools, including code generation, refactoring, documentation, and design suggestions.

- Generated output was reviewed and edited by humans before use.
- AI-assisted content does not replace pastoral, theological, or legal judgment. Church-facing copy and doctrine remain the responsibility of church leadership.
- No warranty is offered regarding correctness, security, or fitness for a particular purpose beyond what is stated in the [LICENSE](LICENSE).

## License

MIT - see [LICENSE](LICENSE).
