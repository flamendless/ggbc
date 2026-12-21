package service

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/flamendless/ggbc/internal/database"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/utils"
)

type AnonUploadService struct {
	lessons *LessonService
	dbRW    database.IService
	audit   port.AuditLogger
}

func NewAnonUploadService(lessons *LessonService, dbRW database.IService, audit port.AuditLogger) *AnonUploadService {
	return &AnonUploadService{lessons: lessons, dbRW: dbRW, audit: audit}
}

type AnonUploadInput struct {
	Title         string
	Occasion      enums.UploadOccasion
	OccasionOther string
	UploaderName  string
}

func (s *AnonUploadService) Submit(
	ctx context.Context,
	in AnonUploadInput,
	file io.Reader,
	filename string,
	size int64,
	contentType string,
	meta utils.ClientMeta,
	ip string,
) (db.TblLesson, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return db.TblLesson{}, fmt.Errorf("%w: title is required", errs.ErrInvalidInput)
	}
	if !in.Occasion.IsValid() {
		return db.TblLesson{}, fmt.Errorf("%w: occasion is required", errs.ErrInvalidInput)
	}
	if in.Occasion == enums.UPLOAD_OCCASION_OTHER && strings.TrimSpace(in.OccasionOther) == "" {
		return db.TblLesson{}, fmt.Errorf("%w: please describe the occasion", errs.ErrInvalidInput)
	}
	if file == nil || filename == "" {
		return db.TblLesson{}, fmt.Errorf("%w: file is required", errs.ErrInvalidInput)
	}

	description := buildAnonLessonDescription(in)
	lesson, err := s.lessons.CreateAnonymousUpload(ctx, LessonInput{
		Title:       title,
		Description: description,
		SourceType:  enums.LESSON_SOURCE_TYPE_UPLOAD,
	}, file, filename, size, contentType, ip)
	if err != nil {
		return db.TblLesson{}, err
	}

	rowID, err := utils.NewUUIDv7()
	if err != nil {
		return db.TblLesson{}, err
	}
	err = s.dbRW.Queries().CreateAnonUpload(ctx, db.CreateAnonUploadParams{
		ID:             rowID,
		LessonID:       lesson.ID,
		Occasion:       in.Occasion.String(),
		OccasionOther:  strings.TrimSpace(in.OccasionOther),
		UploaderName:   strings.TrimSpace(in.UploaderName),
		IpAddress:      ip,
		UserAgent:      meta.UserAgent,
		ClientPlatform: meta.ClientPlatform,
		ClientBrowser:  meta.ClientBrowser,
	})
	if err != nil {
		return db.TblLesson{}, err
	}

	_ = s.audit.Log(ctx, port.AuditLogParams{
		Module: enums.AUDIT_MODULE_ANON_UPLOAD, Activity: enums.AUDIT_ACTIVITY_CREATE,
		IPAddress: ip, RecordRef: rowID, Remarks: lesson.ID,
	})
	return lesson, nil
}

func buildAnonLessonDescription(in AnonUploadInput) string {
	var b strings.Builder
	b.WriteString("Uploaded via anonymous portal.\n")
	b.WriteString("Occasion: ")
	if in.Occasion == enums.UPLOAD_OCCASION_OTHER {
		b.WriteString(strings.TrimSpace(in.OccasionOther))
	} else {
		b.WriteString(in.Occasion.Label())
	}
	if name := strings.TrimSpace(in.UploaderName); name != "" {
		b.WriteString("\nUploader: ")
		b.WriteString(name)
	}
	return b.String()
}