---
name: frontend-design
description: Create distinctive, production-grade frontend interfaces with high design quality. Use when building web components, pages, banners, social creatives, or marketing HTML. Generates polished HTML/CSS (and JS when needed) that avoids generic AI aesthetics. Pair with brand and ui-ux-pro-max for research; use ggbc-stack reference when editing this repository.
argument-hint: "[page|component|banner|creative]"
license: MIT
metadata:
  author: claudekit
  version: "1.0.0"
---

This skill guides creation of distinctive, production-grade frontend interfaces that avoid generic "AI slop" aesthetics. Implement real working code with exceptional attention to aesthetic details and creative choices.

The user provides frontend requirements: a component, page, application, or interface to build. They may include context about the purpose, audience, or technical constraints.

## Design Thinking

Before coding, understand the context and commit to a BOLD aesthetic direction:
- **Purpose**: What problem does this interface solve? Who uses it?
- **Tone**: Pick an extreme: brutally minimal, maximalist chaos, retro-futuristic, organic/natural, luxury/refined, playful/toy-like, editorial/magazine, brutalist/raw, art deco/geometric, soft/pastel, industrial/utilitarian, etc. There are so many flavors to choose from. Use these for inspiration but design one that is true to the aesthetic direction.
- **Constraints**: Technical requirements (framework, performance, accessibility).
- **Differentiation**: What makes this UNFORGETTABLE? What's the one thing someone will remember?

**CRITICAL**: Choose a clear conceptual direction and execute it with precision. Bold maximalism and refined minimalism both work - the key is intentionality, not intensity.

Then implement working code (HTML/CSS/JS, React, Vue, etc.) that is:
- Production-grade and functional
- Visually striking and memorable
- Cohesive with a clear aesthetic point-of-view
- Meticulously refined in every detail

## Frontend Aesthetics Guidelines

Focus on:
- **Typography**: Choose fonts that are beautiful, unique, and interesting. Avoid generic fonts like Arial and Inter; opt instead for distinctive choices that elevate the frontend's aesthetics; unexpected, characterful font choices. Pair a distinctive display font with a refined body font.
- **Color & Theme**: Commit to a cohesive aesthetic. Use CSS variables for consistency. Dominant colors with sharp accents outperform timid, evenly-distributed palettes.
- **Motion**: Use animations for effects and micro-interactions. Prioritize CSS-only solutions for HTML. Use Motion library for React when available (Use `anime.js` for animations: `./references/animejs.md`). Focus on high-impact moments: one well-orchestrated page load with staggered reveals (animation-delay) creates more delight than scattered micro-interactions. Use scroll-triggering and hover states that surprise.
- **Spatial Composition**: Unexpected layouts. Asymmetry. Overlap. Diagonal flow. Grid-breaking elements. Generous negative space OR controlled density.
- **Backgrounds & Visual Details**: Create atmosphere and depth rather than defaulting to solid colors. Add contextual effects and textures that match the overall aesthetic. Apply creative forms like gradient meshes, noise textures, geometric patterns, layered transparencies, dramatic shadows, decorative borders, custom cursors, and grain overlays.

NEVER use generic AI-generated aesthetics like overused font families (Inter, Roboto, Arial, system fonts), cliched color schemes (particularly purple gradients on white backgrounds), predictable layouts and component patterns, and cookie-cutter design that lacks context-specific character.

Interpret creatively and make unexpected choices that feel genuinely designed for the context. No design should be the same. Vary between light and dark themes, different fonts, different aesthetics. NEVER converge on common choices (Space Grotesk, for example) across generations.

**IMPORTANT**: Match implementation complexity to the aesthetic vision. Maximalist designs need elaborate code with extensive animations and effects. Minimalist or refined designs need restraint, precision, and careful attention to spacing, typography, and subtle details. Elegance comes from executing the vision well.

Remember: Claude is capable of extraordinary creative work. Don't hold back, show what can truly be created when thinking outside the box and committing fully to a distinctive vision.

## When to Use (vs sibling skills)

| Need | Skill |
|------|-------|
| Distinctive HTML/CSS layout, motion, visual art direction | **frontend-design** (this skill) |
| shadcn/ui + Tailwind in React/Next apps | `ui-styling` |
| CSV-backed UX research, stack-specific tips | `ui-ux-pro-max` |
| Brand colors, voice, asset rules | `brand` |
| Token JSON/CSS variable architecture | `design-system` |
| Fixed-dimension banners / social export | `banner-design` (uses this skill for HTML/CSS) |

## GGBC website (this repository)

GGBC is Go SSR with **templ**, static CSS, **htmx** on simple pages, and a separate editorial landing + admin shell. Do not introduce React or Tailwind unless explicitly requested.

**Before editing public or admin UI here**, read `references/ggbc-stack.md` and reuse existing tokens in `web/static/css/landing.css` and `web/static/css/admin.css`.

**Codegen:** After templ changes, run `./scripts/run.sh generate` (do not hand-edit `*_templ.go`).

**Brand:** For church-facing work, prefer GGBC palette (Philippine blue `#0038a8`, gold `#d4af37`, cream backgrounds) and existing font pairing (Roboto Slab + Source Sans 3) unless the task is explicitly exploring alternate art direction (e.g. campaign banners).

## References

| Topic | File |
|-------|------|
| anime.js patterns | `references/animejs.md` |
| GGBC templ, CSS, layouts | `references/ggbc-stack.md` |

## Related skills

`brand`, `design-system`, `ui-styling`, `ui-ux-pro-max`, `banner-design`, `design`