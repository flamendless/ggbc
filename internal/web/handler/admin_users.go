package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/utils"
	"github.com/flamendless/ggbc/internal/web/flash"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) AdminUsers(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_USER_MANAGE)
	if !ok {
		return
	}
	ctx := r.Context()
	users, _ := p.deps.Auth.ListUsers(ctx)
	items := make([]pages.UserItem, 0, len(users))
	for _, u := range users {
		label := strings.TrimSpace(u.FirstName + " " + u.LastName)
		if label == "" {
			label = u.Email
		}
		items = append(items, pages.UserItem{
			ID: u.ID, Email: u.Email, UserType: u.UserType,
			DisplayName: label, AccountStatus: u.AccountStatus,
		})
	}
	pending, _ := p.deps.Auth.ListPendingInvites(ctx)
	pendingItems := make([]pages.PendingInviteItem, 0, len(pending))
	tz := p.deps.Cfg.DefaultTimezone
	for _, row := range pending {
		pendingItems = append(pendingItems, pages.PendingInviteItem{
			Email: row.Email, UserType: row.UserType,
			ExpiresLabel: utils.FormatTimeDisplay(row.ExpiresAt, tz),
		})
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	inviteLink := flash.ConsumeInviteLink(w, r)
	data := pages.AdminUsersData{
		Users: items, Pending: pendingItems, InviteLink: inviteLink,
		CanInvite: claims.UserType.IsSuperuser(),
	}
	_ = pages.AdminUsers(data, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(ctx, w)
}

func (p *Pages) AdminUserInvite(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_USER_MANAGE)
	if !ok {
		return
	}
	if !claims.UserType.IsSuperuser() {
		flash.SetError(w, errs.UserMessage(errs.ErrForbidden))
		http.Redirect(w, r, constants.RouteAdminUsers, http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		flash.SetError(w, "Invalid form submission.")
		http.Redirect(w, r, constants.RouteAdminUsers, http.StatusSeeOther)
		return
	}
	email := r.FormValue("email")
	ut := enums.ParseUserTypeToEnum(r.FormValue("user_type"))
	if ut == enums.USER_TYPE_UNDEFINED {
		ut = enums.USER_TYPE_EDITOR
	}
	ttl := 7 * 24 * time.Hour
	if d := strings.TrimSpace(r.FormValue("invite_expires_days")); d == "14" {
		ttl = 14 * 24 * time.Hour
	}
	res, err := p.deps.Auth.InviteUser(r.Context(), claims.UserID, email, ut, ttl, p.clientIP(r))
	if err != nil {
		flash.SetError(w, errs.UserMessage(err))
		http.Redirect(w, r, constants.RouteAdminUsers, http.StatusSeeOther)
		return
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	link := fmt.Sprintf("%s://%s/admin/accept-invite?token=%s", scheme, r.Host, res.Token)
	flash.SetSuccess(w, "Invite created. Copy the setup link below — email is not configured.")
	flash.SetInviteLink(w, link)
	http.Redirect(w, r, constants.RouteAdminUsers, http.StatusSeeOther)
}

func (p *Pages) AdminAcceptInvite(w http.ResponseWriter, r *http.Request) {
	csrfName, csrfToken := csrfToken(r)
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	if token == "" {
		token = strings.TrimSpace(r.FormValue("token"))
	}
	toastMsg, _ := p.adminFlash(w, r, "", "")
	_ = pages.AdminAcceptInvite(token, toastMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminAcceptInvitePost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, constants.RouteAdminAcceptInvite, http.StatusSeeOther)
		return
	}
	token := strings.TrimSpace(r.FormValue("token"))
	password := r.FormValue("password")
	confirm := r.FormValue("password_confirm")
	if password == "" || password != confirm {
		flash.SetError(w, "Passwords must match.")
		http.Redirect(w, r, constants.RouteAdminAcceptInvite+"?token="+token, http.StatusSeeOther)
		return
	}
	if err := p.deps.Auth.AcceptInvite(r.Context(), token, password, p.clientIP(r)); err != nil {
		flash.SetError(w, errs.UserMessage(err))
		http.Redirect(w, r, constants.RouteAdminAcceptInvite+"?token="+token, http.StatusSeeOther)
		return
	}
	flash.SetSuccess(w, "Your account is ready. Sign in below.")
	http.Redirect(w, r, constants.RouteAdminLogin, http.StatusSeeOther)
}