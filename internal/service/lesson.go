package service

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/database"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/utils"
)

type LessonService struct {
	cfg     config.Config
	dbRO    database.IService
	dbRW    database.IService
	storage port.FileStorage
	audit   port.AuditLogger
}

func NewLessonService(cfg config.Config, dbRO, dbRW database.IService, storage port.FileStorage, audit port.AuditLogger) *LessonService {
	return &LessonService{cfg: cfg, dbRO: dbRO, dbRW: dbRW, storage: storage, audit: audit}
}

type LessonInput struct {
	Title        string
	Slug         string
	Description  string
	ScriptureRef string
	BibleBook    enums.BibleBook
	SeriesID     string
	SourceType   enums.LessonSourceType
	GDriveURL    string
	TagNames     []string
	CreatedBy    string
}

func (s *LessonService) List(ctx context.Context, status enums.LessonStatus, limit, offset int32) ([]db.TblLesson, error) {
	statusStr := ""
	if status.IsValid() {
		statusStr = status.String()
	}
	return s.dbRO.Queries().ListLessons(ctx, db.ListLessonsParams{
		Column1: statusStr, Status: statusStr, Limit: int64(limit), Offset: int64(offset),
	})
}

func (s *LessonService) Get(ctx context.Context, id string) (db.TblLesson, error) {
	lesson, err := s.dbRO.Queries().GetLessonByID(ctx, id)
	if err != nil {
		return db.TblLesson{}, errs.ErrNotFound
	}
	return lesson, nil
}

