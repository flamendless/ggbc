package handler

import (
	"net/http"
	"time"

	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) CalendarPublic(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	loc, err := time.LoadLocation(p.deps.Cfg.DefaultTimezone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)

	year, month, selected := parseCalendarQuery(q.Get("year"), q.Get("month"), q.Get("day"), loc, now)
	gridStart, gridEnd, _, _ := calendarMonthRange(year, month, loc)

	events, err := p.deps.CalendarEvents.ListPublishedInRange(ctx, gridStart.UTC(), gridEnd.UTC())
	if err != nil {
		http.Error(w, "calendar unavailable", http.StatusInternalServerError)
		return
	}

	settings, _ := p.deps.SiteSettings.Get(ctx)
	schedules, _ := p.deps.Schedules.List(ctx)
	scheduleBar := buildScheduleBarItems(schedules)

	churchName := p.deps.Cfg.Name
	if churchName == "" || churchName == "GGBC" {
		churchName = "Gospel of Grace Baptist Church"
	}

	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	agendaEnd := dayStart.AddDate(0, 6, 0)
	agendaEvents, _ := p.deps.CalendarEvents.ListPublishedInRange(ctx, dayStart.UTC(), agendaEnd.UTC())

	cal := buildCalendarMonthData(year, month, selected, events, loc, now)
	cal.AgendaItems = buildCalendarAgenda(agendaEvents, loc, now)
	data := pages.CalendarPageData{
		ChurchName:   churchName,
		ScheduleLine: scheduleBarLine(scheduleBar),
		Settings:     p.siteSettingsView(settings),
		Calendar:     cal,
	}
	_ = pages.CalendarPage(data).Render(ctx, w)
}