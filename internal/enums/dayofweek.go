package enums

import "strings"

//go:generate go tool stringer -type=DayOfWeek -trimprefix=DAY_OF_WEEK_

type DayOfWeek int

const (
	DAY_OF_WEEK_UNDEFINED DayOfWeek = iota
	DAY_OF_WEEK_MONDAY
	DAY_OF_WEEK_TUESDAY
	DAY_OF_WEEK_WEDNESDAY
	DAY_OF_WEEK_THURSDAY
	DAY_OF_WEEK_FRIDAY
	DAY_OF_WEEK_SATURDAY
	DAY_OF_WEEK_SUNDAY
)

var AllDaysOfWeek = []DayOfWeek{
	DAY_OF_WEEK_MONDAY,
	DAY_OF_WEEK_TUESDAY,
	DAY_OF_WEEK_WEDNESDAY,
	DAY_OF_WEEK_THURSDAY,
	DAY_OF_WEEK_FRIDAY,
	DAY_OF_WEEK_SATURDAY,
	DAY_OF_WEEK_SUNDAY,
}

func ParseDayOfWeekToEnum(e string) DayOfWeek {
	switch strings.ToUpper(e) {
	case DAY_OF_WEEK_MONDAY.String():
		return DAY_OF_WEEK_MONDAY
	case DAY_OF_WEEK_TUESDAY.String():
		return DAY_OF_WEEK_TUESDAY
	case DAY_OF_WEEK_WEDNESDAY.String():
		return DAY_OF_WEEK_WEDNESDAY
	case DAY_OF_WEEK_THURSDAY.String():
		return DAY_OF_WEEK_THURSDAY
	case DAY_OF_WEEK_FRIDAY.String():
		return DAY_OF_WEEK_FRIDAY
	case DAY_OF_WEEK_SATURDAY.String():
		return DAY_OF_WEEK_SATURDAY
	case DAY_OF_WEEK_SUNDAY.String():
		return DAY_OF_WEEK_SUNDAY
	default:
		return DAY_OF_WEEK_UNDEFINED
	}
}

func (d DayOfWeek) IsValid() bool { return d != DAY_OF_WEEK_UNDEFINED }

func (d DayOfWeek) ShortLabel() string {
	switch d {
	case DAY_OF_WEEK_MONDAY:
		return "Mon"
	case DAY_OF_WEEK_TUESDAY:
		return "Tue"
	case DAY_OF_WEEK_WEDNESDAY:
		return "Wed"
	case DAY_OF_WEEK_THURSDAY:
		return "Thu"
	case DAY_OF_WEEK_FRIDAY:
		return "Fri"
	case DAY_OF_WEEK_SATURDAY:
		return "Sat"
	case DAY_OF_WEEK_SUNDAY:
		return "Sun"
	default:
		return ""
	}
}
