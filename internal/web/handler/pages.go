package handler

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/flamendless/ggbc/internal/auth"
	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/html"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/service"
	"github.com/flamendless/ggbc/internal/utils"
	"github.com/flamendless/ggbc/internal/web/flash"
	"github.com/flamendless/ggbc/web/templates/pages"
)

type Pages struct {
	deps Deps
}

func NewPages(deps Deps) *Pages { return &Pages{deps: deps} }

func (p *Pages) Home(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	settings, err := p.deps.SiteSettings.Get(ctx)
	if err != nil {
		http.Error(w, "site settings unavailable", http.StatusInternalServerError)
		return
	}

	vision, _ := p.deps.Content.GetPublishedByKey(ctx, enums.CONTENT_PAGE_KEY_VISION)
	mission, _ := p.deps.Content.GetPublishedByKey(ctx, enums.CONTENT_PAGE_KEY_MISSION)
	goals, _ := p.deps.Content.GetPublishedByKey(ctx, enums.CONTENT_PAGE_KEY_GOALS)

	schedules, _ := p.deps.Schedules.List(ctx)
	scheduleBar := buildScheduleBarItems(schedules)

	ministryRows, _ := p.deps.Ministries.List(ctx)
	ministryImages := make(map[string][]db.TblMinistryImage)
	for _, row := range ministryRows {
		imgs, _ := p.deps.Ministries.ListImages(ctx, row.ID)
		ministryImages[row.ID] = imgs
	}
	ministries := buildMinistryViews(ministryRows, ministryImages)

	showcaseRows, _ := p.deps.Showcase.List(ctx)
	showcase := buildShowcaseViews(showcaseRows)

	churchName := p.deps.Cfg.Name
	if churchName == "" || churchName == "GGBC" {
		churchName = "Gospel of Grace Baptist Church"
	}

	data := pages.HomeData{
		ChurchName:     churchName,
		Settings:       p.siteSettingsView(settings),
		Vision:         pages.ContentBlock{Title: vision.Title, BodyHTML: safeHTML(vision.BodyHtml)},
		Mission:        pages.ContentBlock{Title: mission.Title, BodyHTML: safeHTML(mission.BodyHtml)},
		Goals:          pages.ContentBlock{Title: goals.Title, BodyHTML: safeHTML(goals.BodyHtml)},
		ScheduleBar:    scheduleBar,
		ScheduleLine:   scheduleBarLine(scheduleBar),
		Ministries:     ministries,
		Showcase:       showcase,
		HeroImage:      pickHeroImage(showcase),
		LessonOverview: buildLessonOverview(ctx, p.deps.Lessons),
	}
	_ = pages.Home(data).Render(ctx, w)
}

func (p *Pages) LessonsPublic(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	bookFilter := strings.TrimSpace(r.URL.Query().Get("book"))

	var lessons []db.TblLesson
	if q != "" {
		if rows, err := p.deps.Lessons.Search(ctx, q, 100, 0); err == nil {
			lessons = filterPublishedLessons(rows)
		}
	} else {
		lessons, _ = p.deps.Lessons.List(ctx, enums.LESSON_STATUS_PUBLISHED, 100, 0)
	}
	lessons = filterLessonsByBook(lessons, bookFilter)

	settings, _ := p.deps.SiteSettings.Get(ctx)
	schedules, _ := p.deps.Schedules.List(ctx)
	scheduleBar := buildScheduleBarItems(schedules)

	churchName := p.deps.Cfg.Name
	if churchName == "" || churchName == "GGBC" {
		churchName = "Gospel of Grace Baptist Church"
	}

	data := pages.LessonsData{
		ChurchName:   churchName,
		ScheduleLine: scheduleBarLine(scheduleBar),
		Settings:     p.siteSettingsView(settings),
		Query:        q,
		BookFilter:   bookFilter,
		Books:        buildBibleBookOptions(),
		Items:        buildLessonViews(lessons, p.deps.Cfg.DefaultTimezone),
		TotalCount:   len(lessons),
	}
	_ = pages.Lessons(data).Render(ctx, w)
}

