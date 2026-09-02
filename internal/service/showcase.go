package service

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"strings"

	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/database"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/utils"
)

type ShowcaseInput struct {
	Title     string
	AltText   string
	SortOrder int32
	Status    enums.PublishStatus
}

type ShowcaseService struct {
	cfg   config.Config
	dbRO  database.IService
	dbRW  database.IService
	audit port.AuditLogger
}

func NewShowcaseService(cfg config.Config, dbRO, dbRW database.IService, audit port.AuditLogger) *ShowcaseService {
	return &ShowcaseService{cfg: cfg, dbRO: dbRO, dbRW: dbRW, audit: audit}
}

func (s *ShowcaseService) List(ctx context.Context) ([]db.TblShowcaseImage, error) {
	return s.dbRO.Queries().ListShowcaseImages(ctx)
}

func (s *ShowcaseService) Get(ctx context.Context, id string) (db.TblShowcaseImage, error) {
	row, err := s.dbRO.Queries().GetShowcaseImageByID(ctx, id)
	if err != nil {
		return db.TblShowcaseImage{}, errs.ErrNotFound
	}
	return row, nil
}

func (s *ShowcaseService) Create(ctx context.Context, actorID string, in ShowcaseInput, r io.Reader, filename string, size int64, contentType, ip string) (db.TblShowcaseImage, error) {
	if err := validateShowcaseInput(in); err != nil {
		return db.TblShowcaseImage{}, err
	}
	if r == nil || filename == "" {
		return db.TblShowcaseImage{}, fmt.Errorf("%w: showcase image is required", errs.ErrInvalidInput)
	}
	id, err := utils.NewUUIDv7()
	if err != nil {
		return db.TblShowcaseImage{}, err
	}
	webPath, err := SaveGalleryImage(s.cfg, "showcase", id, r, filename, size, contentType)
	if err != nil {
		return db.TblShowcaseImage{}, err
	}
	row, err := s.dbRW.Queries().CreateShowcaseImage(ctx, db.CreateShowcaseImageParams{
		ID: id, Title: strings.TrimSpace(in.Title), AltText: strings.TrimSpace(in.AltText),
		FilePath: webPath, SortOrder: int64(in.SortOrder), Status: in.Status.String(),
		CreatedBy: sql.NullString{String: actorID, Valid: actorID != ""},
	})
	if err != nil {
		_ = RemoveStaticImage(s.cfg.StaticDir, webPath)
		return db.TblShowcaseImage{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_SHOWCASE, Activity: enums.AUDIT_ACTIVITY_CREATE,
		IPAddress: ip, RecordRef: id,
	})
	return row, nil
}

func (s *ShowcaseService) Update(ctx context.Context, actorID, id string, in ShowcaseInput, r io.Reader, filename string, size int64, contentType, ip string) (db.TblShowcaseImage, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return db.TblShowcaseImage{}, err
	}
	if err := validateShowcaseInput(in); err != nil {
		return db.TblShowcaseImage{}, err
	}
	filePath := existing.FilePath
	if r != nil && filename != "" {
		newPath, err := SaveGalleryImage(s.cfg, "showcase", id, r, filename, size, contentType)
		if err != nil {
			return db.TblShowcaseImage{}, err
		}
		_ = RemoveStaticImage(s.cfg.StaticDir, existing.FilePath)
		filePath = newPath
	}
	row, err := s.dbRW.Queries().UpdateShowcaseImage(ctx, db.UpdateShowcaseImageParams{
		Title: strings.TrimSpace(in.Title), AltText: strings.TrimSpace(in.AltText),
		FilePath: filePath, SortOrder: int64(in.SortOrder), Status: in.Status.String(), ID: id,
	})
	if err != nil {
		return db.TblShowcaseImage{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_SHOWCASE, Activity: enums.AUDIT_ACTIVITY_UPDATE,
		IPAddress: ip, RecordRef: id,
	})
	return row, nil
}

func (s *ShowcaseService) Delete(ctx context.Context, actorID, id, ip string) error {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.dbRW.Queries().DeleteShowcaseImage(ctx, id); err != nil {
		return err
	}
	_ = RemoveStaticImage(s.cfg.StaticDir, existing.FilePath)
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_SHOWCASE, Activity: enums.AUDIT_ACTIVITY_DELETE,
		IPAddress: ip, RecordRef: id,
	})
	return nil
}

func validateShowcaseInput(in ShowcaseInput) error {
	if strings.TrimSpace(in.Title) == "" {
		return fmt.Errorf("%w: showcase title is required", errs.ErrInvalidInput)
	}
	if !in.Status.IsValid() {
		return fmt.Errorf("%w: invalid showcase status", errs.ErrInvalidInput)
	}
	return nil
}
