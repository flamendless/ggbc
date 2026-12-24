package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/service"
	"github.com/flamendless/ggbc/internal/utils"
	"github.com/flamendless/ggbc/internal/web/flash"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) calendarEventItems(ctx context.Context) []pages.CalendarEventItem {
	rows, _ := p.deps.CalendarEvents.List(ctx)
	tz := p.deps.Cfg.DefaultTimezone
	items := make([]pages.CalendarEventItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, calendarEventListItem(row, tz))
	}
	return items
}

func (p *Pages) AdminCalendarEvents(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	rows, err := p.deps.CalendarEvents.List(r.Context())
	if err != nil {
		flash.SetError(w, "Calendar events are unavailable right now.")
		http.Redirect(w, r, constants.RouteAdmin, http.StatusSeeOther)
		return
	}
	_ = rows
	items := p.calendarEventItems(r.Context())
	panel := pages.CalendarImportPanel{CanImport: true}
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	csrfName, csrfToken := csrfToken(r)
	_ = pages.AdminCalendarEvents(items, panel, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminCalendarEventNew(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminCalendarEventForm(pages.CalendarEventFormData{Status: "DRAFT"}, "", p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminCalendarEventCreate(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		p.renderCalendarEventForm(w, r, claims, "Invalid form submission.", calendarEventFormData(r), "")
		return
	}
	data := calendarEventFormData(r)
	in, err := p.calendarEventInputFromForm(data)
	if err != nil {
		p.renderCalendarEventForm(w, r, claims, err.Error(), data, "")
		return
	}
	_, err = p.deps.CalendarEvents.Create(r.Context(), claims.UserID, in, p.clientIP(r))
	if err != nil {
		p.renderCalendarEventForm(w, r, claims, err.Error(), data, "")
		return
	}
	flash.SetSuccess(w, "Calendar event created successfully.")
	http.Redirect(w, r, constants.RouteAdminCalendarEvents, http.StatusSeeOther)
}

func (p *Pages) AdminCalendarEventEdit(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	row, err := p.deps.CalendarEvents.Get(r.Context(), id)
	if err != nil {
		flash.SetError(w, "Event not found.")
		http.Redirect(w, r, constants.RouteAdminCalendarEvents, http.StatusSeeOther)
		return
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	data := calendarEventFormFromRow(row, p.deps.Cfg.DefaultTimezone)
	_ = pages.AdminCalendarEventForm(data, id, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminCalendarEventUpdate(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := r.ParseForm(); err != nil {
		p.renderCalendarEventForm(w, r, claims, "Invalid form submission.", calendarEventFormData(r), id)
		return
	}
	data := calendarEventFormData(r)
	in, err := p.calendarEventInputFromForm(data)
	if err != nil {
		p.renderCalendarEventForm(w, r, claims, err.Error(), data, id)
		return
	}
	_, err = p.deps.CalendarEvents.Update(r.Context(), claims.UserID, id, in, p.clientIP(r))
	if err != nil {
		p.renderCalendarEventForm(w, r, claims, err.Error(), data, id)
		return
	}
	flash.SetSuccess(w, "Calendar event updated successfully.")
	http.Redirect(w, r, constants.RouteAdminCalendarEvents, http.StatusSeeOther)
}

func (p *Pages) AdminCalendarEventDelete(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := p.deps.CalendarEvents.Delete(r.Context(), claims.UserID, id, p.clientIP(r)); err != nil {
		flash.SetError(w, "Could not delete event.")
	} else {
		flash.SetSuccess(w, "Event deleted.")
	}
	http.Redirect(w, r, constants.RouteAdminCalendarEvents, http.StatusSeeOther)
}

func (p *Pages) renderCalendarEventForm(w http.ResponseWriter, r *http.Request, claims *port.TokenClaims, errMsg string, data pages.CalendarEventFormData, id string) {
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, errMsg, "")
	_ = pages.AdminCalendarEventForm(data, id, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) calendarEventInputFromForm(data pages.CalendarEventFormData) (service.CalendarEventInput, error) {
	status := enums.ParsePublishStatusToEnum(data.Status)
	start, end, err := p.deps.CalendarEvents.ParseCalendarEventFormTimes(
		data.AllDay, data.StartDate, data.StartTime, data.EndDate, data.EndTime,
	)
	if err != nil {
		return service.CalendarEventInput{}, err
	}
	return service.CalendarEventInput{
		Title:       data.Title,
		Description: data.Description,
		Location:    data.Location,
		StartsAt:    start,
		EndsAt:      end,
		AllDay:      data.AllDay,
		Status:      status,
	}, nil
}

func calendarEventFormData(r *http.Request) pages.CalendarEventFormData {
	return pages.CalendarEventFormData{
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		Location:    r.FormValue("location"),
		StartDate:   r.FormValue("start_date"),
		StartTime:   r.FormValue("start_time"),
		EndDate:     r.FormValue("end_date"),
		EndTime:     r.FormValue("end_time"),
		AllDay:      r.FormValue("all_day") == "on" || r.FormValue("all_day") == "1",
		Status:      r.FormValue("status"),
	}
}

func calendarEventFormFromRow(row db.TblCalendarEvent, tz string) pages.CalendarEventFormData {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	start := row.StartsAt.In(loc)
	data := pages.CalendarEventFormData{
		Title:       row.Title,
		Description: row.Description,
		Location:    row.Location,
		AllDay:      row.AllDay != 0,
		Status:      row.Status,
	}
	if row.AllDay != 0 {
		endInclusive := row.EndsAt.In(loc).AddDate(0, 0, -1)
		data.StartDate = start.Format("2006-01-02")
		data.EndDate = endInclusive.Format("2006-01-02")
	} else {
		end := row.EndsAt.In(loc)
		data.StartDate = start.Format("2006-01-02")
		data.StartTime = start.Format("15:04")
		data.EndDate = end.Format("2006-01-02")
		data.EndTime = end.Format("15:04")
	}
	return data
}

func calendarEventListItem(row db.TblCalendarEvent, tz string) pages.CalendarEventItem {
	when := formatCalendarEventWhen(row, tz)
	return pages.CalendarEventItem{
		ID:     row.ID,
		Title:  row.Title,
		When:   when,
		Status: row.Status,
	}
}

func formatCalendarEventWhen(row db.TblCalendarEvent, tz string) string {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	start := row.StartsAt.In(loc)
	if row.AllDay != 0 {
		endInclusive := row.EndsAt.In(loc).AddDate(0, 0, -1)
		if start.Format("2006-01-02") == endInclusive.Format("2006-01-02") {
			return start.Format("Jan 2, 2006") + " (all day)"
		}
		return start.Format("Jan 2, 2006") + " – " + endInclusive.Format("Jan 2, 2006") + " (all day)"
	}
	end := row.EndsAt.In(loc)
	if start.Format("2006-01-02") == end.Format("2006-01-02") {
		return start.Format("Jan 2, 2006") + ", " + start.Format("3:04 PM") + " – " + end.Format("3:04 PM")
	}
	return utils.FormatTimeDisplay(row.StartsAt, tz) + " – " + utils.FormatTimeDisplay(row.EndsAt, tz)
}