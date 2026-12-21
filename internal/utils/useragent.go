package utils

import (
	"net/http"
	"strings"
)

type ClientMeta struct {
	UserAgent      string
	ClientPlatform string
	ClientBrowser  string
}

func ClientMetaFromRequest(r *http.Request) ClientMeta {
	ua := strings.TrimSpace(r.UserAgent())
	return ClientMeta{
		UserAgent:      ua,
		ClientPlatform: detectPlatform(ua),
		ClientBrowser:  detectBrowser(ua),
	}
}

func detectPlatform(ua string) string {
	lower := strings.ToLower(ua)
	if lower == "" {
		return "UNKNOWN"
	}
	if strings.Contains(lower, "ipad") || (strings.Contains(lower, "tablet") && !strings.Contains(lower, "phone")) {
		return "TABLET"
	}
	if strings.Contains(lower, "mobile") || strings.Contains(lower, "iphone") || strings.Contains(lower, "android") {
		return "MOBILE"
	}
	return "DESKTOP"
}

func detectBrowser(ua string) string {
	lower := strings.ToLower(ua)
	switch {
	case strings.Contains(lower, "edg/"):
		return "Edge"
	case strings.Contains(lower, "firefox/"):
		return "Firefox"
	case strings.Contains(lower, "chrome/") && !strings.Contains(lower, "edg/"):
		return "Chrome"
	case strings.Contains(lower, "safari/") && !strings.Contains(lower, "chrome/"):
		return "Safari"
	default:
		return "Other"
	}
}