package service

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/database"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/utils"
)

type CalendarEventInput struct {
	Title       string
	Description string
	Location    string
	StartsAt    time.Time
	EndsAt      time.Time
	AllDay      bool
	Status      enums.PublishStatus
}

type CalendarEventService struct {
	cfg   config.Config
	dbRO  database.IService
	dbRW  database.IService
	audit port.AuditLogger
}

func NewCalendarEventService(cfg config.Config, dbRO, dbRW database.IService, audit port.AuditLogger) *CalendarEventService {
	return &CalendarEventService{cfg: cfg, dbRO: dbRO, dbRW: dbRW, audit: audit}
}

func (s *CalendarEventService) List(ctx context.Context) ([]db.TblCalendarEvent, error) {
	return s.dbRO.Queries().ListCalendarEvents(ctx)
}

func (s *CalendarEventService) CountUpcoming(ctx context.Context, from, to time.Time) (int64, error) {
	return s.dbRO.Queries().CountUpcomingCalendarEvents(ctx, db.CountUpcomingCalendarEventsParams{
		StartsAt:   from.UTC(),
		StartsAt_2: to.UTC(),
	})
}

func (s *CalendarEventService) Get(ctx context.Context, id string) (db.TblCalendarEvent, error) {
	row, err := s.dbRO.Queries().GetCalendarEventByID(ctx, id)
	if err != nil {
		return db.TblCalendarEvent{}, errs.ErrNotFound
	}
	return row, nil
}

func (s *CalendarEventService) ListPublishedInRange(ctx context.Context, rangeStart, rangeEnd time.Time) ([]db.TblCalendarEvent, error) {
	return s.dbRO.Queries().ListPublishedCalendarEventsInRange(ctx, db.ListPublishedCalendarEventsInRangeParams{
		StartsAt: rangeEnd,
		EndsAt:   rangeStart,
	})
}

func (s *CalendarEventService) Create(ctx context.Context, actorID string, in CalendarEventInput, ip string) (db.TblCalendarEvent, error) {
	if err := validateCalendarEventInput(in); err != nil {
		return db.TblCalendarEvent{}, err
	}
	id, err := utils.NewUUIDv7()
	if err != nil {
		return db.TblCalendarEvent{}, err
	}
	row, err := s.dbRW.Queries().CreateCalendarEvent(ctx, calendarEventCreateParams(id, actorID, in))
	if err != nil {
		return db.TblCalendarEvent{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_CALENDAR_EVENT, Activity: enums.AUDIT_ACTIVITY_CREATE,
		IPAddress: ip, RecordRef: id,
	})
	return row, nil
}

func (s *CalendarEventService) Update(ctx context.Context, actorID, id string, in CalendarEventInput, ip string) (db.TblCalendarEvent, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return db.TblCalendarEvent{}, err
	}
	if err := validateCalendarEventInput(in); err != nil {
		return db.TblCalendarEvent{}, err
	}
	row, err := s.dbRW.Queries().UpdateCalendarEvent(ctx, calendarEventUpdateParams(id, in))
	if err != nil {
		return db.TblCalendarEvent{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_CALENDAR_EVENT, Activity: enums.AUDIT_ACTIVITY_UPDATE,
		IPAddress: ip, RecordRef: id,
	})
	return row, nil
}

func (s *CalendarEventService) Delete(ctx context.Context, actorID, id, ip string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	if err := s.dbRW.Queries().DeleteCalendarEvent(ctx, id); err != nil {
		return err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_CALENDAR_EVENT, Activity: enums.AUDIT_ACTIVITY_DELETE,
		IPAddress: ip, RecordRef: id,
	})
	return nil
}

// ParseCalendarEventFormTimes interprets admin form values in the church default timezone.
func (s *CalendarEventService) ParseCalendarEventFormTimes(allDay bool, startDate, startTime, endDate, endTime string) (start, end time.Time, err error) {
	loc, err := time.LoadLocation(s.cfg.DefaultTimezone)
	if err != nil {
		loc = time.UTC
	}
	startDate = strings.TrimSpace(startDate)
	endDate = strings.TrimSpace(endDate)
	if allDay {
		if startDate == "" || endDate == "" {
			return time.Time{}, time.Time{}, fmt.Errorf("%w: start and end dates are required", errs.ErrInvalidInput)
		}
		start, err = time.ParseInLocation("2006-01-02", startDate, loc)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("%w: invalid start date", errs.ErrInvalidInput)
		}
		endDay, err := time.ParseInLocation("2006-01-02", endDate, loc)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("%w: invalid end date", errs.ErrInvalidInput)
		}
		// Exclusive end for all-day: end of endDate + 1 day in local TZ, stored as UTC.
		end = endDay.AddDate(0, 0, 1)
		return start.UTC(), end.UTC(), nil
	}
	startRaw := strings.TrimSpace(startDate + "T" + strings.TrimSpace(startTime))
	endRaw := strings.TrimSpace(endDate + "T" + strings.TrimSpace(endTime))
	if startRaw == "T" || endRaw == "T" {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: start and end date/time are required", errs.ErrInvalidInput)
	}
	start, err = time.ParseInLocation("2006-01-02T15:04", startRaw, loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: invalid start date/time", errs.ErrInvalidInput)
	}
	end, err = time.ParseInLocation("2006-01-02T15:04", endRaw, loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: invalid end date/time", errs.ErrInvalidInput)
	}
	return start.UTC(), end.UTC(), nil
}

func validateCalendarEventInput(in CalendarEventInput) error {
	if strings.TrimSpace(in.Title) == "" {
		return fmt.Errorf("%w: title is required", errs.ErrInvalidInput)
	}
	if !in.Status.IsValid() {
		return fmt.Errorf("%w: invalid status", errs.ErrInvalidInput)
	}
	if !in.EndsAt.After(in.StartsAt) {
		return fmt.Errorf("%w: end must be after start", errs.ErrInvalidInput)
	}
	return nil
}

func calendarEventCreateParams(id, actorID string, in CalendarEventInput) db.CreateCalendarEventParams {
	allDay := int64(0)
	if in.AllDay {
		allDay = 1
	}
	return db.CreateCalendarEventParams{
		ID:          id,
		Title:       strings.TrimSpace(in.Title),
		Description: in.Description,
		Location:    strings.TrimSpace(in.Location),
		StartsAt:    in.StartsAt,
		EndsAt:      in.EndsAt,
		AllDay:      allDay,
		Status:      in.Status.String(),
		CreatedBy:   sql.NullString{String: actorID, Valid: actorID != ""},
	}
}

func calendarEventUpdateParams(id string, in CalendarEventInput) db.UpdateCalendarEventParams {
	allDay := int64(0)
	if in.AllDay {
		allDay = 1
	}
	return db.UpdateCalendarEventParams{
		Title:       strings.TrimSpace(in.Title),
		Description: in.Description,
		Location:    strings.TrimSpace(in.Location),
		StartsAt:    in.StartsAt,
		EndsAt:      in.EndsAt,
		AllDay:      allDay,
		Status:      in.Status.String(),
		ID:          id,
	}
}