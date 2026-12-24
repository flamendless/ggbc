package handler

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/html"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/service"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func formatClockTime(t string) string {
	parsed, err := time.Parse("15:04", t)
	if err != nil {
		return t
	}
	return parsed.Format("3:04 PM")
}

func formatScheduleRange(start, end string) string {
	return formatClockTime(start) + " - " + formatClockTime(end)
}

func dayLabelPlural(d enums.DayOfWeek) string {
	switch d {
	case enums.DAY_OF_WEEK_SUNDAY:
		return "Sundays"
	case enums.DAY_OF_WEEK_MONDAY:
		return "Mondays"
	case enums.DAY_OF_WEEK_TUESDAY:
		return "Tuesdays"
	case enums.DAY_OF_WEEK_WEDNESDAY:
		return "Wednesdays"
	case enums.DAY_OF_WEEK_THURSDAY:
		return "Thursdays"
	case enums.DAY_OF_WEEK_FRIDAY:
		return "Fridays"
	case enums.DAY_OF_WEEK_SATURDAY:
		return "Saturdays"
	default:
		return ""
	}
}

func buildScheduleBarItems(schedules []service.ScheduleWithDays) []pages.ScheduleBarItem {
	type slot struct {
		start string
		end   string
	}
	byDay := make(map[enums.DayOfWeek][]slot)

	for _, s := range schedules {
		for _, day := range s.Days {
			byDay[day] = append(byDay[day], slot{start: s.Schedule.StartTime, end: s.Schedule.EndTime})
		}
	}

	days := make([]enums.DayOfWeek, 0, len(byDay))
	for day := range byDay {
		days = append(days, day)
	}
	sort.Slice(days, func(i, j int) bool { return days[i] < days[j] })

	out := make([]pages.ScheduleBarItem, 0, len(days))
	for _, day := range days {
		slots := byDay[day]
		sort.Slice(slots, func(i, j int) bool {
			if slots[i].start == slots[j].start {
				return slots[i].end < slots[j].end
			}
			return slots[i].start < slots[j].start
		})
		times := make([]string, 0, len(slots))
		for _, slot := range slots {
			times = append(times, formatScheduleRange(slot.start, slot.end))
		}
		out = append(out, pages.ScheduleBarItem{
			DayLabel: dayLabelPlural(day),
			Times:    strings.Join(times, " | "),
		})
	}
	return out
}

func buildMinistryViews(rows []db.TblMinistry, images map[string][]db.TblMinistryImage) []pages.MinistryView {
	out := make([]pages.MinistryView, 0)
	for _, row := range rows {
		if enums.ParsePublishStatusToEnum(row.Status) != enums.PUBLISH_STATUS_PUBLISHED {
			continue
		}
		view := pages.MinistryView{
			Name:        row.Name,
			Description: html.SanitizeRichContent(row.Description),
			ImagePath:   "/static/images/gallery-placeholder.svg",
			ImageAlt:    row.Name,
		}
		if imgs := images[row.ID]; len(imgs) > 0 {
			view.ImagePath = imgs[0].FilePath
			if imgs[0].AltText != "" {
				view.ImageAlt = imgs[0].AltText
			}
		}
		out = append(out, view)
	}
	return out
}

func buildShowcaseViews(rows []db.TblShowcaseImage) []pages.ShowcaseView {
	out := make([]pages.ShowcaseView, 0, len(rows))
	for _, row := range rows {
		if enums.ParsePublishStatusToEnum(row.Status) != enums.PUBLISH_STATUS_PUBLISHED {
			continue
		}
		alt := row.AltText
		if alt == "" {
			alt = row.Title
		}
		out = append(out, pages.ShowcaseView{
			Title:     row.Title,
			AltText:   alt,
			ImagePath: row.FilePath,
		})
	}
	return out
}

func pickHeroImage(showcase []pages.ShowcaseView) string {
	if len(showcase) > 0 {
		return showcase[0].ImagePath
	}
	return "/static/images/hero-placeholder.svg"
}

func scheduleBarLine(items []pages.ScheduleBarItem) string {
	if len(items) == 0 {
		return ""
	}
	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, fmt.Sprintf("%s: %s", item.DayLabel, item.Times))
	}
	return strings.Join(parts, "  ·  ")
}
