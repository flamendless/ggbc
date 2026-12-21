package enums

import "strings"

//go:generate go tool stringer -type=UploadOccasion -trimprefix=UPLOAD_OCCASION_

type UploadOccasion int

const (
	UPLOAD_OCCASION_UNDEFINED UploadOccasion = iota
	UPLOAD_OCCASION_PRAYER_MEETING
	UPLOAD_OCCASION_SUNDAY_SCHOOL
	UPLOAD_OCCASION_MORNING_SERVICE
	UPLOAD_OCCASION_EVENING_SERVICE
	UPLOAD_OCCASION_OTHER
)

var AllUploadOccasions = []UploadOccasion{
	UPLOAD_OCCASION_PRAYER_MEETING,
	UPLOAD_OCCASION_SUNDAY_SCHOOL,
	UPLOAD_OCCASION_MORNING_SERVICE,
	UPLOAD_OCCASION_EVENING_SERVICE,
	UPLOAD_OCCASION_OTHER,
}

func ParseUploadOccasionToEnum(e string) UploadOccasion {
	switch strings.ToUpper(strings.TrimSpace(e)) {
	case UPLOAD_OCCASION_PRAYER_MEETING.String():
		return UPLOAD_OCCASION_PRAYER_MEETING
	case UPLOAD_OCCASION_SUNDAY_SCHOOL.String():
		return UPLOAD_OCCASION_SUNDAY_SCHOOL
	case UPLOAD_OCCASION_MORNING_SERVICE.String():
		return UPLOAD_OCCASION_MORNING_SERVICE
	case UPLOAD_OCCASION_EVENING_SERVICE.String():
		return UPLOAD_OCCASION_EVENING_SERVICE
	case UPLOAD_OCCASION_OTHER.String():
		return UPLOAD_OCCASION_OTHER
	default:
		return UPLOAD_OCCASION_UNDEFINED
	}
}

func (o UploadOccasion) IsValid() bool { return o != UPLOAD_OCCASION_UNDEFINED }

// Label returns a human-readable occasion name for lesson descriptions.
func (o UploadOccasion) Label() string {
	switch o {
	case UPLOAD_OCCASION_PRAYER_MEETING:
		return "Prayer meeting"
	case UPLOAD_OCCASION_SUNDAY_SCHOOL:
		return "Sunday school"
	case UPLOAD_OCCASION_MORNING_SERVICE:
		return "Morning service"
	case UPLOAD_OCCASION_EVENING_SERVICE:
		return "Evening service"
	case UPLOAD_OCCASION_OTHER:
		return "Other"
	default:
		return ""
	}
}