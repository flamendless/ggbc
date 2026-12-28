package pages

import "testing"

func TestGoogleMapsLinkURL_prefersConfiguredURL(t *testing.T) {
	got := GoogleMapsLinkURL("https://maps.app.goo.gl/example", "Some Address")
	if got != "https://maps.app.goo.gl/example" {
		t.Fatalf("got %q, want configured URL", got)
	}
}

func TestGoogleMapsLinkURL_fallsBackToAddressSearch(t *testing.T) {
	got := GoogleMapsLinkURL("", "123 Main St")
	if got != "https://www.google.com/maps/search/?api=1&query=123+Main+St" {
		t.Fatalf("unexpected fallback: %q", got)
	}
}