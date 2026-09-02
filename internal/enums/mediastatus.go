package enums

import "strings"

//go:generate go tool stringer -type=MediaStatus -trimprefix=MEDIA_STATUS_

type MediaStatus int

const (
	MEDIA_STATUS_UNDEFINED MediaStatus = iota
	MEDIA_STATUS_DRAFT
	MEDIA_STATUS_PUBLISHED
)

var AllMediaStatuses = []MediaStatus{
	MEDIA_STATUS_DRAFT,
	MEDIA_STATUS_PUBLISHED,
}

func ParseMediaStatusToEnum(e string) MediaStatus {
	switch strings.ToUpper(e) {
	case MEDIA_STATUS_DRAFT.String():
		return MEDIA_STATUS_DRAFT
	case MEDIA_STATUS_PUBLISHED.String():
		return MEDIA_STATUS_PUBLISHED
	default:
		return MEDIA_STATUS_UNDEFINED
	}
}

func (s MediaStatus) IsValid() bool { return s != MEDIA_STATUS_UNDEFINED }
