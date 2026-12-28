package pages

import "strings"

// LessonCoverAuthor is passed to knigopis-pereplet as the book author line.
func LessonCoverAuthor(scriptureRef string) string {
	if s := strings.TrimSpace(scriptureRef); s != "" {
		return s
	}
	return "GGBC"
}