package service

import (
	"context"
	"database/sql"

	"github.com/flamendless/ggbc/internal/database"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/utils"
)

type ContentService struct {
	dbRO  database.IService
	dbRW  database.IService
	audit port.AuditLogger
}

func NewContentService(dbRO, dbRW database.IService, audit port.AuditLogger) *ContentService {
	return &ContentService{dbRO: dbRO, dbRW: dbRW, audit: audit}
}

func (s *ContentService) List(ctx context.Context) ([]db.TblContentPage, error) {
	return s.dbRO.Queries().ListContentPages(ctx)
}

func (s *ContentService) GetByKey(ctx context.Context, key enums.ContentPageKey) (db.TblContentPage, error) {
	page, err := s.dbRO.Queries().GetContentPageByKey(ctx, key.String())
	if err != nil {
		return db.TblContentPage{}, errs.ErrNotFound
	}
	return page, nil
}

func (s *ContentService) GetPublishedByKey(ctx context.Context, key enums.ContentPageKey) (db.TblContentPage, error) {
	page, err := s.dbRO.Queries().GetPublishedContentPageByKey(ctx, key.String())
	if err != nil {
		return db.TblContentPage{}, errs.ErrNotFound
	}
	return page, nil
}

func (s *ContentService) Upsert(ctx context.Context, actorID string, key enums.ContentPageKey, title, body string, sortOrder int32, ip string) (db.TblContentPage, error) {
	id, err := utils.NewUUIDv7()
	if err != nil {
		return db.TblContentPage{}, err
	}
	page, err := s.dbRW.Queries().UpsertContentPage(ctx, db.UpsertContentPageParams{
		ID: id, PageKey: key.String(), Title: title, BodyHtml: body,
		Status: enums.CONTENT_PAGE_STATUS_DRAFT.String(), SortOrder: int64(sortOrder),
		UpdatedBy: sql.NullString{String: actorID, Valid: actorID != ""},
	})
	if err != nil {
		return db.TblContentPage{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_CONTENT, Activity: enums.AUDIT_ACTIVITY_UPDATE,
		IPAddress: ip, RecordRef: page.ID,
	})
	return page, nil
}

func (s *ContentService) CountDrafts(ctx context.Context) (int64, error) {
	return s.dbRO.Queries().CountDraftContentPages(ctx)
}

func (s *ContentService) Publish(ctx context.Context, actorID string, key enums.ContentPageKey, ip string) (db.TblContentPage, error) {
	page, err := s.GetByKey(ctx, key)
	if err != nil {
		return db.TblContentPage{}, err
	}
	updated, err := s.dbRW.Queries().UpsertContentPage(ctx, db.UpsertContentPageParams{
		ID: page.ID, PageKey: page.PageKey, Title: page.Title, BodyHtml: page.BodyHtml,
		Status: enums.CONTENT_PAGE_STATUS_PUBLISHED.String(), SortOrder: page.SortOrder,
		UpdatedBy: sql.NullString{String: actorID, Valid: actorID != ""},
	})
	if err != nil {
		return db.TblContentPage{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_CONTENT, Activity: enums.AUDIT_ACTIVITY_PUBLISH,
		IPAddress: ip, RecordRef: page.ID,
	})
	return updated, nil
}

type AuditService struct {
	dbRO database.IService
}

func NewAuditService(dbRO database.IService) *AuditService {
	return &AuditService{dbRO: dbRO}
}

func (s *AuditService) List(ctx context.Context, limit, offset int32) ([]db.TblAuditLog, error) {
	return s.dbRO.Queries().ListAuditLogs(ctx, db.ListAuditLogsParams{Limit: int64(limit), Offset: int64(offset)})
}

func (s *AuditService) Count(ctx context.Context) (int64, error) {
	return s.dbRO.Queries().CountAuditLogs(ctx)
}

type MediaService struct {
	dbRO database.IService
}

func NewMediaService(dbRO database.IService) *MediaService {
	return &MediaService{dbRO: dbRO}
}

func (s *MediaService) List(ctx context.Context) ([]db.TblMediaAsset, error) {
	return s.dbRO.Queries().ListMediaAssets(ctx)
}
