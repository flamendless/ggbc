package handler

import (
	"io"
	"net/http"
	"strconv"

	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/service"
	"github.com/flamendless/ggbc/internal/web/flash"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) AdminShowcase(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	rows, err := p.deps.Showcase.List(r.Context())
	if err != nil {
		flash.SetError(w, "Showcase images are unavailable right now.")
		http.Redirect(w, r, constants.RouteAdmin, http.StatusSeeOther)
		return
	}
	items := make([]pages.ShowcaseItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, pages.ShowcaseItem{
			ID: row.ID, Title: row.Title, Status: row.Status, FilePath: row.FilePath, SortOrder: int(row.SortOrder),
		})
	}
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	csrfName, csrfToken := csrfToken(r)
	_ = pages.AdminShowcase(items, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminShowcaseNew(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminShowcaseForm(pages.ShowcaseFormData{}, "", p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminShowcaseCreate(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(service.GalleryImageMaxBytes + 1<<20); err != nil {
		p.renderShowcaseForm(w, r, claims, "The form is too large.", showcaseFormData(r), "")
		return
	}
	data := showcaseFormData(r)
	f, hdr, err := r.FormFile("image")
	if err != nil {
		p.renderShowcaseForm(w, r, claims, "An image file is required.", data, "")
		return
	}
	defer f.Close()
	_, err = p.deps.Showcase.Create(r.Context(), claims.UserID, showcaseInputFromForm(data), f, hdr.Filename, hdr.Size, hdr.Header.Get("Content-Type"), p.clientIP(r))
	if err != nil {
		p.renderShowcaseForm(w, r, claims, err.Error(), data, "")
		return
	}
	flash.SetSuccess(w, "Showcase image created successfully.")
	http.Redirect(w, r, constants.RouteAdminShowcase, http.StatusSeeOther)
}

func (p *Pages) AdminShowcaseEdit(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	row, err := p.deps.Showcase.Get(r.Context(), id)
	if err != nil {
		flash.SetError(w, "Showcase image not found.")
		http.Redirect(w, r, constants.RouteAdminShowcase, http.StatusSeeOther)
		return
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	data := showcaseFormFromRow(row)
	_ = pages.AdminShowcaseForm(data, id, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminShowcaseUpdate(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := r.ParseMultipartForm(service.GalleryImageMaxBytes + 1<<20); err != nil {
		p.renderShowcaseForm(w, r, claims, "The form is too large.", showcaseFormData(r), id)
		return
	}
	data := showcaseFormData(r)
	var file io.Reader
	var filename string
	var size int64
	var contentType string
	if f, hdr, err := r.FormFile("image"); err == nil && hdr.Size > 0 {
		defer f.Close()
		file = f
		filename = hdr.Filename
		size = hdr.Size
		contentType = hdr.Header.Get("Content-Type")
	}
	_, err := p.deps.Showcase.Update(r.Context(), claims.UserID, id, showcaseInputFromForm(data), file, filename, size, contentType, p.clientIP(r))
	if err != nil {
		p.renderShowcaseForm(w, r, claims, err.Error(), data, id)
		return
	}
	flash.SetSuccess(w, "Showcase image updated successfully.")
	http.Redirect(w, r, constants.RouteAdminShowcase, http.StatusSeeOther)
}

func (p *Pages) AdminShowcaseDelete(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := p.deps.Showcase.Delete(r.Context(), claims.UserID, id, p.clientIP(r)); err != nil {
		flash.SetError(w, "Could not delete showcase image.")
	} else {
		flash.SetSuccess(w, "Showcase image deleted.")
	}
	http.Redirect(w, r, constants.RouteAdminShowcase, http.StatusSeeOther)
}

func (p *Pages) renderShowcaseForm(w http.ResponseWriter, r *http.Request, claims *port.TokenClaims, errMsg string, data pages.ShowcaseFormData, id string) {
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, errMsg, "")
	_ = pages.AdminShowcaseForm(data, id, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func showcaseFormData(r *http.Request) pages.ShowcaseFormData {
	sortOrder, _ := strconv.Atoi(r.FormValue("sort_order"))
	return pages.ShowcaseFormData{
		Title:     r.FormValue("title"),
		AltText:   r.FormValue("alt_text"),
		Status:    r.FormValue("status"),
		SortOrder: sortOrder,
	}
}

func showcaseFormFromRow(row db.TblShowcaseImage) pages.ShowcaseFormData {
	return pages.ShowcaseFormData{
		Title: row.Title, AltText: row.AltText, Status: row.Status,
		SortOrder: int(row.SortOrder), FilePath: row.FilePath,
	}
}

func showcaseInputFromForm(data pages.ShowcaseFormData) service.ShowcaseInput {
	return service.ShowcaseInput{
		Title: data.Title, AltText: data.AltText,
		SortOrder: int32(data.SortOrder), Status: enums.ParsePublishStatusToEnum(data.Status),
	}
}
