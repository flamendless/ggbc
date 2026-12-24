package handler

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/utils"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func dashboardGreeting(tz string) (string, string) {
	loc := time.UTC
	if tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		}
	}
	now := time.Now().In(loc)
	hour := now.Hour()
	var greet string
	switch {
	case hour < 12:
		greet = "Good morning"
	case hour < 17:
		greet = "Good afternoon"
	default:
		greet = "Good evening"
	}
	return greet, now.Format("Monday, Jan 2")
}

func (p *Pages) buildDashboardData(ctx context.Context, claims *port.TokenClaims) pages.DashboardData {
	tz := p.deps.Cfg.DefaultTimezone
	greet, dateLabel := dashboardGreeting(tz)
	data := pages.DashboardData{
		Greeting: greet,
		DateLabel: dateLabel,
		CanManageLessons: p.deps.Perms != nil && p.deps.Perms.UserTypeHasPermission(claims.UserType, enums.PERMISSION_LESSON_MANAGE),
	}
	if p.deps.Perms != nil && p.deps.Perms.UserTypeHasPermission(claims.UserType, enums.PERMISSION_LESSON_READ) {
		pub, _ := p.deps.Lessons.CountByStatus(ctx, enums.LESSON_STATUS_PUBLISHED)
		draft, _ := p.deps.Lessons.CountByStatus(ctx, enums.LESSON_STATUS_DRAFT)
		anon, _ := p.deps.Lessons.CountAnonymousDrafts(ctx)
		data.PublishedCount = int(pub)
		data.DraftCount = int(draft)
		data.AnonDraftCount = int(anon)
	}
	if p.deps.Perms != nil && p.deps.Perms.UserTypeHasPermission(claims.UserType, enums.PERMISSION_LESSON_READ) {
		now := time.Now().UTC()
		weekAgo := now.Add(-7 * 24 * time.Hour)
		prevWeek := now.Add(-14 * 24 * time.Hour)
		cWeek, _ := p.deps.Lessons.CountDownloadsSince(ctx, weekAgo)
		cPrev, _ := p.deps.Lessons.CountDownloadsSince(ctx, prevWeek)
		data.DownloadWeekCount = int(cWeek)
		if cPrev > 0 {
			pct := (float64(cWeek-cPrev) / float64(cPrev)) * 100
			data.DownloadWeekTrend = fmt.Sprintf("%+.0f%%", pct)
		} else if cWeek > 0 {
			data.DownloadWeekTrend = "+100%"
		}
		rows, _ := p.deps.Lessons.DownloadsPerDay(ctx, weekAgo)
		data.WeekDownloads = mapDayCounts(rows, tz)
		top, _ := p.deps.Lessons.TopDownloadedLessons(ctx, 5)
		maxTop := int64(1)
		for _, row := range top {
			if row.Count > maxTop {
				maxTop = row.Count
			}
		}
		for _, row := range top {
			title := row.LessonID
			if lesson, err := p.deps.Lessons.Get(ctx, row.LessonID); err == nil {
				title = lesson.Title
			}
			bar := int((float64(row.Count) / float64(maxTop)) * 100)
			data.TopLessons = append(data.TopLessons, pages.TopLessonStat{Title: title, Count: int(row.Count), BarPct: bar})
		}
	}
	if p.deps.Perms != nil && p.deps.Perms.UserTypeHasPermission(claims.UserType, enums.PERMISSION_CONTENT_MANAGE) {
		now := time.Now().UTC()
		end := now.Add(30 * 24 * time.Hour)
		n, _ := p.deps.CalendarEvents.CountUpcoming(ctx, now, end)
		data.UpcomingEvents = int(n)
		events, _ := p.deps.CalendarEvents.List(ctx)
		added := 0
		for _, ev := range events {
			if ev.StartsAt.Before(now) {
				continue
			}
			if added >= 3 {
				break
			}
			data.UpcomingEventCards = append(data.UpcomingEventCards, pages.DashboardEventCard{
				Title: ev.Title,
				When:  formatCalendarWhen(ev, tz),
			})
			added++
		}
		drafts, _ := p.deps.Content.CountDrafts(ctx)
		if drafts > 0 {
			data.AttentionItems = append(data.AttentionItems, pages.AttentionItem{
				Count: int(drafts), Label: "content drafts unpublished", Href: "/admin/content",
			})
		}
	}
	if data.AnonDraftCount > 0 {
		data.AttentionItems = append([]pages.AttentionItem{{
			Count: data.AnonDraftCount, Label: "anonymous uploads awaiting review", Href: "/admin/lessons?view=kanban",
		}}, data.AttentionItems...)
	}
	if data.DraftCount > 0 {
		data.AttentionItems = append(data.AttentionItems, pages.AttentionItem{
			Count: data.DraftCount, Label: "draft lessons unpublished", Href: "/admin/lessons?view=kanban",
		})
	}
	if p.deps.Perms != nil && p.deps.Perms.UserTypeHasPermission(claims.UserType, enums.PERMISSION_AUDIT_READ) {
		logs, _ := p.deps.Audit.List(ctx, 5, 0)
		for _, l := range logs {
			data.AuditHighlights = append(data.AuditHighlights, pages.AuditHighlightItem{
				Who:       p.auditActorLabel(ctx, l.UserID),
				Action:    auditActionLabel(l),
				Detail:    auditDetailLabel(l),
				TimeLabel: utils.FormatTimeDisplay(l.CreatedAt, tz),
				Module:    l.Module,
			})
		}
	}
	return data
}

