package pages

import "testing"

func TestLessonCoverAuthor(t *testing.T) {
	if got := LessonCoverAuthor("John 3:16–18"); got != "John 3:16–18" {
		t.Fatalf("got %q", got)
	}
	if got := LessonCoverAuthor("  "); got != "GGBC" {
		t.Fatalf("got %q", got)
	}
}