package enums

import "strings"

//go:generate go tool stringer -type=MediaSourceType -trimprefix=MEDIA_SOURCE_TYPE_

type MediaSourceType int

const (
	MEDIA_SOURCE_TYPE_UNDEFINED MediaSourceType = iota
	MEDIA_SOURCE_TYPE_UPLOAD
	MEDIA_SOURCE_TYPE_EXTERNAL_URL
)

var AllMediaSourceTypes = []MediaSourceType{
	MEDIA_SOURCE_TYPE_UPLOAD,
	MEDIA_SOURCE_TYPE_EXTERNAL_URL,
}

func ParseMediaSourceTypeToEnum(e string) MediaSourceType {
	switch strings.ToUpper(e) {
	case MEDIA_SOURCE_TYPE_UPLOAD.String():
		return MEDIA_SOURCE_TYPE_UPLOAD
	case MEDIA_SOURCE_TYPE_EXTERNAL_URL.String():
		return MEDIA_SOURCE_TYPE_EXTERNAL_URL
	default:
		return MEDIA_SOURCE_TYPE_UNDEFINED
	}
}

func (s MediaSourceType) IsValid() bool { return s != MEDIA_SOURCE_TYPE_UNDEFINED }
