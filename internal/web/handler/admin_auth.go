package handler

import (
	"log/slog"
	"net/http"

	"github.com/flamendless/ggbc/internal/auth"
	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/utils"
	"github.com/flamendless/ggbc/internal/web/flash"
)

func (p *Pages) session(w http.ResponseWriter, r *http.Request) (*port.TokenClaims, error) {
	access := auth.CookieValue(r.Header, auth.CookieAccess)
	claims, err := p.deps.Auth.ParseAccess(r.Context(), access)
	if err == nil {
		return claims, nil
	}
	refresh := auth.CookieValue(r.Header, auth.CookieRefresh)
	if refresh == "" {
		return nil, errs.ErrUnauthorized
	}
	res, err := p.deps.Auth.Refresh(r.Context(), refresh)
	if err != nil {
		return nil, errs.ErrUnauthorized
	}
	auth.SetAuthCookies(w.Header(), p.deps.Cfg, res.AccessToken, res.RefreshToken)
	return p.deps.Auth.ParseAccess(r.Context(), res.AccessToken)
}

func (p *Pages) requireAdmin(w http.ResponseWriter, r *http.Request) (*port.TokenClaims, bool) {
	claims, err := p.session(w, r)
	if err != nil {
		http.Redirect(w, r, constants.RouteAdminLogin, http.StatusSeeOther)
		return nil, false
	}
	return claims, true
}

func (p *Pages) requirePermission(w http.ResponseWriter, r *http.Request, perm enums.Permission) (*port.TokenClaims, bool) {
	claims, err := p.session(w, r)
	if err != nil {
		http.Redirect(w, r, constants.RouteAdminLogin, http.StatusSeeOther)
		return nil, false
	}
	if p.deps.Perms == nil || !p.deps.Perms.UserTypeHasPermission(claims.UserType, perm) {
		p.logForbidden(r, claims, perm)
		flash.SetError(w, errs.UserMessage(errs.ErrForbidden))
		http.Redirect(w, r, constants.RouteAdmin, http.StatusSeeOther)
		return nil, false
	}
	return claims, true
}

func (p *Pages) logForbidden(r *http.Request, claims *port.TokenClaims, perm enums.Permission) {
	if p.deps.Logger != nil {
		p.deps.Logger.Warn("admin forbidden",
			slog.String("user_id", claims.UserID),
			slog.String("permission", perm.String()),
			slog.String("path", r.URL.Path),
		)
	}
}

func (p *Pages) adminNavVisible(claims *port.TokenClaims) map[string]bool {
	has := func(perm enums.Permission) bool {
		return p.deps.Perms != nil && p.deps.Perms.UserTypeHasPermission(claims.UserType, perm)
	}
	return map[string]bool{
		"dashboard":        true,
		"lessons":          has(enums.PERMISSION_LESSON_READ),
		"content":          has(enums.PERMISSION_CONTENT_READ),
		"settings":         has(enums.PERMISSION_CONTENT_MANAGE),
		"schedules":        has(enums.PERMISSION_CONTENT_MANAGE),
		"calendar-events":  has(enums.PERMISSION_CONTENT_MANAGE),
		"ministries":       has(enums.PERMISSION_MEDIA_MANAGE),
		"showcase":         has(enums.PERMISSION_MEDIA_MANAGE),
		"users":            claims.UserType.IsSuperuser(),
		"audit":            has(enums.PERMISSION_AUDIT_READ),
		"downloads":        has(enums.PERMISSION_LESSON_READ),
	}
}

func (p *Pages) clientIP(r *http.Request) string {
	return utils.ClientIP(r, p.deps.Cfg.TrustedProxies)
}