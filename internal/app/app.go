package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pressly/goose/v3"

	pasetoauth "github.com/flamendless/ggbc/internal/adapter/auth"
	"github.com/flamendless/ggbc/internal/adapter/clock"
	"github.com/flamendless/ggbc/internal/adapter/storage"
	"github.com/flamendless/ggbc/internal/auth"
	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/database"
	"github.com/flamendless/ggbc/internal/server"
	"github.com/flamendless/ggbc/internal/service"
	webhandler "github.com/flamendless/ggbc/internal/web/handler"
)

type App struct {
	cfg    config.Config
	logger *slog.Logger
	dbRO   database.IService
	dbRW   database.IService
	deps   webhandler.Deps
}

func New(cfg config.Config) (*App, error) {
	logger := newLogger(cfg)
	slog.SetDefault(logger)

	dbRO, err := database.New(cfg.DB(), database.DBModeRO)
	if err != nil {
		return nil, err
	}
	dbRW, err := database.New(cfg.DB(), database.DBModeRW)
	if err != nil {
		_ = dbRO.Close()
		return nil, err
	}

	hasher := auth.NewArgon2idHasher(cfg.Argon2)
	tokens, err := pasetoauth.NewTokenIssuer(cfg.Paseto)
	if err != nil {
		_ = dbRO.Close()
		_ = dbRW.Close()
		return nil, err
	}
	store, err := storage.NewLocal(cfg.Store)
	if err != nil {
		_ = dbRO.Close()
		_ = dbRW.Close()
		return nil, err
	}
	clk := clock.NewSystem()
	audit := service.NewAuditLogger(dbRW)
	perms := service.NewPermissionService(dbRO)
	authSvc := service.NewAuthService(cfg, dbRO, dbRW, hasher, tokens, audit, clk)
	lessons := service.NewLessonService(cfg, dbRO, dbRW, store, audit)
	anonUpload := service.NewAnonUploadService(lessons, dbRW, audit)
	content := service.NewContentService(dbRO, dbRW, audit)
	siteSettings := service.NewSiteSettingsService(cfg, dbRO, dbRW, audit)
	schedules := service.NewScheduleService(dbRO, dbRW, audit)
	ministries := service.NewMinistryService(cfg, dbRO, dbRW, audit)
	showcase := service.NewShowcaseService(cfg, dbRO, dbRW, audit)
	calendarEvents := service.NewCalendarEventService(cfg, dbRO, dbRW, audit)
	auditSvc := service.NewAuditService(dbRO)
	media := service.NewMediaService(dbRO)

	return &App{
		cfg: cfg, logger: logger, dbRO: dbRO, dbRW: dbRW,
		deps: webhandler.Deps{
			Logger: logger, Cfg: cfg, Auth: authSvc, Lessons: lessons, Content: content,
			SiteSettings: siteSettings, Schedules: schedules, Ministries: ministries, Showcase: showcase,
			CalendarEvents: calendarEvents,
			Audit: auditSvc, Media: media, AnonUpload: anonUpload, Perms: perms, Tokens: tokens,
		},
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	if err := Migrate(a.cfg.DBPath); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	mux, routes := server.NewMux(a.cfg, a.deps)
	logStartup(a.logger, a.cfg, routes)

	srv := &http.Server{Addr: a.cfg.Addr, Handler: mux}
	errCh := make(chan error, 1)
	go func() {
		if isDevLog(a.cfg) {
			printDevListening(a.cfg)
		} else {
			a.logger.Info("server listening", slog.String("addr", a.cfg.Addr))
		}
		errCh <- srv.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return err
		}
	case <-sigCh:
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	return a.Close()
}

func (a *App) Close() error {
	var err error
	if a.dbRO != nil {
		err = a.dbRO.Close()
	}
	if a.dbRW != nil {
		if e := a.dbRW.Close(); e != nil && err == nil {
			err = e
		}
	}
	return err
}

func Migrate(dbPath string) error {
	if err := goose.SetDialect("sqlite3"); err != nil {
		return err
	}
	db, err := database.OpenForMigrate(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	return goose.Up(db, "db/migrations")
}