func (p *Pages) AdminLogin(w http.ResponseWriter, r *http.Request) {
	csrfName, csrfToken := csrfToken(r)
	toastMsg, _ := p.adminFlash(w, r, "", "")
	_ = pages.AdminLogin(toastMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminLoginPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		csrfName, csrfToken := csrfToken(r)
		_ = pages.AdminLogin("Invalid form submission", csrfName, csrfToken).Render(r.Context(), w)
		return
	}
	res, err := p.deps.Auth.Login(r.Context(), r.FormValue("email"), r.FormValue("password"), p.clientIP(r))
	if err != nil {
		csrfName, csrfToken := csrfToken(r)
		msg := errs.UserMessage(err)
		if errors.Is(err, errs.ErrAccountLocked) {
			msg = errs.UserMessage(errs.ErrAccountLocked)
		}
		_ = pages.AdminLogin(msg, csrfName, csrfToken).Render(r.Context(), w)
		return
	}
	auth.SetAuthCookies(w.Header(), p.deps.Cfg, res.AccessToken, res.RefreshToken)
	http.Redirect(w, r, constants.RouteAdmin, http.StatusSeeOther)
}

func (p *Pages) AdminLogout(w http.ResponseWriter, r *http.Request) {
	if claims, err := p.session(w, r); err == nil {
		_ = p.deps.Auth.Logout(r.Context(), claims.UserID, auth.CookieValue(r.Header, auth.CookieRefresh), p.clientIP(r))
	}
	auth.ClearAuthCookies(w.Header(), p.deps.Cfg)
	http.Redirect(w, r, constants.RouteAdminLogin, http.StatusSeeOther)
}

func (p *Pages) adminFlash(w http.ResponseWriter, r *http.Request, localErr, localSuccess string) (toastMsg, successMsg string) {
	toastMsg, successMsg = flash.Consume(w, r)
	if localErr != "" {
		toastMsg = localErr
	}
	if localSuccess != "" {
		successMsg = localSuccess
	}
	return toastMsg, successMsg
}

func lessonFormData(r *http.Request) pages.LessonFormData {
	return pages.LessonFormData{
		Title:       r.FormValue("title"),
		Slug:        r.FormValue("slug"),
		Description: r.FormValue("description"),
	}
}

func (p *Pages) renderLessonForm(w http.ResponseWriter, r *http.Request, claims *port.TokenClaims, errMsg string, data pages.LessonFormData) {
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, errMsg, "")
	_ = pages.AdminLessonForm(toastMsg, successMsg, data, p.adminNavVisible(claims), csrfName, csrfToken).Render(r.Context(), w)
}

func safeHTML(body string) string {
	return html.SanitizeRichContent(body)
}

func (p *Pages) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requireAdmin(w, r)
	if !ok {
		return
	}
	count, _ := p.deps.Lessons.Count(r.Context())
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminDashboard(int(count), p.adminNavVisible(claims), toastMsg, successMsg).Render(r.Context(), w)
}

func (p *Pages) AdminLessons(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_LESSON_READ)
	if !ok {
		return
	}
	q := r.URL.Query().Get("q")
	var lessons []pages.LessonItem
	if q != "" {
		rows, _ := p.deps.Lessons.Search(r.Context(), q, 50, 0)
		for _, l := range rows {
			lessons = append(lessons, pages.LessonItem{ID: l.ID, Title: l.Title, Slug: l.Slug, Status: l.Status})
		}
	} else {
		rows, _ := p.deps.Lessons.List(r.Context(), enums.LESSON_STATUS_UNDEFINED, 50, 0)
		for _, l := range rows {
			lessons = append(lessons, pages.LessonItem{ID: l.ID, Title: l.Title, Slug: l.Slug, Status: l.Status})
		}
	}
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminLessons(lessons, q, p.adminNavVisible(claims), toastMsg, successMsg).Render(r.Context(), w)
}

