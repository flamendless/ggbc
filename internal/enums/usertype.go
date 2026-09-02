package enums

import "strings"

//go:generate go tool stringer -type=UserType -trimprefix=USER_TYPE_

type UserType int

const (
	USER_TYPE_UNDEFINED UserType = iota
	USER_TYPE_SUPERUSER
	USER_TYPE_EDITOR
	USER_TYPE_VIEWER
)

var AllUserTypes = []UserType{
	USER_TYPE_SUPERUSER,
	USER_TYPE_EDITOR,
	USER_TYPE_VIEWER,
}

func ParseUserTypeToEnum(e string) UserType {
	switch strings.ToUpper(e) {
	case USER_TYPE_SUPERUSER.String():
		return USER_TYPE_SUPERUSER
	case USER_TYPE_EDITOR.String():
		return USER_TYPE_EDITOR
	case USER_TYPE_VIEWER.String():
		return USER_TYPE_VIEWER
	default:
		return USER_TYPE_UNDEFINED
	}
}

func (t UserType) IsValid() bool { return t != USER_TYPE_UNDEFINED }

func (t UserType) IsSuperuser() bool { return t == USER_TYPE_SUPERUSER }
