package handler

import (
	"fmt"
	"strconv"
	"time"

	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/html"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func parseCalendarQuery(rYear, rMonth, rDay string, loc *time.Location, now time.Time) (year, month int, selected time.Time) {
	year = now.Year()
	month = int(now.Month())
	selected = time.Date(year, time.Month(month), now.Day(), 0, 0, 0, 0, loc)

	if y, err := strconv.Atoi(rYear); err == nil && y >= 1970 && y <= 2100 {
		year = y
	}
	if m, err := strconv.Atoi(rMonth); err == nil && m >= 1 && m <= 12 {
		month = m
	}
	selected = time.Date(year, time.Month(month), selected.Day(), 0, 0, 0, 0, loc)
	if d, err := strconv.Atoi(rDay); err == nil && d >= 1 && d <= 31 {
		if t := time.Date(year, time.Month(month), d, 0, 0, 0, 0, loc); t.Month() == time.Month(month) {
			selected = t
		}
	}
	return year, month, selected
}

func calendarMonthRange(year, month int, loc *time.Location) (gridStart, gridEnd, monthStart, monthEnd time.Time) {
	monthStart = time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
	monthEnd = monthStart.AddDate(0, 1, 0)
	weekday := int(monthStart.Weekday())
	gridStart = monthStart.AddDate(0, 0, -weekday)
	gridEnd = gridStart.AddDate(0, 0, 42)
	return gridStart, gridEnd, monthStart, monthEnd
}

func buildCalendarMonthData(year, month int, selected time.Time, events []db.TblCalendarEvent, loc *time.Location, now time.Time) pages.CalendarData {
	gridStart, gridEnd, monthStart, _ := calendarMonthRange(year, month, loc)
	eventDays := calendarEventDaySet(events, gridStart, gridEnd, loc)

	prev := monthStart.AddDate(0, -1, 0)
	next := monthStart.AddDate(0, 1, 0)

	cells := make([]pages.CalendarDayCell, 0, 42)
	for i := 0; i < 42; i++ {
		day := gridStart.AddDate(0, 0, i)
		y, m, d := day.Date()
		key := calendarDayKey(y, int(m), d)
		inMonth := day.Month() == time.Month(month) && day.Year() == year
		cells = append(cells, pages.CalendarDayCell{
			Day:        d,
			InMonth:    inMonth,
			IsToday:    sameCalendarDay(day, now, loc),
			IsSelected: sameCalendarDay(day, selected, loc),
			HasEvents:  eventDays[key],
			Year:       y,
			Month:      int(m),
			LinkQuery:  fmt.Sprintf("?year=%d&month=%d&day=%d", y, int(m), d),
		})
	}

	dayEvents := filterEventsForDay(events, selected, loc)
	listItems := make([]pages.CalendarEventView, 0, len(dayEvents))
	for _, ev := range dayEvents {
		listItems = append(listItems, calendarEventView(ev, loc))
	}

	return pages.CalendarData{
		Year:           year,
		Month:          month,
		MonthLabel:     monthStart.Format("January 2006"),
		PrevLink:       fmt.Sprintf("?year=%d&month=%d&day=%d", prev.Year(), int(prev.Month()), selected.Day()),
		NextLink:       fmt.Sprintf("?year=%d&month=%d&day=%d", next.Year(), int(next.Month()), selected.Day()),
		TodayLink:      fmt.Sprintf("?year=%d&month=%d&day=%d", now.Year(), int(now.Month()), now.Day()),
		SelectedLabel:  selected.Format("Monday, January 2, 2006"),
		Cells:          cells,
		SelectedEvents: listItems,
	}
}

func calendarEventDaySet(events []db.TblCalendarEvent, gridStart, gridEnd time.Time, loc *time.Location) map[string]bool {
	out := make(map[string]bool)
	for d := gridStart; d.Before(gridEnd); d = d.AddDate(0, 0, 1) {
		y, m, day := d.Date()
		key := calendarDayKey(y, int(m), day)
		for _, ev := range events {
			if eventOverlapsLocalDay(ev, d, loc) {
				out[key] = true
				break
			}
		}
	}
	return out
}

func filterEventsForDay(events []db.TblCalendarEvent, day time.Time, loc *time.Location) []db.TblCalendarEvent {
	var out []db.TblCalendarEvent
	for _, ev := range events {
		if eventOverlapsLocalDay(ev, day, loc) {
			out = append(out, ev)
		}
	}
	return out
}

func eventOverlapsLocalDay(ev db.TblCalendarEvent, day time.Time, loc *time.Location) bool {
	y, m, d := day.Date()
	dayStart := time.Date(y, m, d, 0, 0, 0, 0, loc)
	dayEnd := dayStart.AddDate(0, 0, 1)
	return ev.StartsAt.Before(dayEnd.UTC()) && ev.EndsAt.After(dayStart.UTC())
}

func sameCalendarDay(a, b time.Time, loc *time.Location) bool {
	ay, am, ad := a.In(loc).Date()
	by, bm, bd := b.In(loc).Date()
	return ay == by && am == bm && ad == bd
}

func calendarDayKey(year, month, day int) string {
	return fmt.Sprintf("%04d-%02d-%02d", year, month, day)
}

func calendarEventView(ev db.TblCalendarEvent, loc *time.Location) pages.CalendarEventView {
	start := ev.StartsAt.In(loc)
	end := ev.EndsAt.In(loc)
	timeLabel := ""
	if ev.AllDay != 0 {
		timeLabel = "All day"
	} else {
		timeLabel = start.Format("3:04 PM")
		if !start.Equal(end) {
			timeLabel += " – " + end.Format("3:04 PM")
		}
	}
	desc := html.SanitizeRichContent(ev.Description)
	if len(desc) > 200 {
		desc = desc[:200] + "…"
	}
	return pages.CalendarEventView{
		Title:       ev.Title,
		TimeLabel:   timeLabel,
		Location:    ev.Location,
		Description: desc,
	}
}