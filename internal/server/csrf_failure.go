package server

import (
	"net/http"
	"strings"

	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/web/flash"
)

func csrfFailure(w http.ResponseWriter, r *http.Request) {
	flash.SetError(w, "Your session expired. Please try again.")
	target := r.Referer()
	if target == "" {
		if strings.HasPrefix(r.URL.Path, "/admin") {
			target = constants.RouteAdminLogin
		} else {
			target = "/"
		}
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}
