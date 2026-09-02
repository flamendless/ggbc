package handler

import (
	"testing"
	"time"

	"github.com/flamendless/ggbc/internal/db"
)

func TestFormatBibleBookLabel(t *testing.T) {
	tests := map[string]string{
		"":           "",
		"JOHN":       "John",
		"1_CORINTHIANS": "1 Corinthians",
		"SONG_OF_SONGS": "Song of Songs",
	}
	for in, want := range tests {
		if got := formatBibleBookLabel(in); got != want {
			t.Errorf("formatBibleBookLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFilterPublishedLessons(t *testing.T) {
	rows := []db.TblLesson{
		{ID: "1", Status: "PUBLISHED"},
		{ID: "2", Status: "DRAFT"},
	}
	out := filterPublishedLessons(rows)
	if len(out) != 1 || out[0].ID != "1" {
		t.Fatalf("filterPublishedLessons() = %v, want one published lesson", out)
	}
}

func TestFilterLessonsByBook(t *testing.T) {
	rows := []db.TblLesson{
		{ID: "1", BibleBook: "JOHN"},
		{ID: "2", BibleBook: "ROMANS"},
	}
	out := filterLessonsByBook(rows, "JOHN")
	if len(out) != 1 || out[0].ID != "1" {
		t.Fatalf("filterLessonsByBook() = %v, want John lesson", out)
	}
	if len(filterLessonsByBook(rows, "")) != 2 {
		t.Fatal("empty book filter should return all rows")
	}
}

func TestFormatLessonDate(t *testing.T) {
	tm := time.Date(2024, 3, 15, 12, 0, 0, 0, time.UTC)
	got := formatLessonDate(tm, "UTC")
	if got != "March 15, 2024" {
		t.Fatalf("formatLessonDate() = %q", got)
	}
}

func TestYearsTeachingSpan(t *testing.T) {
	earliest := time.Date(2020, 3, 1, 0, 0, 0, 0, time.UTC)
	latest := time.Date(2024, 8, 1, 0, 0, 0, 0, time.UTC)
	if got := yearsTeachingSpan(earliest, latest); got != 5 {
		t.Fatalf("yearsTeachingSpan() = %d, want 5", got)
	}
	if got := yearsTeachingSpan(time.Time{}, latest); got != 0 {
		t.Fatalf("yearsTeachingSpan() with zero earliest = %d, want 0", got)
	}
}
