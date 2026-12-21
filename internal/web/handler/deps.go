package handler

import (
	"log/slog"

	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/service"
)

type Deps struct {
	Logger       *slog.Logger
	Cfg          config.Config
	Auth         *service.AuthService
	Lessons      *service.LessonService
	Content      *service.ContentService
	SiteSettings *service.SiteSettingsService
	Schedules    *service.ScheduleService
	Ministries   *service.MinistryService
	Showcase       *service.ShowcaseService
	CalendarEvents *service.CalendarEventService
	Audit        *service.AuditService
	Media        *service.MediaService
	AnonUpload   *service.AnonUploadService
	Perms        port.PermissionChecker
	Tokens       port.TokenIssuer
}
