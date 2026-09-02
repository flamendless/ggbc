package convert

import (
	ggbcv1 "github.com/flamendless/ggbc/gen/ggbc/v1"
	"github.com/flamendless/ggbc/internal/enums"
)

func UserTypeToProto(v enums.UserType) ggbcv1.UserType {
	switch v {
	case enums.USER_TYPE_SUPERUSER:
		return ggbcv1.UserType_USER_TYPE_SUPERUSER
	case enums.USER_TYPE_EDITOR:
		return ggbcv1.UserType_USER_TYPE_EDITOR
	case enums.USER_TYPE_VIEWER:
		return ggbcv1.UserType_USER_TYPE_VIEWER
	default:
		return ggbcv1.UserType_USER_TYPE_UNSPECIFIED
	}
}

func UserTypeFromProto(v ggbcv1.UserType) enums.UserType {
	switch v {
	case ggbcv1.UserType_USER_TYPE_SUPERUSER:
		return enums.USER_TYPE_SUPERUSER
	case ggbcv1.UserType_USER_TYPE_EDITOR:
		return enums.USER_TYPE_EDITOR
	case ggbcv1.UserType_USER_TYPE_VIEWER:
		return enums.USER_TYPE_VIEWER
	default:
		return enums.USER_TYPE_UNDEFINED
	}
}

func AccountStatusToProto(v enums.AccountStatus) ggbcv1.AccountStatus {
	switch v {
	case enums.ACCOUNT_STATUS_ACTIVE:
		return ggbcv1.AccountStatus_ACCOUNT_STATUS_ACTIVE
	case enums.ACCOUNT_STATUS_INACTIVE:
		return ggbcv1.AccountStatus_ACCOUNT_STATUS_INACTIVE
	case enums.ACCOUNT_STATUS_LOCKED:
		return ggbcv1.AccountStatus_ACCOUNT_STATUS_LOCKED
	case enums.ACCOUNT_STATUS_PENDING:
		return ggbcv1.AccountStatus_ACCOUNT_STATUS_PENDING
	default:
		return ggbcv1.AccountStatus_ACCOUNT_STATUS_UNSPECIFIED
	}
}

func AccountStatusFromDB(s string) enums.AccountStatus {
	return enums.ParseAccountStatusToEnum(s)
}

func LessonStatusToProto(v enums.LessonStatus) ggbcv1.LessonStatus {
	switch v {
	case enums.LESSON_STATUS_DRAFT:
		return ggbcv1.LessonStatus_LESSON_STATUS_DRAFT
	case enums.LESSON_STATUS_PUBLISHED:
		return ggbcv1.LessonStatus_LESSON_STATUS_PUBLISHED
	case enums.LESSON_STATUS_ARCHIVED:
		return ggbcv1.LessonStatus_LESSON_STATUS_ARCHIVED
	default:
		return ggbcv1.LessonStatus_LESSON_STATUS_UNSPECIFIED
	}
}

func LessonStatusFromDB(s string) enums.LessonStatus {
	return enums.ParseLessonStatusToEnum(s)
}

func LessonSourceTypeToProto(v enums.LessonSourceType) ggbcv1.LessonSourceType {
	switch v {
	case enums.LESSON_SOURCE_TYPE_UPLOAD:
		return ggbcv1.LessonSourceType_LESSON_SOURCE_TYPE_UPLOAD
	case enums.LESSON_SOURCE_TYPE_GDRIVE_LINK:
		return ggbcv1.LessonSourceType_LESSON_SOURCE_TYPE_GDRIVE_LINK
	default:
		return ggbcv1.LessonSourceType_LESSON_SOURCE_TYPE_UNSPECIFIED
	}
}

func LessonSourceTypeFromProto(v ggbcv1.LessonSourceType) enums.LessonSourceType {
	switch v {
	case ggbcv1.LessonSourceType_LESSON_SOURCE_TYPE_UPLOAD:
		return enums.LESSON_SOURCE_TYPE_UPLOAD
	case ggbcv1.LessonSourceType_LESSON_SOURCE_TYPE_GDRIVE_LINK:
		return enums.LESSON_SOURCE_TYPE_GDRIVE_LINK
	default:
		return enums.LESSON_SOURCE_TYPE_UNDEFINED
	}
}

