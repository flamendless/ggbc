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

## Implemented features

Admin accounts use three **user types** with default permissions: **SUPERUSER** (all permissions), **EDITOR** (lessons, content, media), and **VIEWER** (read lessons/content, audit logs). The ConnectRPC API checks these permissions on mutating and sensitive read calls. The server-rendered admin UI requires a valid login for all `/admin/*` pages except login; only the **Users** screen additionally restricts access to superusers (other admin screens do not yet hide actions by role).

| Module / feature | Short description | Need auth? | Role / permission access |
|------------------|-------------------|------------|---------------------------|
| **Public site** | | | |
| Home / landing | Homepage: site settings, vision/mission/goals, service schedule bar, ministries, showcase carousel, lesson highlights | No | Public |
| Lessons (`/lessons`) | Browse and search published lessons; filter by Bible book | No | Public |
| Lesson downloads (`/downloads/{id}`) | Download uploaded lesson files or redirect to a Google Drive link; logs downloads | No | Public |
| Static assets (`/static/`) | Public CSS, JavaScript, and images | No | Public |
| Health check (`/healthz`) | Liveness probe | No | Public |
| **Authentication & users** | | | |
| Admin login / logout | Session via PASETO access/refresh cookies (Argon2id passwords) | Login: no. Logout: yes | Any authenticated user to log out |
| Password recovery (API) | Forgot-password and reset-password (ConnectRPC) | No (public RPC endpoints) | Public |
| Token refresh (API) | Refresh access tokens (ConnectRPC) | No (public RPC endpoint) | Public |
| User management (API) | List, get, create, deactivate users; set user type | Yes | `USER_MANAGE` — SUPERUSER only |
| Users admin (`/admin/users`) | View admin accounts | Yes | SUPERUSER only (UI enforced) |
| `create-user` CLI | Bootstrap first superuser or create users locally | No (CLI + DB access) | Operator |
| **Admin panel (SSR)** | | | |
| Dashboard (`/admin`) | Overview (e.g. lesson count) | Yes | Any authenticated admin |
| Lessons (`/admin/lessons`) | List, search, and create lessons (file upload or Google Drive) | Yes | Any authenticated admin; API mutations need `LESSON_MANAGE` (SUPERUSER, EDITOR) |
| Content (`/admin/content`) | Manage keyed pages: About, History, Mission, Vision, Goals | Yes | Any authenticated admin; API upsert/publish need `CONTENT_MANAGE` (SUPERUSER, EDITOR) |
| Site settings (`/admin/settings`) | Church address, main verse, maps embed, social URLs, pastor profile and photo | Yes | Any authenticated admin |
| Schedules (`/admin/schedules`) | CRUD service times (days, times, sort order) | Yes | Any authenticated admin |
| Ministries (`/admin/ministries`) | CRUD ministries and gallery images | Yes | Any authenticated admin |
| Showcase (`/admin/showcase`) | CRUD homepage showcase images | Yes | Any authenticated admin |
| Audit logs (`/admin/audit-logs`) | Read append-only audit history | Yes | Any authenticated admin; API list needs `AUDIT_READ` (SUPERUSER, VIEWER) |
| Download logs (`/admin/downloads`) | View lesson download activity | Yes | Any authenticated admin |
| **ConnectRPC API** | | | |
| Auth service | Login, logout, refresh, forgot/reset password | See auth rows above | See auth rows above |
| Lesson service | List/get/search lessons, series, tags; create, publish, delete | Yes (except public login-style auth calls) | Reads: any authenticated user. Create/publish/delete: `LESSON_MANAGE` (SUPERUSER, EDITOR). Update lesson: not implemented |
| Content service | List/get pages; upsert and publish | Yes | Reads: any authenticated user. Upsert/publish: `CONTENT_MANAGE` (SUPERUSER, EDITOR) |
| Audit service | List audit entries | Yes | `AUDIT_READ` (SUPERUSER, VIEWER) |
| Media service | List media assets | Yes | Any authenticated user (`MEDIA_MANAGE` reserved for future upload APIs) |
| User service | User CRUD (partial) | Yes | `USER_MANAGE` (SUPERUSER only). `UpdateUser`: not implemented |
| **Cross-cutting** | | | |
| Audit trail | Records mutating actions to `tbl_audit_logs` | N/A | Automatic on service mutations |
| CSRF protection | CSRF tokens on admin forms | N/A | Browser sessions |
| Login rate limiting | Throttles repeated login attempts | N/A | Public login endpoint |

## AI / LLM disclaimer

Parts of this project were developed with assistance from AI and large language model (LLM) tools, including code generation, refactoring, documentation, and design suggestions.

- Generated output was reviewed and edited by humans before use.
- AI-assisted content does not replace pastoral, theological, or legal judgment. Church-facing copy and doctrine remain the responsibility of church leadership.
- No warranty is offered regarding correctness, security, or fitness for a particular purpose beyond what is stated in the [LICENSE](LICENSE).

## License

MIT - see [LICENSE](LICENSE).
