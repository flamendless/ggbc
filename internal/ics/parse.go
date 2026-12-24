package ics

import (
	"bufio"
	"io"
	"strings"
	"time"
)

// Event is a minimal VEVENT extracted from an iCalendar feed.
type Event struct {
	Summary     string
	Description string
	Location    string
	Start       time.Time
	End         time.Time
	AllDay      bool
	UID         string
}

// ParseFile reads standard RFC5545-style VEVENT components (unfolded lines).
func ParseFile(r io.Reader) ([]Event, error) {
	var lines []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return ParseLines(lines), nil
}

// ParseLines parses unfolded iCalendar content lines.
func ParseLines(lines []string) []Event {
	var out []Event
	var cur *Event
	inEvent := false

	for _, raw := range lines {
		line := raw
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			continue
		}
		if line == "BEGIN:VEVENT" {
			inEvent = true
			ev := Event{}
			cur = &ev
			continue
		}
		if line == "END:VEVENT" {
			if inEvent && cur != nil {
				if !cur.Start.IsZero() {
					if cur.End.IsZero() {
						if cur.AllDay {
							cur.End = cur.Start.Add(24 * time.Hour)
						} else {
							cur.End = cur.Start.Add(time.Hour)
						}
					}
					out = append(out, *cur)
				}
			}
			inEvent = false
			cur = nil
			continue
		}
		if !inEvent || cur == nil {
			continue
		}
		key, val := splitProp(line)
		switch key {
		case "SUMMARY":
			cur.Summary = val
		case "DESCRIPTION":
			cur.Description = val
		case "LOCATION":
			cur.Location = val
		case "UID":
			cur.UID = val
		case "DTSTART":
			t, allDay := parseICSTime(val)
			cur.Start = t
			cur.AllDay = allDay
		case "DTEND":
			t, allDay := parseICSTime(val)
			cur.End = t
			if allDay {
				cur.AllDay = true
			}
		}
	}
	return out
}

func splitProp(line string) (string, string) {
	idx := strings.Index(line, ":")
	if idx < 0 {
		return line, ""
	}
	keyPart := line[:idx]
	val := line[idx+1:]
	semicolon := strings.Index(keyPart, ";")
	if semicolon >= 0 {
		keyPart = keyPart[:semicolon]
	}
	return strings.ToUpper(keyPart), unescape(val)
}

func unescape(s string) string {
	s = strings.ReplaceAll(s, `\n`, "\n")
	s = strings.ReplaceAll(s, `\;`, ";")
	s = strings.ReplaceAll(s, `\,`, ",")
	s = strings.ReplaceAll(s, `\\`, `\`)
	return strings.TrimSpace(s)
}

func parseICSTime(val string) (time.Time, bool) {
	val = strings.TrimSpace(val)
	if val == "" {
		return time.Time{}, false
	}
	if len(val) == 8 && !strings.Contains(val, "T") {
		t, err := time.Parse("20060102", val)
		if err != nil {
			return time.Time{}, true
		}
		return t.UTC(), true
	}
	val = strings.TrimSuffix(val, "Z")
	if strings.Contains(val, "T") {
		if len(val) == 15 {
			t, err := time.Parse("20060102T150405", val)
			if err == nil {
				return t.UTC(), false
			}
		}
		t, err := time.Parse(time.RFC3339, val)
		if err == nil {
			return t.UTC(), false
		}
	}
	return time.Time{}, false
}