func ContentPageKeyToProto(v enums.ContentPageKey) ggbcv1.ContentPageKey {
	switch v {
	case enums.CONTENT_PAGE_KEY_ABOUT:
		return ggbcv1.ContentPageKey_CONTENT_PAGE_KEY_ABOUT
	case enums.CONTENT_PAGE_KEY_HISTORY:
		return ggbcv1.ContentPageKey_CONTENT_PAGE_KEY_HISTORY
	case enums.CONTENT_PAGE_KEY_MISSION:
		return ggbcv1.ContentPageKey_CONTENT_PAGE_KEY_MISSION
	case enums.CONTENT_PAGE_KEY_VISION:
		return ggbcv1.ContentPageKey_CONTENT_PAGE_KEY_VISION
	case enums.CONTENT_PAGE_KEY_GOALS:
		return ggbcv1.ContentPageKey_CONTENT_PAGE_KEY_GOALS
	default:
		return ggbcv1.ContentPageKey_CONTENT_PAGE_KEY_UNSPECIFIED
	}
}

func ContentPageKeyFromProto(v ggbcv1.ContentPageKey) enums.ContentPageKey {
	switch v {
	case ggbcv1.ContentPageKey_CONTENT_PAGE_KEY_ABOUT:
		return enums.CONTENT_PAGE_KEY_ABOUT
	case ggbcv1.ContentPageKey_CONTENT_PAGE_KEY_HISTORY:
		return enums.CONTENT_PAGE_KEY_HISTORY
	case ggbcv1.ContentPageKey_CONTENT_PAGE_KEY_MISSION:
		return enums.CONTENT_PAGE_KEY_MISSION
	case ggbcv1.ContentPageKey_CONTENT_PAGE_KEY_VISION:
		return enums.CONTENT_PAGE_KEY_VISION
	case ggbcv1.ContentPageKey_CONTENT_PAGE_KEY_GOALS:
		return enums.CONTENT_PAGE_KEY_GOALS
	default:
		return enums.CONTENT_PAGE_KEY_UNDEFINED
	}
}

func AuditModuleToProto(v enums.AuditModule) ggbcv1.AuditModule {
	switch v {
	case enums.AUDIT_MODULE_AUTH:
		return ggbcv1.AuditModule_AUDIT_MODULE_AUTH
	case enums.AUDIT_MODULE_USER:
		return ggbcv1.AuditModule_AUDIT_MODULE_USER
	case enums.AUDIT_MODULE_LESSON:
		return ggbcv1.AuditModule_AUDIT_MODULE_LESSON
	case enums.AUDIT_MODULE_CONTENT:
		return ggbcv1.AuditModule_AUDIT_MODULE_CONTENT
	case enums.AUDIT_MODULE_MEDIA:
		return ggbcv1.AuditModule_AUDIT_MODULE_MEDIA
	default:
		return ggbcv1.AuditModule_AUDIT_MODULE_UNSPECIFIED
	}
}

func AuditActivityToProto(v enums.AuditActivity) ggbcv1.AuditActivity {
	switch v {
	case enums.AUDIT_ACTIVITY_LOGIN:
		return ggbcv1.AuditActivity_AUDIT_ACTIVITY_LOGIN
	case enums.AUDIT_ACTIVITY_LOGOUT:
		return ggbcv1.AuditActivity_AUDIT_ACTIVITY_LOGOUT
	case enums.AUDIT_ACTIVITY_LOGIN_FAILED:
		return ggbcv1.AuditActivity_AUDIT_ACTIVITY_LOGIN_FAILED
	case enums.AUDIT_ACTIVITY_CREATE:
		return ggbcv1.AuditActivity_AUDIT_ACTIVITY_CREATE
	case enums.AUDIT_ACTIVITY_UPDATE:
		return ggbcv1.AuditActivity_AUDIT_ACTIVITY_UPDATE
	case enums.AUDIT_ACTIVITY_DELETE:
		return ggbcv1.AuditActivity_AUDIT_ACTIVITY_DELETE
	case enums.AUDIT_ACTIVITY_PUBLISH:
		return ggbcv1.AuditActivity_AUDIT_ACTIVITY_PUBLISH
	case enums.AUDIT_ACTIVITY_DOWNLOAD:
		return ggbcv1.AuditActivity_AUDIT_ACTIVITY_DOWNLOAD
	case enums.AUDIT_ACTIVITY_PASSWORD_RESET:
		return ggbcv1.AuditActivity_AUDIT_ACTIVITY_PASSWORD_RESET
	default:
		return ggbcv1.AuditActivity_AUDIT_ACTIVITY_UNSPECIFIED
	}
}
