package enums

import "strings"

//go:generate go tool stringer -type=LessonStatus -trimprefix=LESSON_STATUS_

type LessonStatus int

const (
	LESSON_STATUS_UNDEFINED LessonStatus = iota
	LESSON_STATUS_DRAFT
	LESSON_STATUS_PUBLISHED
	LESSON_STATUS_ARCHIVED
)

var AllLessonStatuses = []LessonStatus{
	LESSON_STATUS_DRAFT,
	LESSON_STATUS_PUBLISHED,
	LESSON_STATUS_ARCHIVED,
}

func ParseLessonStatusToEnum(e string) LessonStatus {
	switch strings.ToUpper(e) {
	case LESSON_STATUS_DRAFT.String():
		return LESSON_STATUS_DRAFT
	case LESSON_STATUS_PUBLISHED.String():
		return LESSON_STATUS_PUBLISHED
	case LESSON_STATUS_ARCHIVED.String():
		return LESSON_STATUS_ARCHIVED
	default:
		return LESSON_STATUS_UNDEFINED
	}
}

func (s LessonStatus) IsValid() bool { return s != LESSON_STATUS_UNDEFINED }
