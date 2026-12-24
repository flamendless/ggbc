package handler

import (
	"context"
	"strings"
	"time"
	"unicode"

	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/service"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func buildLessonViews(rows []db.TblLesson, tz string) []pages.LessonView {
	out := make([]pages.LessonView, 0, len(rows))
	for _, l := range rows {
		desc := strings.TrimSpace(l.Description)
		if len(desc) > 180 {
			desc = desc[:177] + "…"
		}
		bookLabel := formatBibleBookLabel(l.BibleBook)
		preached := ""
		if l.PreachedAt.Valid {
			preached = formatLessonDate(l.PreachedAt.Time, tz)
		}
		out = append(out, pages.LessonView{
			ID:              l.ID,
			Title:           l.Title,
			Slug:            l.Slug,
			Description:     desc,
			ScriptureRef:    strings.TrimSpace(l.ScriptureRef),
			BibleBook:       l.BibleBook,
			BibleBookLabel:  bookLabel,
			PreachedAtLabel: preached,
		})
	}
	return out
}

func buildBibleBookShelves(lessons []db.TblLesson) (ot, nt []pages.BookSpine) {
	counts := make(map[string]int)
	for _, l := range lessons {
		book := strings.TrimSpace(l.BibleBook)
		if book != "" {
			counts[strings.ToUpper(book)]++
		}
	}
	for _, book := range enums.AllBibleBooks {
		key := book.String()
		spine := pages.BookSpine{
			Value: key,
			Label: formatBibleBookLabel(key),
			Count: counts[key],
		}
		if book <= enums.BIBLE_BOOK_MALACHI {
			ot = append(ot, spine)
		} else {
			nt = append(nt, spine)
		}
	}
	return ot, nt
}

func countBooksWithLessons(lessons []db.TblLesson) int {
	books := make(map[string]struct{})
	for _, l := range lessons {
		if b := strings.TrimSpace(l.BibleBook); b != "" {
			books[strings.ToUpper(b)] = struct{}{}
		}
	}
	return len(books)
}

func buildBibleBookOptions() []pages.BibleBookOption {
	out := make([]pages.BibleBookOption, 0, len(enums.AllBibleBooks))
	for _, book := range enums.AllBibleBooks {
		out = append(out, pages.BibleBookOption{
			Value: book.String(),
			Label: formatBibleBookLabel(book.String()),
		})
	}
	return out
}

func formatBibleBookLabel(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	parts := strings.Split(s, "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		lower := strings.ToLower(part)
		if runes := []rune(lower); len(runes) > 0 && unicode.IsDigit(runes[0]) {
			parts[i] = lower
			continue
		}
		if i > 0 && (lower == "of" || lower == "the" || lower == "and") {
			parts[i] = lower
			continue
		}
		title := []rune(lower)
		title[0] = unicode.ToUpper(title[0])
		parts[i] = string(title)
	}
	return strings.Join(parts, " ")
}

func formatLessonDate(t time.Time, tz string) string {
	if tz != "" {
		if loc, err := time.LoadLocation(tz); err == nil {
			t = t.In(loc)
		}
	}
	return t.Format("January 2, 2006")
}

func filterPublishedLessons(rows []db.TblLesson) []db.TblLesson {
	out := make([]db.TblLesson, 0, len(rows))
	for _, l := range rows {
		if enums.ParseLessonStatusToEnum(l.Status) == enums.LESSON_STATUS_PUBLISHED {
			out = append(out, l)
		}
	}
	return out
}

func filterLessonsByBook(rows []db.TblLesson, book string) []db.TblLesson {
	book = strings.TrimSpace(book)
	if book == "" {
		return rows
	}
	out := make([]db.TblLesson, 0, len(rows))
	for _, l := range rows {
		if strings.EqualFold(l.BibleBook, book) {
			out = append(out, l)
		}
	}
	return out
}

var defaultLessonQuickTopics = []string{"Grace", "Faith", "Prayer", "Salvation", "Romans"}

func buildLessonOverview(ctx context.Context, lessons *service.LessonService) pages.LessonOverview {
	overview := pages.LessonOverview{QuickTopics: defaultLessonQuickTopics}

	rows, err := lessons.List(ctx, enums.LESSON_STATUS_PUBLISHED, 10000, 0)
	if err != nil {
		return overview
	}

	books := make(map[string]struct{})
	series := make(map[string]struct{})
	var earliest, latest time.Time

	for _, l := range rows {
		if book := strings.TrimSpace(l.BibleBook); book != "" {
			books[book] = struct{}{}
		}
		if l.SeriesID.Valid && strings.TrimSpace(l.SeriesID.String) != "" {
			series[l.SeriesID.String] = struct{}{}
		}
		if l.PreachedAt.Valid {
			t := l.PreachedAt.Time
			if earliest.IsZero() || t.Before(earliest) {
				earliest = t
			}
			if latest.IsZero() || t.After(latest) {
				latest = t
			}
		}
	}

	overview.TotalLessons = len(rows)
	overview.BibleBooks = len(books)
	overview.SeriesCount = len(series)
	overview.YearsTeaching = yearsTeachingSpan(earliest, latest)

	if tags, err := lessons.ListTags(ctx); err == nil {
		overview.TopicsCount = len(tags)
		if len(tags) > 0 {
			topics := make([]string, 0, 5)
			for i, tag := range tags {
				if i >= 5 {
					break
				}
				topics = append(topics, tag.Name)
			}
			overview.QuickTopics = topics
		}
	}

	return overview
}

func yearsTeachingSpan(earliest, latest time.Time) int {
	if earliest.IsZero() || latest.IsZero() {
		return 0
	}
	years := latest.Year() - earliest.Year()
	if years < 1 {
		return 1
	}
	return years + 1
}
