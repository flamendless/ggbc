package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/html"
	"github.com/flamendless/ggbc/internal/web/flash"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) AdminContent(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_READ)
	if !ok {
		return
	}
	ctx := r.Context()
	pagesList, _ := p.deps.Content.List(ctx)
	items := make([]pages.ContentItem, 0, len(pagesList))
	for _, pg := range pagesList {
		items = append(items, pages.ContentItem{Key: pg.PageKey, Title: pg.Title, Status: pg.Status})
	}
	selectedKey := strings.TrimSpace(r.URL.Query().Get("key"))
	var editor pages.ContentEditorData
	if selectedKey != "" {
		if pg, err := p.deps.Content.GetByKey(ctx, enums.ParseContentPageKeyToEnum(selectedKey)); err == nil {
			body := pg.BodyHtml
			if p.deps.Perms.UserTypeHasPermission(claims.UserType, enums.PERMISSION_CONTENT_MANAGE) {
				body = pg.BodyHtml
			}
			editor = pages.ContentEditorData{
				Key: pg.PageKey, Title: pg.Title, Body: body, Status: pg.Status,
				PreviewHTML: safeHTML(pg.BodyHtml),
				CanEdit: p.deps.Perms.UserTypeHasPermission(claims.UserType, enums.PERMISSION_CONTENT_MANAGE),
			}
			if pg.UpdatedBy.Valid {
				if u, err := p.deps.Auth.GetUser(ctx, pg.UpdatedBy.String); err == nil {
					editor.UpdatedBy = u.Email
				}
			}
			editor.UpdatedAt = pg.UpdatedAt.Format("Jan 2, 2006")
		}
	} else if len(items) > 0 {
		http.Redirect(w, r, constants.RouteAdminContent+"?key="+items[0].Key, http.StatusSeeOther)
		return
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminContent(items, editor, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(ctx, w)
}

func (p *Pages) AdminContentSave(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		flash.SetError(w, "Invalid form submission.")
		http.Redirect(w, r, constants.RouteAdminContent, http.StatusSeeOther)
		return
	}
	key := enums.ParseContentPageKeyToEnum(r.FormValue("key"))
	title := strings.TrimSpace(r.FormValue("title"))
	body := html.SanitizeRichContent(r.FormValue("body"))
	sortOrder, _ := strconv.ParseInt(r.FormValue("sort_order"), 10, 32)
	_, err := p.deps.Content.Upsert(r.Context(), claims.UserID, key, title, body, int32(sortOrder), p.clientIP(r))
	if err != nil {
		flash.SetError(w, errs.UserMessage(err))
		http.Redirect(w, r, constants.RouteAdminContent+"?key="+key.String(), http.StatusSeeOther)
		return
	}
	flash.SetSuccess(w, "Draft saved.")
	http.Redirect(w, r, constants.RouteAdminContent+"?key="+key.String(), http.StatusSeeOther)
}

func (p *Pages) AdminContentPublish(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		flash.SetError(w, "Invalid form submission.")
		http.Redirect(w, r, constants.RouteAdminContent, http.StatusSeeOther)
		return
	}
	key := enums.ParseContentPageKeyToEnum(r.FormValue("key"))
	if _, err := p.deps.Content.Publish(r.Context(), claims.UserID, key, p.clientIP(r)); err != nil {
		flash.SetError(w, errs.UserMessage(err))
	} else {
		flash.SetSuccess(w, "Content published.")
	}
	http.Redirect(w, r, constants.RouteAdminContent+"?key="+key.String(), http.StatusSeeOther)
}