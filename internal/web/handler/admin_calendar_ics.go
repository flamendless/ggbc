package handler

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/flamendless/ggbc/internal/constants"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/ics"
	"github.com/flamendless/ggbc/internal/service"
	"github.com/flamendless/ggbc/internal/utils"
	"github.com/flamendless/ggbc/internal/web/flash"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) AdminCalendarICSPreview(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		flash.SetError(w, "Could not read upload.")
		http.Redirect(w, r, constants.RouteAdminCalendarEvents, http.StatusSeeOther)
		return
	}
	reader, err := p.icsReaderFromRequest(r)
	if err != nil {
		flash.SetError(w, err.Error())
		http.Redirect(w, r, constants.RouteAdminCalendarEvents, http.StatusSeeOther)
		return
	}
	events, err := ics.ParseFile(reader)
	if err != nil || len(events) == 0 {
		flash.SetError(w, "No events found in calendar file.")
		http.Redirect(w, r, constants.RouteAdminCalendarEvents, http.StatusSeeOther)
		return
	}
	items := p.calendarEventItems(r.Context())
	panel := pages.CalendarImportPanel{CanImport: true, StagedEvents: mapICSEvents(events, p.deps.Cfg.DefaultTimezone)}
	csrfName, csrfToken := csrfToken(r)
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminCalendarEvents(items, panel, p.adminNavVisible(claims), toastMsg, successMsg, csrfName, csrfToken).Render(r.Context(), w)
}

func (p *Pages) icsReaderFromRequest(r *http.Request) (io.Reader, error) {
	if f, _, err := r.FormFile("ics_file"); err == nil {
		return f, nil
	}
	if url := strings.TrimSpace(r.FormValue("ics_url")); url != "" {
		resp, err := http.Get(url)
		if err != nil || resp.StatusCode >= 400 {
			return nil, err
		}
		return resp.Body, nil
	}
	return nil, errInvalidICS
}

var errInvalidICS = &icsInputError{msg: "Upload an .ics file or provide a feed URL."}

type icsInputError struct{ msg string }

func (e *icsInputError) Error() string { return e.msg }

func mapICSEvents(events []ics.Event, tz string) []pages.CalendarImportRow {
	var preview []pages.CalendarImportRow
	for i, ev := range events {
		preview = append(preview, pages.CalendarImportRow{
			Index:    i,
			Title:    ev.Summary,
			When:     utils.FormatTimeDisplay(ev.Start, tz),
			Status:   "New",
			Selected: true,
			StartISO: ev.Start.UTC().Format(time.RFC3339),
			EndISO:   ev.End.UTC().Format(time.RFC3339),
			Location: ev.Location,
			Body:     ev.Description,
			AllDay:   ev.AllDay,
		})
	}
	return preview
}

func (p *Pages) AdminCalendarICSImport(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_CONTENT_MANAGE)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		flash.SetError(w, "Invalid form submission.")
		http.Redirect(w, r, constants.RouteAdminCalendarEvents, http.StatusSeeOther)
		return
	}
	imported := 0
	for i := 0; i < 200; i++ {
		if r.FormValue("import_"+strconv.Itoa(i)) == "" {
			continue
		}
		title := r.FormValue("title_" + strconv.Itoa(i))
		startStr := r.FormValue("start_" + strconv.Itoa(i))
		endStr := r.FormValue("end_" + strconv.Itoa(i))
		if title == "" || startStr == "" {
			continue
		}
		start, err := time.Parse(time.RFC3339, startStr)
		if err != nil {
			continue
		}
		end, err := time.Parse(time.RFC3339, endStr)
		if err != nil {
			end = start.Add(time.Hour)
		}
		allDay := r.FormValue("allday_"+strconv.Itoa(i)) == "1"
		_, err = p.deps.CalendarEvents.Create(r.Context(), claims.UserID, service.CalendarEventInput{
			Title: title, Description: r.FormValue("body_" + strconv.Itoa(i)),
			Location: r.FormValue("location_" + strconv.Itoa(i)),
			StartsAt: start, EndsAt: end, AllDay: allDay, Status: enums.PUBLISH_STATUS_DRAFT,
		}, p.clientIP(r))
		if err == nil {
			imported++
		}
	}
	if imported > 0 {
		flash.SetSuccess(w, "Imported "+strconv.Itoa(imported)+" events as drafts.")
	} else {
		flash.SetError(w, "No events were imported.")
	}
	http.Redirect(w, r, constants.RouteAdminCalendarEvents, http.StatusSeeOther)
}