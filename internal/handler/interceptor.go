package handler

import (
	"context"
	"log/slog"
	"time"

	"connectrpc.com/connect"

	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
	webhandler "github.com/flamendless/ggbc/internal/web/handler"
)

type ctxKey string

const claimsKey ctxKey = "claims"

func LoggingInterceptor(logger *slog.Logger) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()
			resp, err := next(ctx, req)
			code := connect.CodeOf(err)
			level := slog.LevelInfo
			if err != nil {
				level = slog.LevelWarn
				if code == connect.CodeInternal {
					level = slog.LevelError
				}
			}
			logger.Log(ctx, level, "rpc",
				slog.String("procedure", req.Spec().Procedure),
				slog.Duration("duration", time.Since(start)),
				slog.String("code", code.String()),
			)
			return resp, err
		}
	}
}

func AuthInterceptor(deps webhandler.Deps) connect.UnaryInterceptorFunc {
	public := map[string]bool{
		"/ggbc.v1.AuthService/Login":           true,
		"/ggbc.v1.AuthService/ForgotPassword":  true,
		"/ggbc.v1.AuthService/ResetPassword":   true,
		"/ggbc.v1.AuthService/Refresh":         true,
	}
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if public[req.Spec().Procedure] {
				return next(ctx, req)
			}
			token := req.Header().Get("Authorization")
			if len(token) > 7 && token[:7] == "Bearer " {
				token = token[7:]
			}
			if token == "" {
				return nil, connect.NewError(connect.CodeUnauthenticated, errs.ErrUnauthorized)
			}
			claims, err := deps.Auth.ParseAccess(ctx, token)
			if err != nil {
				return nil, connect.NewError(connect.CodeUnauthenticated, err)
			}
			ctx = context.WithValue(ctx, claimsKey, claims)
			return next(ctx, req)
		}
	}
}

func ClaimsFromContext(ctx context.Context) (*port.TokenClaims, bool) {
	v := ctx.Value(claimsKey)
	if v == nil {
		return nil, false
	}
	c, ok := v.(*port.TokenClaims)
	return c, ok
}

func RequirePermission(ctx context.Context, deps webhandler.Deps, perm enums.Permission) error {
	claims, ok := ClaimsFromContext(ctx)
	if !ok || claims == nil {
		return connect.NewError(connect.CodeUnauthenticated, errs.ErrUnauthorized)
	}
	if claims.UserType.IsSuperuser() {
		return nil
	}
	okPerm, err := deps.Perms.HasPermission(ctx, claims.UserID, perm)
	if err != nil || !okPerm {
		return connect.NewError(connect.CodePermissionDenied, errs.ErrForbidden)
	}
	return nil
}
