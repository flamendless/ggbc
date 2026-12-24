package pages

import "testing"

func TestIsStockPlaceholder(t *testing.T) {
	cases := map[string]bool{
		"": true,
		"/static/images/hero-placeholder.svg":    true,
		"/static/images/gallery-placeholder.svg": true,
		"/static/images/pastor-placeholder.svg":  true,
		"/uploads/ministry/abc.jpg":              false,
	}
	for path, want := range cases {
		if got := IsStockPlaceholder(path); got != want {
			t.Errorf("IsStockPlaceholder(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestMinistryDisplayImage_usesFallbackForPlaceholder(t *testing.T) {
	if got := MinistryDisplayImage("/static/images/gallery-placeholder.svg"); got != FallbackMinistry {
		t.Fatalf("got %q", got)
	}
}

func TestPastorDisplayImage_emptyUsesFallback(t *testing.T) {
	if got := PastorDisplayImage(""); got != FallbackPastorPortrait {
		t.Fatalf("got %q", got)
	}
}