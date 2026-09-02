package auth

import (
	"net/http"

	"github.com/flamendless/ggbc/internal/config"
)

const (
	CookieAccess  = "ggbc_access"
	CookieRefresh = "ggbc_refresh"
)

func SetAuthCookies(h http.Header, cfg config.Config, accessToken, refreshToken string) {
	secure := cfg.Env != config.EnvDevelopment
	addCookie(h, &http.Cookie{
		Name: CookieAccess, Value: accessToken, Path: "/",
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
		MaxAge: int(cfg.Paseto.AccessTokenTTL.Seconds()),
	})
	addCookie(h, &http.Cookie{
		Name: CookieRefresh, Value: refreshToken, Path: "/",
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
		MaxAge: int(cfg.Paseto.RefreshTokenTTL.Seconds()),
	})
}

func ClearAuthCookies(h http.Header, cfg config.Config) {
	secure := cfg.Env != config.EnvDevelopment
	for _, name := range []string{CookieAccess, CookieRefresh} {
		addCookie(h, &http.Cookie{
			Name: name, Value: "", Path: "/",
			HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: -1,
		})
	}
}

func CookieValue(h http.Header, name string) string {
	req := http.Request{Header: h}
	c, err := req.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}

func addCookie(h http.Header, c *http.Cookie) {
	h.Add("Set-Cookie", c.String())
}
