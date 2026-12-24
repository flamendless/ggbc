package server

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	ggbcv1connect "github.com/flamendless/ggbc/gen/ggbc/v1/ggbcv1connect"
	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/utils"
	"github.com/flamendless/ggbc/internal/web/flash"
)

type limiterEntry struct {
	lim      *rate.Limiter
	lastSeen time.Time
}

type RateLimiter struct {
	mu       sync.Mutex
	limiters map[string]*limiterEntry
	r        rate.Limit
	b        int
	ttl      time.Duration
	trusted  []string
}

func NewRateLimiter(limit int, window time.Duration, trusted []string) *RateLimiter {
	if limit < 1 {
		limit = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &RateLimiter{
		limiters: make(map[string]*limiterEntry),
		r:        rate.Every(window / time.Duration(limit)),
		b:        limit,
		ttl:      window * 3,
		trusted:  trusted,
	}
}

func (rl *RateLimiter) get(key string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	if e, ok := rl.limiters[key]; ok {
		e.lastSeen = now
		rl.evictLocked(now)
		return e.lim
	}
	l := rate.NewLimiter(rl.r, rl.b)
	rl.limiters[key] = &limiterEntry{lim: l, lastSeen: now}
	rl.evictLocked(now)
	return l
}

func (rl *RateLimiter) evictLocked(now time.Time) {
	if len(rl.limiters) < 2048 {
		return
	}
	for k, e := range rl.limiters {
		if now.Sub(e.lastSeen) > rl.ttl {
			delete(rl.limiters, k)
		}
	}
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

func isAnonMultipartUpload(r *http.Request) bool {
	return r.Method == http.MethodPost &&
		r.URL.Path == constants.RouteAnonUpload &&
		strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/")
}

// LoginMiddleware rate-limits login POST attempts and anon password unlock per client IP.
func (rl *RateLimiter) LoginMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !isLoginAttempt(r) {
				next.ServeHTTP(w, r)
				return
			}
			if !rl.get(utils.ClientIP(r, rl.trusted)).Allow() {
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

// AnonUploadMiddleware rate-limits anonymous file uploads separately from password unlock.
func (rl *RateLimiter) AnonUploadMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !isAnonMultipartUpload(r) {
				next.ServeHTTP(w, r)
				return
			}
			if !rl.get(utils.ClientIP(r, rl.trusted)).Allow() {
				flash.SetError(w, "Too many uploads. Please wait and try again.")
				http.Redirect(w, r, constants.RouteAnonUpload, http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func NewRateLimiters(cfg config.Config) (login *RateLimiter, anonUpload *RateLimiter) {
	login = NewRateLimiter(cfg.RateLimitLogin, cfg.RateLimitWindow, cfg.TrustedProxies)
	anonUpload = NewRateLimiter(cfg.RateLimitAnonUpload, cfg.RateLimitWindow, cfg.TrustedProxies)
	return login, anonUpload
}