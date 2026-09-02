package service

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/flamendless/ggbc/internal/database"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/utils"
)

var timeHHMM = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

type ScheduleInput struct {
	Name      string
	StartTime string
	EndTime   string
	SortOrder int32
	Days      []enums.DayOfWeek
}

type ScheduleWithDays struct {
	Schedule db.TblSchedule
	Days     []enums.DayOfWeek
}

type ScheduleService struct {
	dbRO  database.IService
	dbRW  database.IService
	audit port.AuditLogger
}

func NewScheduleService(dbRO, dbRW database.IService, audit port.AuditLogger) *ScheduleService {
	return &ScheduleService{dbRO: dbRO, dbRW: dbRW, audit: audit}
}

func (s *ScheduleService) List(ctx context.Context) ([]ScheduleWithDays, error) {
	rows, err := s.dbRO.Queries().ListSchedules(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ScheduleWithDays, 0, len(rows))
	for _, row := range rows {
		days, err := s.scheduleDays(ctx, row.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, ScheduleWithDays{Schedule: row, Days: days})
	}
	return out, nil
}

func (s *ScheduleService) Get(ctx context.Context, id string) (ScheduleWithDays, error) {
	row, err := s.dbRO.Queries().GetScheduleByID(ctx, id)
	if err != nil {
		return ScheduleWithDays{}, errs.ErrNotFound
	}
	days, err := s.scheduleDays(ctx, id)
	if err != nil {
		return ScheduleWithDays{}, err
	}
	return ScheduleWithDays{Schedule: row, Days: days}, nil
}

func (s *ScheduleService) Create(ctx context.Context, actorID string, in ScheduleInput, ip string) (ScheduleWithDays, error) {
	if err := validateScheduleInput(in); err != nil {
		return ScheduleWithDays{}, err
	}
	id, err := utils.NewUUIDv7()
	if err != nil {
		return ScheduleWithDays{}, err
	}
	row, err := s.dbRW.Queries().CreateSchedule(ctx, db.CreateScheduleParams{
		ID: id, Name: strings.TrimSpace(in.Name), StartTime: in.StartTime, EndTime: in.EndTime, SortOrder: int64(in.SortOrder),
	})
	if err != nil {
		return ScheduleWithDays{}, err
	}
	if err := s.replaceDays(ctx, id, in.Days); err != nil {
		return ScheduleWithDays{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_SCHEDULE, Activity: enums.AUDIT_ACTIVITY_CREATE,
		IPAddress: ip, RecordRef: id,
	})
	return ScheduleWithDays{Schedule: row, Days: in.Days}, nil
}

func (s *ScheduleService) Update(ctx context.Context, actorID, id string, in ScheduleInput, ip string) (ScheduleWithDays, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return ScheduleWithDays{}, err
	}
	if err := validateScheduleInput(in); err != nil {
		return ScheduleWithDays{}, err
	}
	row, err := s.dbRW.Queries().UpdateSchedule(ctx, db.UpdateScheduleParams{
		Name: strings.TrimSpace(in.Name), StartTime: in.StartTime, EndTime: in.EndTime, SortOrder: int64(in.SortOrder), ID: id,
	})
	if err != nil {
		return ScheduleWithDays{}, err
	}
	if err := s.replaceDays(ctx, id, in.Days); err != nil {
		return ScheduleWithDays{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_SCHEDULE, Activity: enums.AUDIT_ACTIVITY_UPDATE,
		IPAddress: ip, RecordRef: id,
	})
	return ScheduleWithDays{Schedule: row, Days: in.Days}, nil
}

func (s *ScheduleService) Delete(ctx context.Context, actorID, id, ip string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	if err := s.dbRW.Queries().DeleteSchedule(ctx, id); err != nil {
		return err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_SCHEDULE, Activity: enums.AUDIT_ACTIVITY_DELETE,
		IPAddress: ip, RecordRef: id,
	})
	return nil
}

func (s *ScheduleService) scheduleDays(ctx context.Context, scheduleID string) ([]enums.DayOfWeek, error) {
	rows, err := s.dbRO.Queries().ListScheduleDays(ctx, scheduleID)
	if err != nil {
		return nil, err
	}
	days := make([]enums.DayOfWeek, 0, len(rows))
	for _, row := range rows {
		d := enums.ParseDayOfWeekToEnum(row.DayOfWeek)
		if d.IsValid() {
			days = append(days, d)
		}
	}
	sort.Slice(days, func(i, j int) bool { return days[i] < days[j] })
	return days, nil
}

func (s *ScheduleService) replaceDays(ctx context.Context, scheduleID string, days []enums.DayOfWeek) error {
	if err := s.dbRW.Queries().DeleteScheduleDays(ctx, scheduleID); err != nil {
		return err
	}
	for _, day := range days {
		if err := s.dbRW.Queries().CreateScheduleDay(ctx, db.CreateScheduleDayParams{
			ScheduleID: scheduleID, DayOfWeek: day.String(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func validateScheduleInput(in ScheduleInput) error {
	if strings.TrimSpace(in.Name) == "" {
		return fmt.Errorf("%w: schedule name is required", errs.ErrInvalidInput)
	}
	if len(in.Days) == 0 {
		return fmt.Errorf("%w: at least one day is required", errs.ErrInvalidInput)
	}
	seen := make(map[enums.DayOfWeek]struct{}, len(in.Days))
	for _, day := range in.Days {
		if !day.IsValid() {
			return fmt.Errorf("%w: invalid day of week", errs.ErrInvalidInput)
		}
		if _, ok := seen[day]; ok {
			return fmt.Errorf("%w: duplicate day of week", errs.ErrInvalidInput)
		}
		seen[day] = struct{}{}
	}
	if !timeHHMM.MatchString(in.StartTime) || !timeHHMM.MatchString(in.EndTime) {
		return fmt.Errorf("%w: times must be HH:MM (24-hour)", errs.ErrInvalidInput)
	}
	if !endTimeAfterStart(in.StartTime, in.EndTime) {
		return fmt.Errorf("%w: end time must be after start time", errs.ErrInvalidInput)
	}
	return nil
}

func endTimeAfterStart(start, end string) bool {
	st, err1 := time.Parse("15:04", start)
	en, err2 := time.Parse("15:04", end)
	if err1 != nil || err2 != nil {
		return false
	}
	return en.After(st)
}
