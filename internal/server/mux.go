package server

import (
	"log/slog"
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/grpcreflect"
	"connectrpc.com/validate"
	"github.com/gorilla/csrf"

	ggbcv1connect "github.com/flamendless/ggbc/gen/ggbc/v1/ggbcv1connect"
	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/handler"
	web "github.com/flamendless/ggbc/internal/web"
	webhandler "github.com/flamendless/ggbc/internal/web/handler"
)

func NewMux(cfg config.Config, deps webhandler.Deps) (http.Handler, []string) {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	mux := http.NewServeMux()
	routes := []string{"GET /healthz"}
	mux.HandleFunc("GET "+constants.RouteHealthz, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	opts := connect.WithInterceptors(
		validate.NewInterceptor(),
		handler.LoggingInterceptor(logger),
		handler.AuthInterceptor(deps),
	)

	register := func(path string, h http.Handler) {
		mux.Handle(path, h)
		routes = append(routes, "POST "+path)
	}

	path, h := ggbcv1connect.NewAuthServiceHandler(handler.NewAuthHandler(deps), opts)
	register(path, h)
	path, h = ggbcv1connect.NewUserServiceHandler(handler.NewUserHandler(deps), opts)
	register(path, h)
	path, h = ggbcv1connect.NewLessonServiceHandler(handler.NewLessonHandler(deps), opts)
	register(path, h)
	path, h = ggbcv1connect.NewContentServiceHandler(handler.NewContentHandler(deps), opts)
	register(path, h)
	path, h = ggbcv1connect.NewAuditServiceHandler(handler.NewAuditHandler(deps), opts)
	register(path, h)
	path, h = ggbcv1connect.NewMediaServiceHandler(handler.NewMediaHandler(deps), opts)
	register(path, h)

	if !cfg.IsProduction() {
		reflector := grpcreflect.NewStaticReflector(
			ggbcv1connect.AuthServiceName,
			ggbcv1connect.UserServiceName,
			ggbcv1connect.LessonServiceName,
			ggbcv1connect.ContentServiceName,
			ggbcv1connect.AuditServiceName,
			ggbcv1connect.MediaServiceName,
		)
		mux.Handle(grpcreflect.NewHandlerV1(reflector))
	}

	mux.Handle(constants.RouteStatic, http.StripPrefix(constants.RouteStatic, http.FileServer(http.Dir(cfg.StaticDir))))
	routes = append(routes, "GET /static/*")
	routes = append(routes, web.Register(mux, deps)...)

	csrfKey := []byte(cfg.CSRFSecret)
	if len(csrfKey) < 32 {
		csrfKey = []byte(cfg.Paseto.SecretKey)
	}
	csrfProtect := csrf.Protect(csrfKey,
		csrf.Secure(cfg.IsProduction()),
		csrf.Path("/"),
		csrf.ErrorHandler(http.HandlerFunc(csrfFailure)),
	)
	loginRL, anonUploadRL := NewRateLimiters(cfg)

	handler := csrfRequestMiddleware(cfg.IsProduction())(csrfProtect(mux))

	return Chain(
		RecoverMiddleware(logger),
		RequestLogMiddleware(logger),
		SecurityHeadersMiddleware(),
		anonUploadRL.AnonUploadMiddleware(),
		loginRL.LoginMiddleware(),
	)(handler), routes
}