func (s *LessonService) Search(ctx context.Context, q string, limit, offset int32) ([]db.TblLesson, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, errs.ErrInvalidInput
	}
	// FTS via raw SQL for ranking
	rows, err := s.dbRO.SQLDB().QueryContext(ctx, `
		SELECT l.id, l.title, l.slug, l.description, l.preached_at, l.scripture_ref, l.bible_book,
		       l.series_id, l.status, l.source_type, l.file_path, l.gdrive_url, l.original_filename,
		       l.mime_type, l.file_size, l.created_by, l.created_at, l.updated_at
		FROM tbl_lessons l
		JOIN tbl_lessons_fts fts ON fts.rowid = l.rowid
		WHERE tbl_lessons_fts MATCH ?
		ORDER BY rank LIMIT ? OFFSET ?`, q, limit, offset)
	if err != nil {
		return s.dbRO.Queries().SearchLessonsByText(ctx, db.SearchLessonsByTextParams{
			Column1: sql.NullString{String: q, Valid: true},
			Column2: sql.NullString{String: q, Valid: true},
			Column3: sql.NullString{String: q, Valid: true},
			Column4: sql.NullString{String: q, Valid: true},
			Limit: int64(limit), Offset: int64(offset),
		})
	}
	defer rows.Close()
	var out []db.TblLesson
	for rows.Next() {
		var l db.TblLesson
		if err := rows.Scan(
			&l.ID, &l.Title, &l.Slug, &l.Description, &l.PreachedAt, &l.ScriptureRef, &l.BibleBook,
			&l.SeriesID, &l.Status, &l.SourceType, &l.FilePath, &l.GdriveUrl, &l.OriginalFilename,
			&l.MimeType, &l.FileSize, &l.CreatedBy, &l.CreatedAt, &l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

type uploadValidateFn func(mime enums.MimeType, size int64, contentType string) error

func (s *LessonService) Create(ctx context.Context, in LessonInput, file io.Reader, filename string, size int64, ip string) (db.TblLesson, error) {
	return s.create(ctx, in, file, filename, size, "", ip, func(mime enums.MimeType, size int64, _ string) error {
		return ValidateUpload(mime, size, s.cfg.UploadMaxBytes)
	})
}

func (s *LessonService) CreateAnonymousUpload(ctx context.Context, in LessonInput, file io.Reader, filename string, size int64, contentType, ip string) (db.TblLesson, error) {
	return s.create(ctx, in, file, filename, size, contentType, ip, ValidateAnonDocument)
}

func (s *LessonService) create(ctx context.Context, in LessonInput, file io.Reader, filename string, size int64, contentType, ip string, validate uploadValidateFn) (db.TblLesson, error) {
	if in.SourceType == enums.LESSON_SOURCE_TYPE_GDRIVE_LINK && strings.TrimSpace(in.GDriveURL) == "" {
		return db.TblLesson{}, fmt.Errorf("%w: gdrive url required", errs.ErrInvalidInput)
	}
	id, err := utils.NewUUIDv7()
	if err != nil {
		return db.TblLesson{}, err
	}
	slug := in.Slug
	if slug == "" {
		slug = utils.Slugify(in.Title)
	}
	filePath := ""
	mimeStr := ""
	var fileSize int64
	origName := ""
	if in.SourceType == enums.LESSON_SOURCE_TYPE_UPLOAD && file != nil {
		mt := enums.MimeTypeFromExtension(filename)
		if err := validate(mt, size, contentType); err != nil {
			return db.TblLesson{}, err
		}
		stored, err := s.storage.Save(ctx, id, filename, file, size)
		if err != nil {
			return db.TblLesson{}, err
		}
		filePath = stored.Path
		mimeStr = stored.MimeType.String()
		fileSize = stored.Size
		origName = stored.OriginalFilename
	}
	var seriesID sql.NullString
	if in.SeriesID != "" {
		seriesID = sql.NullString{String: in.SeriesID, Valid: true}
	}
	lesson, err := s.dbRW.Queries().CreateLesson(ctx, db.CreateLessonParams{
		ID: id, Title: in.Title, Slug: slug, Description: in.Description,
		PreachedAt: sql.NullTime{}, ScriptureRef: in.ScriptureRef,
		BibleBook: in.BibleBook.String(), SeriesID: seriesID,
		Status: enums.LESSON_STATUS_DRAFT.String(), SourceType: in.SourceType.String(),
		FilePath: filePath, GdriveUrl: in.GDriveURL, OriginalFilename: origName,
		MimeType: mimeStr, FileSize: fileSize, CreatedBy: sql.NullString{String: in.CreatedBy, Valid: in.CreatedBy != ""},
	})
	if err != nil {
		return db.TblLesson{}, err
	}
	for _, tag := range in.TagNames {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		tagID, _ := utils.NewUUIDv7()
		t, err := s.dbRW.Queries().GetOrCreateTag(ctx, db.GetOrCreateTagParams{ID: tagID, Name: tag})
		if err == nil {
			_ = s.dbRW.Queries().AddLessonTag(ctx, db.AddLessonTagParams{LessonID: id, TagID: t.ID})
		}
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: in.CreatedBy, Module: enums.AUDIT_MODULE_LESSON, Activity: enums.AUDIT_ACTIVITY_CREATE,
		IPAddress: ip, RecordRef: id,
	})
	return lesson, nil
}

func (s *LessonService) SetStatus(ctx context.Context, actorID, id, ip string, status enums.LessonStatus) (db.TblLesson, error) {
	lesson, err := s.Get(ctx, id)
	if err != nil {
		return db.TblLesson{}, err
	}
	current := enums.ParseLessonStatusToEnum(lesson.Status)
	if current == status {
		return lesson, nil
	}
	updated, err := s.updateLessonStatus(ctx, lesson, status)
	if err != nil {
		return db.TblLesson{}, err
	}
	activity := enums.AUDIT_ACTIVITY_UPDATE
	if status == enums.LESSON_STATUS_PUBLISHED {
		activity = enums.AUDIT_ACTIVITY_PUBLISH
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_LESSON, Activity: activity,
		IPAddress: ip, OldValue: current.String(), NewValue: status.String(), RecordRef: id,
	})
	return updated, nil
}

func (s *LessonService) CountByStatus(ctx context.Context, status enums.LessonStatus) (int64, error) {
	st := ""
	if status.IsValid() {
		st = status.String()
	}
	return s.dbRO.Queries().CountLessons(ctx, db.CountLessonsParams{Column1: st, Status: st})
}

func (s *LessonService) CountAnonymousDrafts(ctx context.Context) (int64, error) {
	return s.dbRO.Queries().CountAnonymousDraftLessons(ctx)
}

func (s *LessonService) Publish(ctx context.Context, actorID, id, ip string) (db.TblLesson, error) {
	lesson, err := s.Get(ctx, id)
	if err != nil {
		return db.TblLesson{}, err
	}
	updated, err := s.updateLessonStatus(ctx, lesson, enums.LESSON_STATUS_PUBLISHED)
	if err != nil {
		return db.TblLesson{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_LESSON, Activity: enums.AUDIT_ACTIVITY_PUBLISH,
		IPAddress: ip, RecordRef: id,
	})
	return updated, nil
}