func mapDayCounts(rows []db.DownloadsPerDayRow, tz string) []pages.DayDownloadStat {
	if len(rows) == 0 {
		return nil
	}
	loc := time.UTC
	if tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		}
	}
	var out []pages.DayDownloadStat
	max := int64(1)
	for _, r := range rows {
		if r.Count > max {
			max = r.Count
		}
	}
	for _, r := range rows {
		dayStr := ""
		switch v := r.Day.(type) {
		case string:
			dayStr = v
		case []byte:
			dayStr = string(v)
		default:
			dayStr = fmt.Sprint(r.Day)
		}
		label := dayStr
		if t, err := time.ParseInLocation("2006-01-02", dayStr, loc); err == nil {
			label = t.Format("Mon")
		}
		pct := int((float64(r.Count) / float64(max)) * 100)
		if pct < 8 && r.Count > 0 {
			pct = 8
		}
		out = append(out, pages.DayDownloadStat{Label: label, Count: int(r.Count), BarPct: pct})
	}
	return out
}

func (p *Pages) auditActorLabel(ctx context.Context, userID sql.NullString) string {
	if !userID.Valid || userID.String == "" {
		return "System"
	}
	u, err := p.deps.Auth.GetUser(ctx, userID.String)
	if err != nil {
		return "Admin"
	}
	name := strings.TrimSpace(u.FirstName + " " + u.LastName)
	if name == "" {
		return u.Email
	}
	return name
}

func auditActionLabel(l db.TblAuditLog) string {
	act := enums.ParseAuditActivityToEnum(l.Activity)
	switch act {
	case enums.AUDIT_ACTIVITY_PUBLISH:
		return "published"
	case enums.AUDIT_ACTIVITY_CREATE:
		return "created"
	case enums.AUDIT_ACTIVITY_DELETE:
		return "deleted"
	case enums.AUDIT_ACTIVITY_DOWNLOAD:
		return "downloaded"
	case enums.AUDIT_ACTIVITY_LOGIN_FAILED:
		return "failed login"
	case enums.AUDIT_ACTIVITY_UPDATE:
		return "updated"
	default:
		return strings.ToLower(act.String())
	}
}

func auditDetailLabel(l db.TblAuditLog) string {
	parts := []string{l.Module}
	if l.RecordRef != "" {
		parts = append(parts, l.RecordRef)
	}
	if l.OldValue != "" && l.NewValue != "" {
		parts = append(parts, l.OldValue+" → "+l.NewValue)
	} else if l.Remarks != "" {
		parts = append(parts, l.Remarks)
	}
	return strings.Join(parts, " · ")
}

func formatCalendarWhen(ev db.TblCalendarEvent, tz string) string {
	start := utils.FormatTimeDisplay(ev.StartsAt, tz)
	if ev.AllDay != 0 {
		return start
	}
	end := utils.FormatTimeDisplay(ev.EndsAt, tz)
	return start + " – " + end
}