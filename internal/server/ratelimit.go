package server

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	ggbcv1connect "github.com/flamendless/ggbc/gen/ggbc/v1/ggbcv1connect"
	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/utils"
	"github.com/flamendless/ggbc/internal/web/flash"
)

type RateLimiter struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
	r        rate.Limit
	b        int
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	if limit < 1 {
		limit = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &RateLimiter{
		limiters: make(map[string]*rate.Limiter),
		r:        rate.Every(window / time.Duration(limit)),
		b:        limit,
	}
}

func (rl *RateLimiter) get(key string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if l, ok := rl.limiters[key]; ok {
		return l
	}
	l := rate.NewLimiter(rl.r, rl.b)
	rl.limiters[key] = l
	return l
}

func isLoginAttempt(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	switch r.URL.Path {
	case constants.RouteAdminLogin, ggbcv1connect.AuthServiceLoginProcedure:
		return true
	case constants.RouteAnonUpload:
		ct := r.Header.Get("Content-Type")
		return !strings.HasPrefix(ct, "multipart/")
	default:
		return false
	}
}

// LoginMiddleware rate-limits login POST attempts per client IP.
func (rl *RateLimiter) LoginMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !isLoginAttempt(r) {
				next.ServeHTTP(w, r)
				return
			}
			if !rl.get(utils.ClientIP(r)).Allow() {
				flash.SetError(w, "Too many attempts. Please wait and try again.")
				if r.URL.Path == constants.RouteAnonUpload {
					http.Redirect(w, r, constants.RouteAnonUpload, http.StatusSeeOther)
					return
				}
				http.Redirect(w, r, constants.RouteAdminLogin, http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
