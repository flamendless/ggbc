package handler

import (
	"testing"

	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/service"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func TestFormatClockTime(t *testing.T) {
	if got := formatClockTime("09:00"); got != "9:00 AM" {
		t.Fatalf("got %q", got)
	}
	if got := formatClockTime("18:30"); got != "6:30 PM" {
		t.Fatalf("got %q", got)
	}
}

func TestBuildScheduleBarItems(t *testing.T) {
	items := buildScheduleBarItems([]service.ScheduleWithDays{
		{
			Schedule: db.TblSchedule{Name: "Sunday Worship", StartTime: "09:00", EndTime: "11:30"},
			Days:     []enums.DayOfWeek{enums.DAY_OF_WEEK_SUNDAY},
		},
	})
	if len(items) != 1 {
		t.Fatalf("len = %d", len(items))
	}
	if items[0].DayLabel != "Sundays" {
		t.Fatalf("day = %q", items[0].DayLabel)
	}
	if items[0].Times != "9:00 AM - 11:30 AM" {
		t.Fatalf("times = %q", items[0].Times)
	}
}

func TestBuildMinistryViewsFiltersDraft(t *testing.T) {
	rows := []db.TblMinistry{
		{ID: "a", Name: "Published", Status: enums.PUBLISH_STATUS_PUBLISHED.String()},
		{ID: "b", Name: "Draft", Status: enums.PUBLISH_STATUS_DRAFT.String()},
	}
	views := buildMinistryViews(rows, map[string][]db.TblMinistryImage{})
	if len(views) != 1 || views[0].Name != "Published" {
		t.Fatalf("unexpected views: %+v", views)
	}
}

func TestScheduleBarLine(t *testing.T) {
	line := scheduleBarLine([]pages.ScheduleBarItem{
		{DayLabel: "Sundays", Times: "9:00 AM - 11:30 AM"},
	})
	if line != "Sundays: 9:00 AM - 11:30 AM" {
		t.Fatalf("got %q", line)
	}
}
