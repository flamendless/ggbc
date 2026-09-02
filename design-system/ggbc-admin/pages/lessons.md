# Lessons Page Overrides

> Overrides `design-system/ggbc-admin/MASTER.md`

## List Page (`/admin/lessons`)

- **Header:** "Lessons" + primary CTA "New Lesson" (right-aligned)
- **Toolbar:** Search input with icon + filter by status (future)
- **Table columns:** Title · Status badge · Slug · Actions (Download link)
- **Empty state:** Book icon + "No lessons yet" + CTA to create

## Create Page (`/admin/lessons/new`)

- **Breadcrumb:** Lessons → New Lesson
- **Form sections:**
  1. Basic info (title, slug, description)
  2. Scripture (ref, bible book)
  3. Source (upload vs Google Drive - toggle visibility via JS or show both with helper text)
- **Actions:** Cancel (secondary, → list) · Create (primary)

## Future Pages (not yet routed)

- Edit: `/admin/lessons/{id}` - same form + Publish/Delete actions
- Status workflow: DRAFT → PUBLISHED with confirmation