func (p *Pages) AdminLessonNew(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_LESSON_MANAGE)
	if !ok {
		return
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminLessonForm(toastMsg, successMsg, pages.LessonFormData{}, p.adminNavVisible(claims), csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminLessonCreate(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_LESSON_MANAGE)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(p.deps.Cfg.UploadMaxBytes); err != nil {
		p.renderLessonForm(w, r, claims, "The form is too large. Try a smaller file.", lessonFormData(r))
		return
	}
	source := enums.ParseLessonSourceTypeToEnum(r.FormValue("source_type"))
	var file io.Reader
	var filename string
	var size int64
	if source == enums.LESSON_SOURCE_TYPE_UPLOAD {
		f, hdr, err := r.FormFile("file")
		if err == nil {
			file = f
			filename = hdr.Filename
			size = hdr.Size
			defer f.Close()
		}
	}
	data := lessonFormData(r)
	_, err := p.deps.Lessons.Create(r.Context(), service.LessonInput{
		Title: r.FormValue("title"), Slug: r.FormValue("slug"), Description: r.FormValue("description"),
		ScriptureRef: r.FormValue("scripture_ref"), BibleBook: enums.ParseBibleBookToEnum(r.FormValue("bible_book")),
		SourceType: source, GDriveURL: r.FormValue("gdrive_url"), CreatedBy: claims.UserID,
	}, file, filename, size, p.clientIP(r))
	if err != nil {
		p.renderLessonForm(w, r, claims, errs.UserMessage(err), data)
		return
	}
	http.Redirect(w, r, constants.RouteAdminLessons, http.StatusSeeOther)
}

func (p *Pages) siteSettingsView(settings db.TblSiteSetting) pages.SiteSettingsView {
	return pages.SiteSettingsView{
		ChurchAddress:      settings.ChurchAddress,
		MainVerse:          settings.MainVerse,
		MainVerseRef:       settings.MainVerseRef,
		GoogleMapsEmbedURL: settings.GoogleMapsEmbedUrl,
		FacebookURL:        settings.FacebookUrl,
		YouTubeURL:         settings.YoutubeUrl,
		PastorName:         settings.PastorName,
		PastorLifeVerse:    settings.PastorLifeVerse,
		PastorLifeVerseRef: settings.PastorLifeVerseRef,
		PastorBio:          safeHTML(settings.PastorBio),
		PastorImagePath:    settings.PastorImagePath,
	}
}

func siteSettingsFormData(r *http.Request) pages.SiteSettingsView {
	return pages.SiteSettingsView{
		ChurchAddress:      r.FormValue("church_address"),
		MainVerse:          r.FormValue("main_verse"),
		MainVerseRef:       r.FormValue("main_verse_ref"),
		GoogleMapsEmbedURL: r.FormValue("google_maps_embed_url"),
		FacebookURL:        r.FormValue("facebook_url"),
		YouTubeURL:         r.FormValue("youtube_url"),
		PastorName:         r.FormValue("pastor_name"),
		PastorLifeVerse:    r.FormValue("pastor_life_verse"),
		PastorLifeVerseRef: r.FormValue("pastor_life_verse_ref"),
		PastorBio:          r.FormValue("pastor_bio"),
	}
}

func withPastorImage(form pages.SiteSettingsView, path string) pages.SiteSettingsView {
	form.PastorImagePath = path
	return form
}

const siteSettingsFormOverhead = 1 << 20 // room for text fields beyond the photo

func (p *Pages) renderSiteSettings(w http.ResponseWriter, r *http.Request, claims *port.TokenClaims, errMsg string, settings pages.SiteSettingsView, updatedAt string) {
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, errMsg, "")
	data := pages.AdminSiteSettingsData{Settings: settings, UpdatedAt: updatedAt}
	_ = pages.AdminSiteSettings(data, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminSiteSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	settings, err := p.deps.SiteSettings.Get(r.Context())
	if err != nil {
		flash.SetError(w, "Site settings are unavailable right now.")
		http.Redirect(w, r, constants.RouteAdmin, http.StatusSeeOther)
		return
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	data := pages.AdminSiteSettingsData{
		Settings:  p.siteSettingsView(settings),
		UpdatedAt: utils.FormatTimeDisplay(settings.UpdatedAt, p.deps.Cfg.DefaultTimezone),
	}
	_ = pages.AdminSiteSettings(data, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminSiteSettingsUpdate(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	current, err := p.deps.SiteSettings.Get(r.Context())
	if err != nil {
		flash.SetError(w, "Site settings are unavailable right now.")
		http.Redirect(w, r, constants.RouteAdminSettings, http.StatusSeeOther)
		return
	}
	if err := r.ParseMultipartForm(service.ProfileImageMaxBytes + siteSettingsFormOverhead); err != nil {
		p.renderSiteSettings(w, r, claims, "The form is too large. Profile photos must be 5 MB or smaller.", withPastorImage(siteSettingsFormData(r), current.PastorImagePath), "")
		return
	}
	form := siteSettingsFormData(r)
	pastorImagePath := current.PastorImagePath
	if f, hdr, err := r.FormFile("pastor_photo"); err == nil {
		defer f.Close()
		if hdr.Size > 0 {
			pastorImagePath, err = p.deps.SiteSettings.SavePastorPhoto(f, hdr.Filename, hdr.Size, hdr.Header.Get("Content-Type"))
			if err != nil {
				p.renderSiteSettings(w, r, claims, errs.UserMessage(err), withPastorImage(form, current.PastorImagePath), "")
				return
			}
		}
	}
	_, err = p.deps.SiteSettings.Update(r.Context(), claims.UserID, service.SiteSettingsInput{
		ChurchAddress:      form.ChurchAddress,
		MainVerse:          form.MainVerse,
		MainVerseRef:       form.MainVerseRef,
		GoogleMapsEmbedURL: form.GoogleMapsEmbedURL,
		FacebookURL:        form.FacebookURL,
		YouTubeURL:         form.YouTubeURL,
		PastorName:         form.PastorName,
		PastorLifeVerse:    form.PastorLifeVerse,
		PastorLifeVerseRef: form.PastorLifeVerseRef,
		PastorBio:          form.PastorBio,
		PastorImagePath:    pastorImagePath,
	}, p.clientIP(r))
	if err != nil {
		p.renderSiteSettings(w, r, claims, errs.UserMessage(err), withPastorImage(form, pastorImagePath), "")
		return
	}
	flash.SetSuccess(w, "Settings saved successfully.")
	http.Redirect(w, r, constants.RouteAdminSettings, http.StatusSeeOther)
}

func (p *Pages) AdminContent(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_READ)
	if !ok {
		return
	}
	pagesList, _ := p.deps.Content.List(r.Context())
	items := make([]pages.ContentItem, 0, len(pagesList))
	for _, pg := range pagesList {
		items = append(items, pages.ContentItem{Key: pg.PageKey, Title: pg.Title, Status: pg.Status})
	}
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminContent(items, p.adminNavVisible(claims), toastMsg, successMsg).Render(r.Context(), w)
}

func (p *Pages) AdminUsers(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_USER_MANAGE)
	if !ok {
		return
	}
	users, _ := p.deps.Auth.ListUsers(r.Context())
	items := make([]pages.UserItem, 0, len(users))
	for _, u := range users {
		items = append(items, pages.UserItem{ID: u.ID, Email: u.Email, UserType: u.UserType})
	}
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminUsers(items, p.adminNavVisible(claims), toastMsg, successMsg).Render(r.Context(), w)
}

func (p *Pages) AdminAudit(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_AUDIT_READ)
	if !ok {
		return
	}
	logs, _ := p.deps.Audit.List(r.Context(), 100, 0)
	items := make([]pages.AuditItem, 0, len(logs))
	for _, l := range logs {
		items = append(items, pages.AuditItem{
			Module: l.Module, Activity: l.Activity, CreatedAt: utils.FormatTimeDisplay(l.CreatedAt, p.deps.Cfg.DefaultTimezone),
		})
	}
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminAudit(items, p.adminNavVisible(claims), toastMsg, successMsg).Render(r.Context(), w)
}

func (p *Pages) AdminDownloads(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_LESSON_READ)
	if !ok {
		return
	}
	logs, _ := p.deps.Lessons.ListDownloadLogs(r.Context(), 100, 0)
	items := make([]pages.DownloadItem, 0, len(logs))
	for _, l := range logs {
		items = append(items, pages.DownloadItem{LessonID: l.LessonID, IP: l.IpAddress, CreatedAt: utils.FormatTimeDisplay(l.CreatedAt, p.deps.Cfg.DefaultTimezone)})
	}
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminDownloads(items, p.adminNavVisible(claims), toastMsg, successMsg).Render(r.Context(), w)
}

func (p *Pages) Download(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	lesson, err := p.deps.Lessons.Get(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if enums.ParseLessonStatusToEnum(lesson.Status) != enums.LESSON_STATUS_PUBLISHED {
		http.NotFound(w, r)
		return
	}
	if lesson.SourceType == enums.LESSON_SOURCE_TYPE_GDRIVE_LINK.String() && lesson.GdriveUrl != "" {
		http.Redirect(w, r, lesson.GdriveUrl, http.StatusFound)
		return
	}
	rc, name, err := p.deps.Lessons.OpenFile(r.Context(), lesson)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer rc.Close()
	_ = p.deps.Lessons.LogDownload(r.Context(), id, p.clientIP(r), r.UserAgent())
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	_, _ = io.Copy(w, rc)
}
