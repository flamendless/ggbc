package enums

import "strings"

//go:generate go tool stringer -type=LessonSourceType -trimprefix=LESSON_SOURCE_TYPE_

type LessonSourceType int

const (
	LESSON_SOURCE_TYPE_UNDEFINED LessonSourceType = iota
	LESSON_SOURCE_TYPE_UPLOAD
	LESSON_SOURCE_TYPE_GDRIVE_LINK
)

var AllLessonSourceTypes = []LessonSourceType{
	LESSON_SOURCE_TYPE_UPLOAD,
	LESSON_SOURCE_TYPE_GDRIVE_LINK,
}

func ParseLessonSourceTypeToEnum(e string) LessonSourceType {
	switch strings.ToUpper(e) {
	case LESSON_SOURCE_TYPE_UPLOAD.String():
		return LESSON_SOURCE_TYPE_UPLOAD
	case LESSON_SOURCE_TYPE_GDRIVE_LINK.String():
		return LESSON_SOURCE_TYPE_GDRIVE_LINK
	default:
		return LESSON_SOURCE_TYPE_UNDEFINED
	}
}

func (s LessonSourceType) IsValid() bool { return s != LESSON_SOURCE_TYPE_UNDEFINED }
