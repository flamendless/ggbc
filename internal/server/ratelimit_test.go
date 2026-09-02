package server

import (
	"net/http/httptest"
	"testing"

	ggbcv1connect "github.com/flamendless/ggbc/gen/ggbc/v1/ggbcv1connect"
	"github.com/flamendless/ggbc/internal/constants"
)

func TestIsLoginAttempt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		path   string
		want   bool
	}{
		{name: "admin login post", method: "POST", path: constants.RouteAdminLogin, want: true},
		{name: "admin login get", method: "GET", path: constants.RouteAdminLogin, want: false},
		{name: "rpc login", method: "POST", path: ggbcv1connect.AuthServiceLoginProcedure, want: true},
		{name: "home", method: "GET", path: "/", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if got := isLoginAttempt(req); got != tt.want {
				t.Fatalf("isLoginAttempt() = %v, want %v", got, tt.want)
			}
		})
	}
}
