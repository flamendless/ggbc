package flash

import (
	"net/http"
	"net/url"
)

const errorCookie = "ggbc_flash_error"
const successCookie = "ggbc_flash_success"
const inviteLinkCookie = "ggbc_flash_invite_link"

// SetError stores a one-time error message for the next page load.
func SetError(w http.ResponseWriter, msg string) {
	setFlash(w, errorCookie, msg)
}

// SetSuccess stores a one-time success message for the next page load.
func SetSuccess(w http.ResponseWriter, msg string) {
	setFlash(w, successCookie, msg)
}

// SetInviteLink stores a one-time invite URL for the admin users page.
func SetInviteLink(w http.ResponseWriter, link string) {
	setFlash(w, inviteLinkCookie, link)
}

// ConsumeInviteLink reads and clears a pending invite link.
func ConsumeInviteLink(w http.ResponseWriter, r *http.Request) string {
	return consumeFlash(w, r, inviteLinkCookie)
}

func setFlash(w http.ResponseWriter, name, msg string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    url.QueryEscape(msg),
		Path:     "/",
		MaxAge:   60,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// Consume reads and clears pending flash messages.
func Consume(w http.ResponseWriter, r *http.Request) (errorMsg, successMsg string) {
	errorMsg = consumeFlash(w, r, errorCookie)
	successMsg = consumeFlash(w, r, successCookie)
	return errorMsg, successMsg
}

func consumeFlash(w http.ResponseWriter, r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil || c.Value == "" {
		return ""
	}
	http.SetCookie(w, &http.Cookie{
		Name:   name,
		Path:   "/",
		MaxAge: -1,
	})
	msg, err := url.QueryUnescape(c.Value)
	if err != nil {
		return ""
	}
	return msg
}
