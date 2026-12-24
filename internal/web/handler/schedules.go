package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/service"
	"github.com/flamendless/ggbc/internal/web/flash"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) AdminSchedules(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	rows, err := p.deps.Schedules.List(r.Context())
	if err != nil {
		flash.SetError(w, "Schedules are unavailable right now.")
		http.Redirect(w, r, constants.RouteAdmin, http.StatusSeeOther)
		return
	}
	items := make([]pages.ScheduleItem, 0, len(rows))
	for _, row := range rows {
		labels := make([]string, 0, len(row.Days))
		for _, d := range row.Days {
			labels = append(labels, d.ShortLabel())
		}
		items = append(items, pages.ScheduleItem{
			ID:        row.Schedule.ID,
			Name:      row.Schedule.Name,
			Days:      strings.Join(labels, ", "),
			StartTime: row.Schedule.StartTime,
			EndTime:   row.Schedule.EndTime,
			SortOrder: int(row.Schedule.SortOrder),
		})
	}
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	csrfName, csrfToken := csrfToken(r)
	_ = pages.AdminSchedules(items, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminScheduleNew(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminScheduleForm(pages.ScheduleFormData{}, "", p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminScheduleCreate(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		p.renderScheduleForm(w, r, claims, "Invalid form submission.", scheduleFormData(r), "")
		return
	}
	data := scheduleFormData(r)
	_, err := p.deps.Schedules.Create(r.Context(), claims.UserID, scheduleInputFromForm(data), p.clientIP(r))
	if err != nil {
		p.renderScheduleForm(w, r, claims, err.Error(), data, "")
		return
	}
	flash.SetSuccess(w, "Schedule created successfully.")
	http.Redirect(w, r, constants.RouteAdminSchedules, http.StatusSeeOther)
}

func (p *Pages) AdminScheduleEdit(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	row, err := p.deps.Schedules.Get(r.Context(), id)
	if err != nil {
		flash.SetError(w, "Schedule not found.")
		http.Redirect(w, r, constants.RouteAdminSchedules, http.StatusSeeOther)
		return
	}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	data := scheduleFormFromRow(row)
	_ = pages.AdminScheduleForm(data, id, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) AdminScheduleUpdate(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := r.ParseForm(); err != nil {
		p.renderScheduleForm(w, r, claims, "Invalid form submission.", scheduleFormData(r), id)
		return
	}
	data := scheduleFormData(r)
	_, err := p.deps.Schedules.Update(r.Context(), claims.UserID, id, scheduleInputFromForm(data), p.clientIP(r))
	if err != nil {
		p.renderScheduleForm(w, r, claims, err.Error(), data, id)
		return
	}
	flash.SetSuccess(w, "Schedule updated successfully.")
	http.Redirect(w, r, constants.RouteAdminSchedules, http.StatusSeeOther)
}

func (p *Pages) AdminScheduleDelete(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := p.deps.Schedules.Delete(r.Context(), claims.UserID, id, p.clientIP(r)); err != nil {
		flash.SetError(w, "Could not delete schedule.")
	} else {
		flash.SetSuccess(w, "Schedule deleted.")
	}
	http.Redirect(w, r, constants.RouteAdminSchedules, http.StatusSeeOther)
}

func (p *Pages) renderScheduleForm(w http.ResponseWriter, r *http.Request, claims *port.TokenClaims, errMsg string, data pages.ScheduleFormData, id string) {
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, errMsg, "")
	_ = pages.AdminScheduleForm(data, id, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func scheduleFormData(r *http.Request) pages.ScheduleFormData {
	days := make(map[string]bool)
	for _, day := range r.Form["days"] {
		days[strings.ToUpper(day)] = true
	}
	sortOrder, _ := strconv.Atoi(r.FormValue("sort_order"))
	return pages.ScheduleFormData{
		Name:      r.FormValue("name"),
		StartTime: r.FormValue("start_time"),
		EndTime:   r.FormValue("end_time"),
		SortOrder: sortOrder,
		Days:      days,
	}
}

func scheduleFormFromRow(row service.ScheduleWithDays) pages.ScheduleFormData {
	days := make(map[string]bool, len(row.Days))
	for _, d := range row.Days {
		days[d.String()] = true
	}
	return pages.ScheduleFormData{
		Name:      row.Schedule.Name,
		StartTime: row.Schedule.StartTime,
		EndTime:   row.Schedule.EndTime,
		SortOrder: int(row.Schedule.SortOrder),
		Days:      days,
	}
}

func scheduleInputFromForm(data pages.ScheduleFormData) service.ScheduleInput {
	days := make([]enums.DayOfWeek, 0, len(enums.AllDaysOfWeek))
	for _, d := range enums.AllDaysOfWeek {
		if data.Days[d.String()] {
			days = append(days, d)
		}
	}
	return service.ScheduleInput{
		Name:      data.Name,
		StartTime: data.StartTime,
		EndTime:   data.EndTime,
		SortOrder: int32(data.SortOrder),
		Days:      days,
	}
}
