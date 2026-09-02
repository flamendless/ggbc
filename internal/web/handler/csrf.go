package handler

import (
	"net/http"

	"github.com/gorilla/csrf"
)

const csrfFieldName = "gorilla.csrf.Token"

func csrfToken(r *http.Request) (name, token string) {
	return csrfFieldName, csrf.Token(r)
}
