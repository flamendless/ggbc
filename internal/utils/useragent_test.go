package utils

import (
	"net/http"
	"testing"
)

func TestClientMetaFromRequest(t *testing.T) {
	r, _ := http.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1")
	meta := ClientMetaFromRequest(r)
	if meta.ClientPlatform != "MOBILE" {
		t.Fatalf("platform: got %q", meta.ClientPlatform)
	}
	if meta.ClientBrowser != "Safari" {
		t.Fatalf("browser: got %q", meta.ClientBrowser)
	}
}