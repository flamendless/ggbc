package service

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/database"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/utils"
)

type MinistryInput struct {
	Name        string
	Description string
	SortOrder   int32
	Status      enums.PublishStatus
}

type MinistryService struct {
	cfg   config.Config
	dbRO  database.IService
	dbRW  database.IService
	audit port.AuditLogger
}

func NewMinistryService(cfg config.Config, dbRO, dbRW database.IService, audit port.AuditLogger) *MinistryService {
	return &MinistryService{cfg: cfg, dbRO: dbRO, dbRW: dbRW, audit: audit}
}

func (s *MinistryService) List(ctx context.Context) ([]db.TblMinistry, error) {
	return s.dbRO.Queries().ListMinistries(ctx)
}

func (s *MinistryService) Get(ctx context.Context, id string) (db.TblMinistry, error) {
	row, err := s.dbRO.Queries().GetMinistryByID(ctx, id)
	if err != nil {
		return db.TblMinistry{}, errs.ErrNotFound
	}
	return row, nil
}

func (s *MinistryService) ListImages(ctx context.Context, ministryID string) ([]db.TblMinistryImage, error) {
	return s.dbRO.Queries().ListMinistryImages(ctx, ministryID)
}

func (s *MinistryService) Create(ctx context.Context, actorID string, in MinistryInput, ip string) (db.TblMinistry, error) {
	if err := validateMinistryInput(in); err != nil {
		return db.TblMinistry{}, err
	}
	id, err := utils.NewUUIDv7()
	if err != nil {
		return db.TblMinistry{}, err
	}
	row, err := s.dbRW.Queries().CreateMinistry(ctx, db.CreateMinistryParams{
		ID: id, Name: strings.TrimSpace(in.Name), Description: in.Description,
		SortOrder: int64(in.SortOrder), Status: in.Status.String(),
		CreatedBy: sql.NullString{String: actorID, Valid: actorID != ""},
	})
	if err != nil {
		return db.TblMinistry{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_MINISTRY, Activity: enums.AUDIT_ACTIVITY_CREATE,
		IPAddress: ip, RecordRef: id,
	})
	return row, nil
}

func (s *MinistryService) Update(ctx context.Context, actorID, id string, in MinistryInput, ip string) (db.TblMinistry, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return db.TblMinistry{}, err
	}
	if err := validateMinistryInput(in); err != nil {
		return db.TblMinistry{}, err
	}
	row, err := s.dbRW.Queries().UpdateMinistry(ctx, db.UpdateMinistryParams{
		Name: strings.TrimSpace(in.Name), Description: in.Description,
		SortOrder: int64(in.SortOrder), Status: in.Status.String(), ID: id,
	})
	if err != nil {
		return db.TblMinistry{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_MINISTRY, Activity: enums.AUDIT_ACTIVITY_UPDATE,
		IPAddress: ip, RecordRef: id,
	})
	return row, nil
}

func (s *MinistryService) Delete(ctx context.Context, actorID, id, ip string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	images, _ := s.ListImages(ctx, id)
	if err := s.dbRW.Queries().DeleteMinistry(ctx, id); err != nil {
		return err
	}
	for _, img := range images {
		_ = RemoveStaticImage(s.cfg.StaticDir, img.FilePath)
	}
	_ = os.RemoveAll(filepath.Join(s.cfg.StaticDir, "images", "ministries", id))
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_MINISTRY, Activity: enums.AUDIT_ACTIVITY_DELETE,
		IPAddress: ip, RecordRef: id,
	})
	return nil
}

func (s *MinistryService) AddImage(ctx context.Context, actorID, ministryID string, r io.Reader, filename string, size int64, contentType, altText string, sortOrder int32, ip string) (db.TblMinistryImage, error) {
	if _, err := s.Get(ctx, ministryID); err != nil {
		return db.TblMinistryImage{}, err
	}
	id, err := utils.NewUUIDv7()
	if err != nil {
		return db.TblMinistryImage{}, err
	}
	webPath, err := SaveGalleryImage(s.cfg, "ministries/"+ministryID, id, r, filename, size, contentType)
	if err != nil {
		return db.TblMinistryImage{}, err
	}
	row, err := s.dbRW.Queries().CreateMinistryImage(ctx, db.CreateMinistryImageParams{
		ID: id, MinistryID: ministryID, FilePath: webPath, AltText: strings.TrimSpace(altText), SortOrder: int64(sortOrder),
	})
	if err != nil {
		_ = RemoveStaticImage(s.cfg.StaticDir, webPath)
		return db.TblMinistryImage{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_MINISTRY, Activity: enums.AUDIT_ACTIVITY_UPDATE,
		IPAddress: ip, RecordRef: ministryID, Remarks: "add image",
	})
	return row, nil
}

func (s *MinistryService) DeleteImage(ctx context.Context, actorID, imageID, ip string) error {
	img, err := s.dbRO.Queries().GetMinistryImageByID(ctx, imageID)
	if err != nil {
		return errs.ErrNotFound
	}
	if err := s.dbRW.Queries().DeleteMinistryImage(ctx, imageID); err != nil {
		return err
	}
	_ = RemoveStaticImage(s.cfg.StaticDir, img.FilePath)
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_MINISTRY, Activity: enums.AUDIT_ACTIVITY_UPDATE,
		IPAddress: ip, RecordRef: img.MinistryID, Remarks: "delete image",
	})
	return nil
}

func validateMinistryInput(in MinistryInput) error {
	if strings.TrimSpace(in.Name) == "" {
		return fmt.Errorf("%w: ministry name is required", errs.ErrInvalidInput)
	}
	if !in.Status.IsValid() {
		return fmt.Errorf("%w: invalid ministry status", errs.ErrInvalidInput)
	}
	return nil
}
