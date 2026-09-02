# Login Page Overrides

> Overrides `design-system/ggbc-admin/MASTER.md`

## Layout

- **No sidebar** - standalone centered card, max-width 420px
- Vertical center on viewport (min-height 100vh)
- Church logo above form title
- Footer link: "← Back to website" → `/`

## Components

- `.login-card` - white surface, shadow-md, gold top border (4px)
- `.login-card__header` - logo + "Admin Sign In" title
- Error alert: `.alert--error` above form fields

## Form

- `autocomplete="email"` and `autocomplete="current-password"`
- Submit button full-width primary
- No "remember me" (session cookie handled server-side)
