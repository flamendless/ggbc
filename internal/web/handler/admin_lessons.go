package handler

import (
	"net/http"
	"strings"

	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/web/flash"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) AdminLessons(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_LESSON_READ)
	if !ok {
		return
	}
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	view := strings.TrimSpace(r.URL.Query().Get("view"))
	if view == "" {
		view = "kanban"
	}
	var rows []db.TblLesson
	if q != "" {
		rows, _ = p.deps.Lessons.Search(ctx, q, 100, 0)
	} else {
		rows, _ = p.deps.Lessons.List(ctx, enums.LESSON_STATUS_UNDEFINED, 100, 0)
	}
	k := pages.LessonsKanbanData{View: view, Query: q, CanManage: p.deps.Perms.UserTypeHasPermission(claims.UserType, enums.PERMISSION_LESSON_MANAGE)}
	for _, l := range rows {
		card := pages.LessonKanbanCard{
			ID: l.ID, Title: l.Title, Status: l.Status, ScriptureRef: l.ScriptureRef,
			Slug: l.Slug, Anonymous: !l.CreatedBy.Valid || strings.TrimSpace(l.CreatedBy.String) == "",
		}
		st := enums.ParseLessonStatusToEnum(l.Status)
		switch st {
		case enums.LESSON_STATUS_PUBLISHED:
			k.Published = append(k.Published, card)
		case enums.LESSON_STATUS_ARCHIVED:
			k.Archived = append(k.Archived, card)
		default:
			if card.Anonymous {
				k.Review = append(k.Review, card)
			} else {
				k.Draft = append(k.Draft, card)
			}
		}
	}
	var tableItems []pages.LessonItem
	for _, l := range rows {
		tableItems = append(tableItems, pages.LessonItem{ID: l.ID, Title: l.Title, Slug: l.Slug, Status: l.Status})
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminLessons(tableItems, k, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(ctx, w)
}

func (p *Pages) AdminLessonSetStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_LESSON_MANAGE)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		flash.SetError(w, "Invalid form submission.")
		http.Redirect(w, r, constants.RouteAdminLessons, http.StatusSeeOther)
		return
	}
	id := r.PathValue("id")
	status := enums.ParseLessonStatusToEnum(r.FormValue("status"))
	if !status.IsValid() {
		flash.SetError(w, "Invalid status.")
		http.Redirect(w, r, constants.RouteAdminLessons, http.StatusSeeOther)
		return
	}
	if _, err := p.deps.Lessons.SetStatus(r.Context(), claims.UserID, id, p.clientIP(r), status); err != nil {
		flash.SetError(w, errs.UserMessage(err))
	} else {
		flash.SetSuccess(w, "Lesson status updated.")
	}
	http.Redirect(w, r, constants.RouteAdminLessons+"?view=kanban", http.StatusSeeOther)
}