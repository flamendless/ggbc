package convert

import (
	ggbcv1 "github.com/flamendless/ggbc/gen/ggbc/v1"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func LessonStatusFromProto(v ggbcv1.LessonStatus) enums.LessonStatus {
	switch v {
	case ggbcv1.LessonStatus_LESSON_STATUS_DRAFT:
		return enums.LESSON_STATUS_DRAFT
	case ggbcv1.LessonStatus_LESSON_STATUS_PUBLISHED:
		return enums.LESSON_STATUS_PUBLISHED
	case ggbcv1.LessonStatus_LESSON_STATUS_ARCHIVED:
		return enums.LESSON_STATUS_ARCHIVED
	default:
		return enums.LESSON_STATUS_UNDEFINED
	}
}

func LessonToProto(l db.TblLesson) *ggbcv1.Lesson {
	return &ggbcv1.Lesson{
		Id: l.ID, Title: l.Title, Slug: l.Slug, Description: l.Description,
		ScriptureRef: l.ScriptureRef, BibleBook: l.BibleBook,
		SeriesId: l.SeriesID.String,
		Status:   LessonStatusToProto(enums.ParseLessonStatusToEnum(l.Status)),
		SourceType: LessonSourceTypeToProto(enums.ParseLessonSourceTypeToEnum(l.SourceType)),
		GdriveUrl: l.GdriveUrl, OriginalFilename: l.OriginalFilename,
		MimeType: l.MimeType, FileSize: l.FileSize,
		CreatedAt: timestamppb.New(l.CreatedAt), UpdatedAt: timestamppb.New(l.UpdatedAt),
	}
}

func ContentToProto(p db.TblContentPage) *ggbcv1.ContentPage {
	return &ggbcv1.ContentPage{
		Id: p.ID, PageKey: ContentPageKeyToProto(enums.ParseContentPageKeyToEnum(p.PageKey)),
		Title: p.Title, BodyHtml: p.BodyHtml,
		Status: ContentPageStatusToProto(enums.ParseContentPageStatusToEnum(p.Status)),
		SortOrder: int32(p.SortOrder), UpdatedAt: timestamppb.New(p.UpdatedAt),
	}
}

func ContentPageStatusToProto(v enums.ContentPageStatus) ggbcv1.ContentPageStatus {
	switch v {
	case enums.CONTENT_PAGE_STATUS_DRAFT:
		return ggbcv1.ContentPageStatus_CONTENT_PAGE_STATUS_DRAFT
	case enums.CONTENT_PAGE_STATUS_PUBLISHED:
		return ggbcv1.ContentPageStatus_CONTENT_PAGE_STATUS_PUBLISHED
	default:
		return ggbcv1.ContentPageStatus_CONTENT_PAGE_STATUS_UNSPECIFIED
	}
}

func UserToProto(u db.TblUser) *ggbcv1.User {
	user := &ggbcv1.User{
		Id: u.ID, Email: u.Email,
		UserType:      UserTypeToProto(enums.ParseUserTypeToEnum(u.UserType)),
		AccountStatus: AccountStatusToProto(enums.ParseAccountStatusToEnum(u.AccountStatus)),
		FirstName: u.FirstName, LastName: u.LastName,
		CreatedAt: timestamppb.New(u.CreatedAt),
	}
	if u.LastLoginAt.Valid {
		user.LastLoginAt = timestamppb.New(u.LastLoginAt.Time)
	}
	return user
}
