package server

import (
	"net/http"
	"strings"

	"github.com/gorilla/csrf"
)

func csrfRequestMiddleware(isProduction bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/ggbc.v1.") {
				r = csrf.UnsafeSkipCheck(r)
			}
			if !isProduction {
				r = csrf.PlaintextHTTPRequest(r)
			}
			next.ServeHTTP(w, r)
		})
	}
}
