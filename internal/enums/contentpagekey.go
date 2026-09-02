package enums

import "strings"

//go:generate go tool stringer -type=ContentPageKey -trimprefix=CONTENT_PAGE_KEY_

type ContentPageKey int

const (
	CONTENT_PAGE_KEY_UNDEFINED ContentPageKey = iota
	CONTENT_PAGE_KEY_ABOUT
	CONTENT_PAGE_KEY_HISTORY
	CONTENT_PAGE_KEY_MISSION
	CONTENT_PAGE_KEY_VISION
	CONTENT_PAGE_KEY_GOALS
)

var AllContentPageKeys = []ContentPageKey{
	CONTENT_PAGE_KEY_ABOUT,
	CONTENT_PAGE_KEY_HISTORY,
	CONTENT_PAGE_KEY_MISSION,
	CONTENT_PAGE_KEY_VISION,
	CONTENT_PAGE_KEY_GOALS,
}

func ParseContentPageKeyToEnum(e string) ContentPageKey {
	switch strings.ToUpper(e) {
	case CONTENT_PAGE_KEY_ABOUT.String():
		return CONTENT_PAGE_KEY_ABOUT
	case CONTENT_PAGE_KEY_HISTORY.String():
		return CONTENT_PAGE_KEY_HISTORY
	case CONTENT_PAGE_KEY_MISSION.String():
		return CONTENT_PAGE_KEY_MISSION
	case CONTENT_PAGE_KEY_VISION.String():
		return CONTENT_PAGE_KEY_VISION
	case CONTENT_PAGE_KEY_GOALS.String():
		return CONTENT_PAGE_KEY_GOALS
	default:
		return CONTENT_PAGE_KEY_UNDEFINED
	}
}

func (k ContentPageKey) IsValid() bool { return k != CONTENT_PAGE_KEY_UNDEFINED }
