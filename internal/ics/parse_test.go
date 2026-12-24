package ics

import (
	"strings"
	"testing"
	"time"
)

func TestParseMinimalVEVENT(t *testing.T) {
	raw := `BEGIN:VCALENDAR
BEGIN:VEVENT
SUMMARY:Christmas Eve Service
DTSTART:20261224T180000Z
DTEND:20261224T200000Z
LOCATION:Main Sanctuary
DESCRIPTION:Family worship
UID:evt-1
END:VEVENT
END:VCALENDAR`
	events, err := ParseFile(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	ev := events[0]
	if ev.Summary != "Christmas Eve Service" {
		t.Fatalf("summary = %q", ev.Summary)
	}
	if ev.Location != "Main Sanctuary" {
		t.Fatalf("location = %q", ev.Location)
	}
	if ev.Start.UTC().Format(time.RFC3339) != "2026-12-24T18:00:00Z" {
		t.Fatalf("start = %v", ev.Start)
	}
}