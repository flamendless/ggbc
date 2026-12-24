package pages

import (
	"net/url"
	"strings"
)

const (
	FallbackPeekAbout     = "/static/img/fallbacks/peek-who-we-are.svg"
	FallbackPeekMinistry  = "/static/img/fallbacks/peek-ministry.svg"
	FallbackPeekLessons   = "/static/img/fallbacks/peek-lessons.svg"
	FallbackMinistry      = "/static/img/fallbacks/ministry-fellowship.svg"
	FallbackGalleryWorship  = "/static/img/fallbacks/gallery-sunday-worship.svg"
	FallbackGalleryFellow = "/static/img/fallbacks/gallery-fellowship.svg"
	FallbackGalleryOutreach = "/static/img/fallbacks/gallery-outreach.svg"
	FallbackPastorPortrait  = "/static/img/fallbacks/pastor-portrait.svg"
	FallbackConnectWelcome  = "/static/img/fallbacks/connect-welcome.svg"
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