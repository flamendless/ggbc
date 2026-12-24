package handler

import (
	"net/http"
	"time"

	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/utils"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) AdminDownloads(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_LESSON_READ)
	if !ok {
		return
	}
	ctx := r.Context()
	tz := p.deps.Cfg.DefaultTimezone
	now := time.Now().UTC()
	monthAgo := now.Add(-30 * 24 * time.Hour)

	total, _ := p.deps.Lessons.TotalDownloadCount(ctx)
	monthCount, _ := p.deps.Lessons.CountDownloadsSince(ctx, monthAgo)
	topRows, _ := p.deps.Lessons.TopDownloadedLessons(ctx, 5)
	byLesson, _ := p.deps.Lessons.CountDownloadsByLesson(ctx)

	uniqueFiles := len(byLesson)
	daily, _ := p.deps.Lessons.DownloadsPerDay(ctx, monthAgo)
	chart := mapDayCounts(daily, tz)

	var topLessons []pages.TopLessonStat
	maxTop := int64(1)
	for _, row := range topRows {
		if row.Count > maxTop {
			maxTop = row.Count
		}
	}
	for _, row := range topRows {
		title := row.LessonID
		if lesson, err := p.deps.Lessons.Get(ctx, row.LessonID); err == nil {
			title = lesson.Title
		}
		bar := int((float64(row.Count) / float64(maxTop)) * 100)
		topLessons = append(topLessons, pages.TopLessonStat{Title: title, Count: int(row.Count), BarPct: bar})
	}

	logs, _ := p.deps.Lessons.ListDownloadLogs(ctx, 100, 0)
	items := make([]pages.DownloadItem, 0, len(logs))
	for _, l := range logs {
		title := l.LessonID
		if lesson, err := p.deps.Lessons.Get(ctx, l.LessonID); err == nil {
			title = lesson.Title
		}
		items = append(items, pages.DownloadItem{
			LessonID: l.LessonID, LessonTitle: title, IP: l.IpAddress,
			CreatedAt: utils.FormatTimeDisplay(l.CreatedAt, tz),
		})
	}

	analytics := pages.DownloadAnalyticsData{
		TotalDownloads: int(total),
		MonthDownloads: int(monthCount),
		UniqueFiles:    uniqueFiles,
		DailyChart:     chart,
		TopLessons:     topLessons,
	}
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminDownloads(analytics, items, p.adminNavVisible(claims), toastMsg, successMsg).Render(ctx, w)
}