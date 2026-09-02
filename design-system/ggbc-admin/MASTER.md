# GGBC Admin - Design System Master

> **LOGIC:** When building a specific page, first check `design-system/ggbc-admin/pages/[page-name].md`.
> If that file exists, its rules **override** this Master file.

**Project:** GGBC Admin  
**Stack:** Go SSR + templ + htmx (no SPA)  
**Style:** Soft UI Evolution - professional, content-first, church-branded  
**Dials:** Variance 4 | Motion 3 (subtle) | Density 7 (standard dashboard)

---

## Brand Alignment

Admin inherits the public site palette from `web/static/css/landing.css` and extends it with admin-specific semantic tokens.

### Color Palette

| Role | Hex | CSS Variable | Usage |
|------|-----|--------------|-------|
| Primary | `#0038a8` | `--admin-primary` | Sidebar, links, focus ring |
| Primary Dark | `#002878` | `--admin-primary-dark` | Sidebar hover, pressed |
| Accent | `#d4af37` | `--admin-accent` | Active nav indicator, highlights |
| Background | `#f1f3f8` | `--admin-bg` | Page canvas |
| Surface | `#ffffff` | `--admin-surface` | Cards, tables, forms |
| Foreground | `#1a1d26` | `--admin-fg` | Primary text |
| Muted FG | `#5a6172` | `--admin-fg-muted` | Secondary text, labels |
| Border | `#c5cad6` | `--admin-border` | Dividers, input borders |
| Muted BG | `#f8f9fc` | `--admin-muted` | Table header, hover rows |
| Success | `#059669` | `--admin-success` | Published, active |
| Warning | `#d97706` | `--admin-warning` | Draft, pending |
| Destructive | `#dc2626` | `--admin-destructive` | Delete, errors |

### Typography

- **Headings:** Roboto Slab (`--font-heading`) - page titles, stat values
- **Body:** Source Sans 3 (`--font-body`) - UI text, tables, forms
- **Scale:** 0.8125rem labels · 1rem body · 1.5rem h2 · 1.75rem h1

### Spacing (Density 7)

| Token | Value | Usage |
|-------|-------|-------|
| `--space-xs` | 4px | Badge padding |
| `--space-sm` | 8px | Icon gaps |
| `--space-md` | 16px | Card padding, form gaps |
| `--space-lg` | 24px | Section gaps |
| `--space-xl` | 32px | Page padding |
| `--sidebar-width` | 240px | Desktop sidebar |
| `--topbar-height` | 56px | Mobile header |

### Shadows & Radius

- `--shadow-sm`: subtle card lift
- `--shadow-md`: dropdowns, modals
- `--radius-sm`: 6px (badges, inputs)
- `--radius-md`: 12px (cards, tables)
- `--transition`: 200ms ease

---

## Layout Pattern

```
┌─────────────────────────────────────────────┐
│ [Sidebar 240px]  │  [Main content area]     │
│  Logo + nav      │  Page header + actions   │
│  Active = gold   │  Stats row (dashboard)   │
│  bar indicator   │  Table / form / content  │
│  Logout bottom   │                          │
└─────────────────────────────────────────────┘
```

**Mobile (<768px):** Sidebar becomes off-canvas drawer; top bar with hamburger + page title.

### Navigation

| Label | Path | Icon (Lucide) |
|-------|------|---------------|
| Dashboard | `/admin` | `layout-dashboard` |
| Lessons | `/admin/lessons` | `book-open` |
| Content | `/admin/content` | `file-text` |
| Users | `/admin/users` | `users` |
| Audit Logs | `/admin/audit-logs` | `scroll-text` |
| Downloads | `/admin/downloads` | `download` |

Active item: gold left border + muted background. Permission-gated items hidden server-side (Users = superuser only).

---

## Component Specs

### Status Badges

| Status | Class | Color |
|--------|-------|-------|
| PUBLISHED / ACTIVE | `.badge--success` | Green |
| DRAFT / PENDING | `.badge--warning` | Amber |
| ARCHIVED / INACTIVE | `.badge--muted` | Gray |
| ERROR | `.badge--destructive` | Red |

### Data Tables

- Wrap in `.table-scroll` for horizontal overflow on mobile
- Sticky thead on long lists
- Row hover: `--admin-muted` background
- Empty state component when no rows

### Forms

- Two-column grid on desktop (`.form-grid`)
- Required fields marked with `*` and `aria-required`
- Inline error alerts above form
- Primary submit right-aligned in `.form-actions`
- File upload with dashed drop zone styling

### Buttons

| Variant | Usage |
|---------|-------|
| `.btn--primary` | Create, Save, Submit (blue) |
| `.btn--accent` | Publish, highlight CTA (gold) |
| `.btn--secondary` | Cancel, back (outline) |
| `.btn--ghost` | Tertiary actions |

All buttons: min-height 44px touch target, `cursor: pointer`, 200ms transition.

### Login Page

- Centered card on `--admin-bg` with church logo
- No sidebar; link back to public site
- Branded header stripe (blue + gold)

---

## Motion

- Page load: none (SSR)
- Hover/focus: 200ms opacity and background transitions
- Sidebar drawer: 250ms transform
- Respect `prefers-reduced-motion: reduce` - disable transforms

---

## Anti-Patterns

- ❌ Emojis as icons - use Lucide SVG
- ❌ Pico CSS defaults bleeding through - admin uses `admin.css` only
- ❌ Full-width tables without scroll wrapper on mobile
- ❌ Hiding required field indicators
- ❌ Layout-shifting hover transforms on table rows
- ❌ Showing Users nav to non-superusers

---

## Pre-Delivery Checklist

- [ ] GGBC blue/gold brand consistent with public site
- [ ] Lucide icons initialized on every admin page
- [ ] Active nav state passed from handler
- [ ] Tables wrapped in `.table-scroll`
- [ ] Status badges for enum values
- [ ] Focus rings visible (WCAG AA)
- [ ] Tested at 375px, 768px, 1024px
- [ ] `prefers-reduced-motion` respected
