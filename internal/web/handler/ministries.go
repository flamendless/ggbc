package handler

import (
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

func (p *Pages) AdminMinistries(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	rows, err := p.deps.Ministries.List(r.Context())
	if err != nil {
		flash.SetError(w, "Ministries are unavailable right now.")
		http.Redirect(w, r, constants.RouteAdmin, http.StatusSeeOther)
		return
	}
	items := make([]pages.MinistryItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, pages.MinistryItem{
			ID: row.ID, Name: row.Name, Status: row.Status, SortOrder: int(row.SortOrder),
		})
	}
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	csrfName, csrfToken := csrfToken(r)
	_ = pages.AdminMinistries(items, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminMinistryNew(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminMinistryForm(pages.MinistryFormData{}, nil, "", p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminMinistryCreate(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(service.GalleryImageMaxBytes*5 + 1<<20); err != nil {
		p.renderMinistryForm(w, r, claims, "The form is too large.", ministryFormData(r), nil, "")
		return
	}
	data := ministryFormData(r)
	ministry, err := p.deps.Ministries.Create(r.Context(), claims.UserID, ministryInputFromForm(data), p.clientIP(r))
	if err != nil {
		p.renderMinistryForm(w, r, claims, err.Error(), data, nil, "")
		return
	}
	if err := p.saveMinistryImages(r, claims.UserID, ministry.ID); err != nil {
		_ = p.deps.Ministries.Delete(r.Context(), claims.UserID, ministry.ID, p.clientIP(r))
		p.renderMinistryForm(w, r, claims, err.Error(), data, nil, "")
		return
	}
	flash.SetSuccess(w, "Ministry created successfully.")
	http.Redirect(w, r, constants.RouteAdminMinistries, http.StatusSeeOther)
}

func (p *Pages) AdminMinistryEdit(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	ministry, err := p.deps.Ministries.Get(r.Context(), id)
	if err != nil {
		flash.SetError(w, "Ministry not found.")
		http.Redirect(w, r, constants.RouteAdminMinistries, http.StatusSeeOther)
		return
	}
	images, _ := p.deps.Ministries.ListImages(r.Context(), id)
	imageItems := make([]pages.MinistryImageItem, 0, len(images))
	for _, img := range images {
		imageItems = append(imageItems, pages.MinistryImageItem{ID: img.ID, AltText: img.AltText, FilePath: img.FilePath})
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	data := ministryFormFromRow(ministry)
	_ = pages.AdminMinistryForm(data, imageItems, id, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminMinistryUpdate(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := r.ParseMultipartForm(service.GalleryImageMaxBytes*5 + 1<<20); err != nil {
		p.renderMinistryForm(w, r, claims, "The form is too large.", ministryFormData(r), nil, id)
		return
	}
	data := ministryFormData(r)
	_, err := p.deps.Ministries.Update(r.Context(), claims.UserID, id, ministryInputFromForm(data), p.clientIP(r))
	if err != nil {
		images, _ := p.deps.Ministries.ListImages(r.Context(), id)
		imageItems := ministryImageItems(images)
		p.renderMinistryForm(w, r, claims, err.Error(), data, imageItems, id)
		return
	}
	if err := p.saveMinistryImages(r, claims.UserID, id); err != nil {
		images, _ := p.deps.Ministries.ListImages(r.Context(), id)
		imageItems := ministryImageItems(images)
		p.renderMinistryForm(w, r, claims, err.Error(), data, imageItems, id)
		return
	}
	flash.SetSuccess(w, "Ministry updated successfully.")
	http.Redirect(w, r, constants.RouteAdminMinistries+"/"+id+"/edit", http.StatusSeeOther)
}

func (p *Pages) AdminMinistryDelete(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := p.deps.Ministries.Delete(r.Context(), claims.UserID, id, p.clientIP(r)); err != nil {
		flash.SetError(w, "Could not delete ministry.")
	} else {
		flash.SetSuccess(w, "Ministry deleted.")
	}
	http.Redirect(w, r, constants.RouteAdminMinistries, http.StatusSeeOther)
}

func (p *Pages) AdminMinistryImageDelete(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_MEDIA_MANAGE)
	if !ok {
		return
	}
	ministryID := r.PathValue("id")
	imageID := r.PathValue("imageID")
	if err := p.deps.Ministries.DeleteImage(r.Context(), claims.UserID, imageID, p.clientIP(r)); err != nil {
		flash.SetError(w, "Could not delete image.")
	} else {
		flash.SetSuccess(w, "Image deleted.")
	}
	http.Redirect(w, r, constants.RouteAdminMinistries+"/"+ministryID+"/edit", http.StatusSeeOther)
}

func (p *Pages) renderMinistryForm(w http.ResponseWriter, r *http.Request, claims *port.TokenClaims, errMsg string, data pages.MinistryFormData, images []pages.MinistryImageItem, id string) {
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, errMsg, "")
	_ = pages.AdminMinistryForm(data, images, id, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) saveMinistryImages(r *http.Request, actorID, ministryID string) error {
	if r.MultipartForm == nil {
		return nil
	}
	files := r.MultipartForm.File["images"]
	for _, hdr := range files {
		if hdr.Size == 0 {
			continue
		}
		f, err := hdr.Open()
		if err != nil {
			return err
		}
		_, err = p.deps.Ministries.AddImage(r.Context(), actorID, ministryID, f, hdr.Filename, hdr.Size, hdr.Header.Get("Content-Type"), "", 0, p.clientIP(r))
		f.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func ministryFormData(r *http.Request) pages.MinistryFormData {
	sortOrder, _ := strconv.Atoi(r.FormValue("sort_order"))
	return pages.MinistryFormData{
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
		Status:      r.FormValue("status"),
		SortOrder:   sortOrder,
	}
}

func ministryFormFromRow(row db.TblMinistry) pages.MinistryFormData {
	return pages.MinistryFormData{
		Name: row.Name, Description: row.Description, Status: row.Status, SortOrder: int(row.SortOrder),
	}
}

func ministryInputFromForm(data pages.MinistryFormData) service.MinistryInput {
	return service.MinistryInput{
		Name: data.Name, Description: data.Description,
		SortOrder: int32(data.SortOrder), Status: enums.ParsePublishStatusToEnum(data.Status),
	}
}

func ministryImageItems(images []db.TblMinistryImage) []pages.MinistryImageItem {
	items := make([]pages.MinistryImageItem, 0, len(images))
	for _, img := range images {
		items = append(items, pages.MinistryImageItem{ID: img.ID, AltText: img.AltText, FilePath: img.FilePath})
	}
	return items
}
