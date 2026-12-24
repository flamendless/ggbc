package web

import (
	"net/http"

	"github.com/flamendless/ggbc/internal/constants"
	webhandler "github.com/flamendless/ggbc/internal/web/handler"
)

func Register(mux *http.ServeMux, deps webhandler.Deps) []string {
	pages := webhandler.NewPages(deps)
	routes := []string{}

	reg := func(method, path string, h http.HandlerFunc) {
		mux.HandleFunc(method+" "+path, h)
		routes = append(routes, method+" "+path)
	}

	reg(http.MethodGet, "/{$}", pages.Home)
	reg(http.MethodGet, constants.RouteLessons, pages.LessonsPublic)
	reg(http.MethodGet, constants.RouteCalendar, pages.CalendarPublic)
	reg(http.MethodGet, "/lessons/{id}", pages.LessonDetail)
	reg(http.MethodGet, "/downloads/{id}", pages.Download)
	reg(http.MethodGet, "/downloads/{id}/file", pages.LessonFile)

	reg(http.MethodGet, constants.RouteAdminLogin, pages.AdminLogin)
	reg(http.MethodPost, constants.RouteAdminLogin, pages.AdminLoginPost)
	reg(http.MethodGet, constants.RouteAdminLogout, pages.AdminLogout)
	reg(http.MethodGet, constants.RouteAdmin, pages.AdminDashboard)
	reg(http.MethodGet, constants.RouteAdminLessons, pages.AdminLessons)
	reg(http.MethodGet, constants.RouteAdminLessons+"/new", pages.AdminLessonNew)
	reg(http.MethodPost, constants.RouteAdminLessons+"/new", pages.AdminLessonCreate)
	reg(http.MethodPost, constants.RouteAdminLessons+"/{id}/status", pages.AdminLessonSetStatus)
	reg(http.MethodGet, constants.RouteAdminContent, pages.AdminContent)
	reg(http.MethodPost, constants.RouteAdminContent+"/save", pages.AdminContentSave)
	reg(http.MethodPost, constants.RouteAdminContent+"/publish", pages.AdminContentPublish)
	reg(http.MethodGet, constants.RouteAdminSettings, pages.AdminSiteSettings)
	reg(http.MethodPost, constants.RouteAdminSettings, pages.AdminSiteSettingsUpdate)
	reg(http.MethodGet, constants.RouteAdminSchedules, pages.AdminSchedules)
	reg(http.MethodGet, constants.RouteAdminSchedules+"/new", pages.AdminScheduleNew)
	reg(http.MethodPost, constants.RouteAdminSchedules+"/new", pages.AdminScheduleCreate)
	reg(http.MethodGet, constants.RouteAdminSchedules+"/{id}/edit", pages.AdminScheduleEdit)
	reg(http.MethodPost, constants.RouteAdminSchedules+"/{id}/edit", pages.AdminScheduleUpdate)
	reg(http.MethodPost, constants.RouteAdminSchedules+"/{id}/delete", pages.AdminScheduleDelete)
	reg(http.MethodGet, constants.RouteAdminCalendarEvents, pages.AdminCalendarEvents)
	reg(http.MethodGet, constants.RouteAdminCalendarEvents+"/new", pages.AdminCalendarEventNew)
	reg(http.MethodPost, constants.RouteAdminCalendarEvents+"/new", pages.AdminCalendarEventCreate)
	reg(http.MethodGet, constants.RouteAdminCalendarEvents+"/{id}/edit", pages.AdminCalendarEventEdit)
	reg(http.MethodPost, constants.RouteAdminCalendarEvents+"/{id}/edit", pages.AdminCalendarEventUpdate)
	reg(http.MethodPost, constants.RouteAdminCalendarEvents+"/{id}/delete", pages.AdminCalendarEventDelete)
	reg(http.MethodPost, constants.RouteAdminCalendarEvents+"/import/preview", pages.AdminCalendarICSPreview)
	reg(http.MethodPost, constants.RouteAdminCalendarEvents+"/import", pages.AdminCalendarICSImport)
	reg(http.MethodGet, constants.RouteAdminMinistries, pages.AdminMinistries)
	reg(http.MethodGet, constants.RouteAdminMinistries+"/new", pages.AdminMinistryNew)
	reg(http.MethodPost, constants.RouteAdminMinistries+"/new", pages.AdminMinistryCreate)
	reg(http.MethodGet, constants.RouteAdminMinistries+"/{id}/edit", pages.AdminMinistryEdit)
	reg(http.MethodPost, constants.RouteAdminMinistries+"/{id}/edit", pages.AdminMinistryUpdate)
	reg(http.MethodPost, constants.RouteAdminMinistries+"/{id}/delete", pages.AdminMinistryDelete)
	reg(http.MethodPost, constants.RouteAdminMinistries+"/{id}/images/{imageID}/delete", pages.AdminMinistryImageDelete)
	reg(http.MethodGet, constants.RouteAdminShowcase, pages.AdminShowcase)
	reg(http.MethodGet, constants.RouteAdminShowcase+"/new", pages.AdminShowcaseNew)
	reg(http.MethodPost, constants.RouteAdminShowcase+"/new", pages.AdminShowcaseCreate)
	reg(http.MethodGet, constants.RouteAdminShowcase+"/{id}/edit", pages.AdminShowcaseEdit)
	reg(http.MethodPost, constants.RouteAdminShowcase+"/{id}/edit", pages.AdminShowcaseUpdate)
	reg(http.MethodPost, constants.RouteAdminShowcase+"/{id}/delete", pages.AdminShowcaseDelete)
	reg(http.MethodGet, constants.RouteAdminUsers, pages.AdminUsers)
	reg(http.MethodPost, constants.RouteAdminUsers+"/invite", pages.AdminUserInvite)
	reg(http.MethodGet, constants.RouteAdminAcceptInvite, pages.AdminAcceptInvite)
	reg(http.MethodPost, constants.RouteAdminAcceptInvite, pages.AdminAcceptInvitePost)
	reg(http.MethodGet, constants.RouteAdminAudit, pages.AdminAudit)
	reg(http.MethodGet, constants.RouteAdminDownloads, pages.AdminDownloads)

	reg(http.MethodGet, constants.RouteAnonUpload, pages.AnonUpload)
	reg(http.MethodPost, constants.RouteAnonUpload, pages.AnonUpload)

	return routes
}
