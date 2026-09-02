package enums

import "strings"

//go:generate go tool stringer -type=PublishStatus -trimprefix=PUBLISH_STATUS_

type PublishStatus int

const (
	PUBLISH_STATUS_UNDEFINED PublishStatus = iota
	PUBLISH_STATUS_DRAFT
	PUBLISH_STATUS_PUBLISHED
)

var AllPublishStatuses = []PublishStatus{
	PUBLISH_STATUS_DRAFT,
	PUBLISH_STATUS_PUBLISHED,
}

func ParsePublishStatusToEnum(e string) PublishStatus {
	switch strings.ToUpper(e) {
	case PUBLISH_STATUS_DRAFT.String():
		return PUBLISH_STATUS_DRAFT
	case PUBLISH_STATUS_PUBLISHED.String():
		return PUBLISH_STATUS_PUBLISHED
	default:
		return PUBLISH_STATUS_UNDEFINED
	}
}

func (s PublishStatus) IsValid() bool { return s != PUBLISH_STATUS_UNDEFINED }
