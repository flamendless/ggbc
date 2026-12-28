// Fallback JPEGs are bundled under web/static/img/fallbacks/ (Pexels License).
package pages

import (
	"net/url"
	"strings"

	"github.com/flamendless/ggbc/web/templates"
)

const (
	FallbackPeekAbout       = "/static/img/fallbacks/peek-who-we-are.jpg"
	FallbackPeekMinistry    = "/static/img/fallbacks/peek-ministry.jpg"
	FallbackPeekLessons     = "/static/img/fallbacks/peek-lessons.jpg"
	FallbackMinistry        = "/static/img/fallbacks/ministry-fellowship.jpg"
	FallbackGalleryWorship  = "/static/img/fallbacks/gallery-sunday-worship.jpg"
	FallbackGalleryFellow   = "/static/img/fallbacks/gallery-fellowship.jpg"
	FallbackGalleryOutreach = "/static/img/fallbacks/gallery-outreach.jpg"
	FallbackPastorPortrait  = "/static/img/fallbacks/pastor-portrait.jpg"
	FallbackConnectWelcome  = "/static/img/fallbacks/connect-welcome.jpg"
	FallbackConnectMap      = "/static/img/fallbacks/connect-map.svg"
)

func IsStockPlaceholder(path string) bool {
	path = strings.TrimSpace(path)
	if path == "" {
		return true
	}
	return strings.Contains(path, "-placeholder.") || strings.Contains(path, "placeholder.svg")
}

func MinistryDisplayImage(path string) string {
	if IsStockPlaceholder(path) {
		return FallbackMinistry
	}
	return path
}

func PastorDisplayImage(path string) string {
	if strings.TrimSpace(path) == "" || IsStockPlaceholder(path) {
		return FallbackPastorPortrait
	}
	return path
}

func ConnectWelcomeImage(heroPath string) string {
	if IsStockPlaceholder(heroPath) {
		return FallbackConnectWelcome
	}
	return heroPath
}

func GoogleMapsLink(address string) string {
	q := strings.TrimSpace(address)
	if q == "" {
		q = "Gospel of Grace Baptist Church, Metropolis Greens, General Trias, Cavite, Philippines"
	}
	return "https://www.google.com/maps/search/?api=1&query=" + url.QueryEscape(q)
}

func GoogleMapsLinkURL(mapsURL, address string) string {
	if u := strings.TrimSpace(mapsURL); u != "" {
		return u
	}
	return GoogleMapsLink(address)
}

func (s SiteSettingsView) MapsHref() string {
	return GoogleMapsLinkURL(s.GoogleMapsURL, s.ChurchAddress)
}

func (s SiteSettingsView) ToSocialLinks() templates.PublicSocialLinksData {
	return templates.PublicSocialLinksData{
		FacebookURL:  s.FacebookURL,
		YouTubeURL:   s.YouTubeURL,
		InstagramURL: s.InstagramURL,
		TikTokURL:    s.TikTokURL,
		XURL:         s.XURL,
	}
}