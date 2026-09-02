package enums

import "strings"

//go:generate go tool stringer -type=ContentPageStatus -trimprefix=CONTENT_PAGE_STATUS_

type ContentPageStatus int

const (
	CONTENT_PAGE_STATUS_UNDEFINED ContentPageStatus = iota
	CONTENT_PAGE_STATUS_DRAFT
	CONTENT_PAGE_STATUS_PUBLISHED
)

var AllContentPageStatuses = []ContentPageStatus{
	CONTENT_PAGE_STATUS_DRAFT,
	CONTENT_PAGE_STATUS_PUBLISHED,
}

func ParseContentPageStatusToEnum(e string) ContentPageStatus {
	switch strings.ToUpper(e) {
	case CONTENT_PAGE_STATUS_DRAFT.String():
		return CONTENT_PAGE_STATUS_DRAFT
	case CONTENT_PAGE_STATUS_PUBLISHED.String():
		return CONTENT_PAGE_STATUS_PUBLISHED
	default:
		return CONTENT_PAGE_STATUS_UNDEFINED
	}
}

func (s ContentPageStatus) IsValid() bool { return s != CONTENT_PAGE_STATUS_UNDEFINED }
