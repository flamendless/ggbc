# GGBC frontend stack

How to implement distinctive UI in the Gospel of Grace Baptist Church repo without fighting existing patterns.

## Layout surfaces

| Surface | Layout templ | Primary CSS | JS |
|---------|--------------|-------------|-----|
| Simple SSR pages | `web/templates/layout.templ` (`Layout`) | Pico CSS CDN + `web/static/css/ggbc.css` | htmx 2.x |
| Public landing | `web/templates/landing.templ` (`LandingLayout`) | `web/static/css/landing.css` | `web/static/js/landing.js`, Lucide |
| Admin | `web/templates/layout.templ` (`AdminLayout`) | `web/static/css/admin.css` | `web/static/js/admin.js`, Lucide |

Page bodies live under `web/templates/pages/` and shared fragments under `web/templates/admin/`.

## Design tokens (public landing)

Define and consume variables in `landing.css` `:root` — do not scatter new hex values in templ.

| Token | Role |
|-------|------|
| `--ggbc-blue`, `--ggbc-blue-dark`, `--ggbc-gold` | Brand primaries |
| `--ggbc-cream`, `--ggbc-cream-section` | Page/section backgrounds |
| `--ggbc-gray-*` | Text and borders |
| `--font-heading`, `--font-body` | Typography |
| `--section-pad`, `--header-height`, `--top-offset` | Layout rhythm |

Public aesthetic direction: **editorial / minimal** — generous section padding, serif headings, calm cream fields, restrained motion.

## templ conventions

- Components are Go packages: `package templates` with `templ Name(...) { ... }`.
- Pass dynamic regions as `templ.Component` children when composing pages.
- Use `CSRFField` for mutating forms; keep semantics accessible (landmarks, labels, focus order).
- Static assets: `/static/images/...`, `/static/css/...`, `/static/js/...`.

## CSS conventions

- Prefer BEM-like blocks already in landing/admin CSS (e.g. `admin__sidebar`, section classes in landing).
- Add new rules to the correct file (`landing.css` vs `admin.css` vs `ggbc.css`), not inline styles in templ.
- Motion: CSS transitions first (`--transition`); avoid heavy JS animation on content pages.
- Respect `scroll-padding-top` / `--top-offset` when adding fixed headers or announcement bars.

## htmx

Used on lightweight SSR flows in `Layout`. Preserve progressive enhancement: core actions work without JS; htmx enhances in-place updates.

## Standalone HTML creatives

For banners, social sizes, or one-off mockups (see `banner-design`, `design` social photos):

- Self-contained HTML + embedded or linked CSS; exact pixel dimensions in a sized root container.
- Pull brand colors/fonts from landing tokens or `node .cursor/skills/brand/scripts/inject-brand-context.cjs` when `docs/brand-guidelines.md` exists.
- Export via browser screenshot at 2× device scale when delivering raster assets.

## Checklist before PR

1. `./scripts/run.sh generate` if any `.templ` file changed
2. `./scripts/run.sh lint` when touching Go or proto (CSS-only changes: smoke-test in browser)
3. Contrast ≥ 4.5:1 for body text; one clear CTA per hero/banner
4. No new framework unless the issue explicitly requests it