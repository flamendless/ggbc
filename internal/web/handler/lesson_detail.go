package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) LessonDetail(w http.ResponseWriter, r *http.Request) {
	p.renderLessonDetail(w, r, r.PathValue("id"))
}

func (p *Pages) Download(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if r.URL.Query().Get("download") == "1" {
		p.serveLessonFile(w, r, id)
		return
	}
	p.renderLessonDetail(w, r, id)
}

func (p *Pages) LessonFile(w http.ResponseWriter, r *http.Request) {
	p.serveLessonFile(w, r, r.PathValue("id"))
}

func (p *Pages) renderLessonDetail(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()
	lesson, err := p.deps.Lessons.Get(ctx, id)
	if err != nil || enums.ParseLessonStatusToEnum(lesson.Status) != enums.LESSON_STATUS_PUBLISHED {
		http.NotFound(w, r)
		return
	}

	settings, _ := p.deps.SiteSettings.Get(ctx)
	schedules, _ := p.deps.Schedules.List(ctx)
	scheduleBar := buildScheduleBarItems(schedules)

	churchName := p.deps.Cfg.Name
	if churchName == "" || churchName == "GGBC" {
		churchName = "Gospel of Grace Baptist Church"
	}

	views := buildLessonViews([]db.TblLesson{lesson}, p.deps.Cfg.DefaultTimezone)
	view := views[0]

	isGDrive := lesson.SourceType == enums.LESSON_SOURCE_TYPE_GDRIVE_LINK.String() && lesson.GdriveUrl != ""
	data := pages.LessonDetailData{
		ChurchName:      churchName,
		ScheduleLine:    scheduleBarLine(scheduleBar),
		Settings:        p.siteSettingsView(settings),
		ID:              lesson.ID,
		Title:           lesson.Title,
		Description:     strings.TrimSpace(lesson.Description),
		ScriptureRef:    view.ScriptureRef,
		BibleBookLabel:  view.BibleBookLabel,
		PreachedAtLabel: view.PreachedAtLabel,
		IsGDrive:        isGDrive,
		GDriveURL:       lesson.GdriveUrl,
		DownloadHref:    "/downloads/" + lesson.ID + "/file",
		FileLabel:       formatFileTypeLabel(lesson),
		FileSizeLabel:   formatFileSize(lesson.FileSize),
		Related:         p.relatedLessons(ctx, lesson),
	}

	if lesson.SeriesID.Valid {
		data.SeriesTitle = p.seriesTitle(ctx, lesson.SeriesID.String)
	}

	_ = pages.LessonDetail(data).Render(ctx, w)
}

func (p *Pages) relatedLessons(ctx context.Context, lesson db.TblLesson) []pages.LessonDetailRelated {
	if !lesson.SeriesID.Valid || strings.TrimSpace(lesson.SeriesID.String) == "" {
		return nil
	}
	rows, err := p.deps.Lessons.List(ctx, enums.LESSON_STATUS_PUBLISHED, 500, 0)
	if err != nil {
		return nil
	}
	out := make([]pages.LessonDetailRelated, 0, 3)
	for _, l := range rows {
		if !l.SeriesID.Valid || l.SeriesID.String != lesson.SeriesID.String {
			continue
		}
		if l.ID == lesson.ID {
			continue
		}
		out = append(out, pages.LessonDetailRelated{
			ID:           l.ID,
			Title:        l.Title,
			ScriptureRef: strings.TrimSpace(l.ScriptureRef),
		})
		if len(out) >= 3 {
			break
		}
	}
	return out
}

func (p *Pages) seriesTitle(ctx context.Context, seriesID string) string {
	series, err := p.deps.Lessons.ListSeries(ctx)
	if err != nil {
		return ""
	}
	for _, s := range series {
		if s.ID == seriesID {
			return s.Title
		}
	}
	return ""
}

func (p *Pages) serveLessonFile(w http.ResponseWriter, r *http.Request, id string) {
	lesson, err := p.deps.Lessons.Get(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if enums.ParseLessonStatusToEnum(lesson.Status) != enums.LESSON_STATUS_PUBLISHED {
		http.NotFound(w, r)
		return
	}
	_ = p.deps.Lessons.LogDownload(r.Context(), id, p.clientIP(r), r.UserAgent())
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
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	_, _ = io.Copy(w, rc)
}

func formatFileTypeLabel(lesson db.TblLesson) string {
	if lesson.OriginalFilename != "" {
		ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(lesson.OriginalFilename), "."))
		if ext != "" {
			return ext
		}
	}
	if lesson.MimeType != "" {
		return strings.ToUpper(strings.TrimPrefix(strings.Split(lesson.MimeType, "/")[len(strings.Split(lesson.MimeType, "/"))-1], "."))
	}
	return "FILE"
}

func formatFileSize(n int64) string {
	if n <= 0 {
		return "—"
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for cand := n / unit; cand >= unit; cand /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}