func (s *LessonService) updateLessonStatus(ctx context.Context, lesson db.TblLesson, status enums.LessonStatus) (db.TblLesson, error) {
	return s.dbRW.Queries().UpdateLesson(ctx, db.UpdateLessonParams{
		Title: lesson.Title, Slug: lesson.Slug, Description: lesson.Description,
		PreachedAt: lesson.PreachedAt, ScriptureRef: lesson.ScriptureRef, BibleBook: lesson.BibleBook,
		SeriesID: lesson.SeriesID, Status: status.String(), SourceType: lesson.SourceType,
		FilePath: lesson.FilePath, GdriveUrl: lesson.GdriveUrl, OriginalFilename: lesson.OriginalFilename,
		MimeType: lesson.MimeType, FileSize: lesson.FileSize, ID: lesson.ID,
	})
}

func (s *LessonService) Delete(ctx context.Context, actorID, id, ip string) error {
	lesson, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if lesson.FilePath != "" {
		_ = s.storage.Delete(ctx, lesson.FilePath)
	}
	if err := s.dbRW.Queries().DeleteLesson(ctx, id); err != nil {
		return err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_LESSON, Activity: enums.AUDIT_ACTIVITY_DELETE,
		IPAddress: ip, RecordRef: id,
	})
	return nil
}

func (s *LessonService) ListSeries(ctx context.Context) ([]db.TblLessonSeries, error) {
	return s.dbRO.Queries().ListLessonSeries(ctx)
}

func (s *LessonService) ListTags(ctx context.Context) ([]db.TblTag, error) {
	return s.dbRO.Queries().ListTags(ctx)
}

func (s *LessonService) LogDownload(ctx context.Context, lessonID, ip, userAgent string) error {
	id, err := utils.NewUUIDv7()
	if err != nil {
		return err
	}
	if err := s.dbRW.Queries().CreateDownloadLog(ctx, db.CreateDownloadLogParams{
		ID: id, LessonID: lessonID, UserID: sql.NullString{}, IpAddress: ip, UserAgent: userAgent,
	}); err != nil {
		return err
	}
	return s.audit.Log(ctx, port.AuditLogParams{
		Module: enums.AUDIT_MODULE_LESSON, Activity: enums.AUDIT_ACTIVITY_DOWNLOAD,
		IPAddress: ip, RecordRef: lessonID,
	})
}

func (s *LessonService) ListDownloadLogs(ctx context.Context, limit, offset int32) ([]db.TblDownloadLog, error) {
	return s.dbRO.Queries().ListDownloadLogs(ctx, db.ListDownloadLogsParams{Limit: int64(limit), Offset: int64(offset)})
}

func (s *LessonService) CountDownloadsSince(ctx context.Context, since time.Time) (int64, error) {
	return s.dbRO.Queries().CountDownloadLogsSince(ctx, since.UTC())
}

func (s *LessonService) DownloadsPerDay(ctx context.Context, since time.Time) ([]db.DownloadsPerDayRow, error) {
	return s.dbRO.Queries().DownloadsPerDay(ctx, since.UTC())
}

func (s *LessonService) TopDownloadedLessons(ctx context.Context, limit int32) ([]db.TopDownloadedLessonsRow, error) {
	return s.dbRO.Queries().TopDownloadedLessons(ctx, int64(limit))
}

func (s *LessonService) TotalDownloadCount(ctx context.Context) (int64, error) {
	return s.dbRO.Queries().CountDownloadLogs(ctx)
}

func (s *LessonService) CountDownloadsByLesson(ctx context.Context) ([]db.CountDownloadsByLessonRow, error) {
	return s.dbRO.Queries().CountDownloadsByLesson(ctx)
}

func (s *LessonService) Count(ctx context.Context) (int64, error) {
	return s.dbRO.Queries().CountLessons(ctx, db.CountLessonsParams{Column1: "", Status: ""})
}

func (s *LessonService) OpenFile(ctx context.Context, lesson db.TblLesson) (io.ReadCloser, string, error) {
	if lesson.SourceType != enums.LESSON_SOURCE_TYPE_UPLOAD.String() || lesson.FilePath == "" {
		return nil, "", errs.ErrInvalidInput
	}
	rc, err := s.storage.Open(ctx, lesson.FilePath)
	if err != nil {
		return nil, "", err
	}
	name := lesson.OriginalFilename
	if name == "" {
		name = lesson.Title
	}
	return rc, name, nil
}
