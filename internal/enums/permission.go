package enums

import "strings"

//go:generate go tool stringer -type=Permission -trimprefix=PERMISSION_

type Permission int

const (
	PERMISSION_UNDEFINED Permission = iota
	PERMISSION_LESSON_MANAGE
	PERMISSION_LESSON_READ
	PERMISSION_CONTENT_MANAGE
	PERMISSION_CONTENT_READ
	PERMISSION_USER_MANAGE
	PERMISSION_AUDIT_READ
	PERMISSION_MEDIA_MANAGE
)

var AllPermissions = []Permission{
	PERMISSION_LESSON_MANAGE,
	PERMISSION_LESSON_READ,
	PERMISSION_CONTENT_MANAGE,
	PERMISSION_CONTENT_READ,
	PERMISSION_USER_MANAGE,
	PERMISSION_AUDIT_READ,
	PERMISSION_MEDIA_MANAGE,
}

func ParsePermissionToEnum(e string) Permission {
	switch strings.ToUpper(e) {
	case PERMISSION_LESSON_MANAGE.String():
		return PERMISSION_LESSON_MANAGE
	case PERMISSION_LESSON_READ.String():
		return PERMISSION_LESSON_READ
	case PERMISSION_CONTENT_MANAGE.String():
		return PERMISSION_CONTENT_MANAGE
	case PERMISSION_CONTENT_READ.String():
		return PERMISSION_CONTENT_READ
	case PERMISSION_USER_MANAGE.String():
		return PERMISSION_USER_MANAGE
	case PERMISSION_AUDIT_READ.String():
		return PERMISSION_AUDIT_READ
	case PERMISSION_MEDIA_MANAGE.String():
		return PERMISSION_MEDIA_MANAGE
	default:
		return PERMISSION_UNDEFINED
	}
}

func (p Permission) IsValid() bool { return p != PERMISSION_UNDEFINED }

// PermissionsForUserType returns default permissions for a user type.
func PermissionsForUserType(ut UserType) []Permission {
	switch ut {
	case USER_TYPE_SUPERUSER:
		return AllPermissions
	case USER_TYPE_EDITOR:
		return []Permission{
			PERMISSION_LESSON_MANAGE,
			PERMISSION_LESSON_READ,
			PERMISSION_CONTENT_MANAGE,
			PERMISSION_CONTENT_READ,
			PERMISSION_MEDIA_MANAGE,
		}
	case USER_TYPE_VIEWER:
		return []Permission{
			PERMISSION_LESSON_READ,
			PERMISSION_CONTENT_READ,
			PERMISSION_AUDIT_READ,
		}
	default:
		return nil
	}
}
