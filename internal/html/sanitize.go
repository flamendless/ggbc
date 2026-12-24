package html

import "github.com/microcosm-cc/bluemonday"

var richContentPolicy = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowAttrs("class").Globally()
	return p
}()

// SanitizeRichContent strips unsafe markup from admin-editable HTML before SSR.
func SanitizeRichContent(body string) string {
	if body == "" {
		return ""
	}
	return richContentPolicy.Sanitize(body)
}