package handler

import (
	"io"
	"net/http"
	"strings"

	"github.com/flamendless/ggbc/internal/auth"
	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/service"
	"github.com/flamendless/ggbc/internal/utils"
	"github.com/flamendless/ggbc/internal/web/flash"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) AnonUpload(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		p.anonUploadGET(w, r)
	case http.MethodPost:
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			p.anonUploadSubmit(w, r)
			return
		}
		p.anonUploadUnlock(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (p *Pages) anonUploadGET(w http.ResponseWriter, r *http.Request) {
	errMsg, successMsg := flash.Consume(w, r)
	csrfName, csrfToken := csrfToken(r)
	if !auth.AnonUploadSessionValid(r, p.deps.Cfg) {
		_ = pages.AnonUploadPassword(errMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
		return
	}
	data := pages.AnonUploadFormData{}
	_ = pages.AnonUploadForm(errMsg, successMsg, data, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) anonUploadUnlock(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		flash.SetError(w, "Invalid form submission.")
		http.Redirect(w, r, constants.RouteAnonUpload, http.StatusSeeOther)
		return
	}
	if !auth.AnonUploadPasswordConfigured(p.deps.Cfg) {
		flash.SetError(w, "Upload portal is not configured.")
		http.Redirect(w, r, constants.RouteAnonUpload, http.StatusSeeOther)
		return
	}
	password := r.FormValue("password")
	if !auth.CheckAnonUploadPassword(password, p.deps.Cfg.AnonUploadPassword) {
		flash.SetError(w, "Incorrect password.")
		http.Redirect(w, r, constants.RouteAnonUpload, http.StatusSeeOther)
		return
	}
	auth.SetAnonUploadCookie(w.Header(), p.deps.Cfg)
	flash.SetSuccess(w, "You can upload a file below.")
	http.Redirect(w, r, constants.RouteAnonUpload, http.StatusSeeOther)
}

func (p *Pages) anonUploadSubmit(w http.ResponseWriter, r *http.Request) {
	if !auth.AnonUploadSessionValid(r, p.deps.Cfg) {
		flash.SetError(w, "Please enter the password first.")
		http.Redirect(w, r, constants.RouteAnonUpload, http.StatusSeeOther)
		return
	}
	if err := r.ParseMultipartForm(service.AnonUploadMaxBytes + 1<<20); err != nil {
		p.renderAnonUploadForm(w, r, "The upload is too large or invalid.", anonFormData(r))
		return
	}
	f, hdr, err := r.FormFile("file")
	if err != nil {
		p.renderAnonUploadForm(w, r, "Please choose a file to upload.", anonFormData(r))
		return
	}
	defer f.Close()

	var file io.Reader = f
	filename := hdr.Filename
	size := hdr.Size
	contentType := hdr.Header.Get("Content-Type")

	_, err = p.deps.AnonUpload.Submit(r.Context(), service.AnonUploadInput{
		Title:         r.FormValue("title"),
		Occasion:      enums.ParseUploadOccasionToEnum(r.FormValue("occasion")),
		OccasionOther: r.FormValue("occasion_other"),
		UploaderName:  r.FormValue("uploader_name"),
	}, file, filename, size, contentType, utils.ClientMetaFromRequest(r), utils.ClientIP(r))
	if err != nil {
		p.renderAnonUploadForm(w, r, err.Error(), anonFormData(r))
		return
	}
	flash.SetSuccess(w, "Thank you! Your file was received and will be reviewed.")
	http.Redirect(w, r, constants.RouteAnonUpload, http.StatusSeeOther)
}

func anonFormData(r *http.Request) pages.AnonUploadFormData {
	return pages.AnonUploadFormData{
		Title:         r.FormValue("title"),
		Occasion:      r.FormValue("occasion"),
		OccasionOther: r.FormValue("occasion_other"),
		UploaderName:  r.FormValue("uploader_name"),
	}
}

func (p *Pages) renderAnonUploadForm(w http.ResponseWriter, r *http.Request, errMsg string, data pages.AnonUploadFormData) {
	csrfName, csrfToken := csrfToken(r)
	w.WriteHeader(http.StatusOK)
	_ = pages.AnonUploadForm(errMsg, "", data, csrfName, csrfToken).Render(r.Context(), w)
}