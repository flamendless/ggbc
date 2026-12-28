package service

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/database"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
)

const pastorProfileBaseName = "pastor-profile"

type SiteSettingsInput struct {
	ChurchAddress       string
	MainVerse           string
	MainVerseRef        string
	GoogleMapsEmbedURL  string
	GoogleMapsURL       string
	FacebookURL         string
	YouTubeURL          string
	InstagramURL        string
	TikTokURL           string
	XURL                string
	PastorName          string
	PastorLifeVerse     string
	PastorLifeVerseRef  string
	PastorBio           string
	PastorImagePath     string
}

type SiteSettingsService struct {
	cfg   config.Config
	dbRO  database.IService
	dbRW  database.IService
	audit port.AuditLogger
}

func NewSiteSettingsService(cfg config.Config, dbRO, dbRW database.IService, audit port.AuditLogger) *SiteSettingsService {
	return &SiteSettingsService{cfg: cfg, dbRO: dbRO, dbRW: dbRW, audit: audit}
}

func (s *SiteSettingsService) Get(ctx context.Context) (db.TblSiteSetting, error) {
	row, err := s.dbRO.Queries().GetSiteSettings(ctx)
	if err != nil {
		return db.TblSiteSetting{}, errs.ErrNotFound
	}
	return row, nil
}

func (s *SiteSettingsService) Update(ctx context.Context, actorID string, in SiteSettingsInput, ip string) (db.TblSiteSetting, error) {
	var updatedBy sql.NullString
	if actorID != "" {
		updatedBy = sql.NullString{String: actorID, Valid: true}
	}
	row, err := s.dbRW.Queries().UpsertSiteSettings(ctx, db.UpsertSiteSettingsParams{
		ID:                  "default",
		ChurchAddress:       in.ChurchAddress,
		MainVerse:           in.MainVerse,
		MainVerseRef:        in.MainVerseRef,
		GoogleMapsEmbedUrl:  in.GoogleMapsEmbedURL,
		GoogleMapsUrl:       in.GoogleMapsURL,
		FacebookUrl:         in.FacebookURL,
		YoutubeUrl:          in.YouTubeURL,
		InstagramUrl:        in.InstagramURL,
		TiktokUrl:           in.TikTokURL,
		XUrl:                in.XURL,
		PastorName:          in.PastorName,
		PastorLifeVerse:     in.PastorLifeVerse,
		PastorLifeVerseRef:  in.PastorLifeVerseRef,
		PastorBio:           in.PastorBio,
		PastorImagePath:     in.PastorImagePath,
		UpdatedBy:           updatedBy,
	})
	if err != nil {
		return db.TblSiteSetting{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_SITE_SETTINGS, Activity: enums.AUDIT_ACTIVITY_UPDATE,
		IPAddress: ip, RecordRef: row.ID,
	})
	return row, nil
}

func (s *SiteSettingsService) SavePastorPhoto(r io.Reader, filename string, size int64, contentType string) (string, error) {
	mime := enums.MimeTypeFromExtension(filename)
	if err := ValidateProfileImage(mime, contentType, size); err != nil {
		return "", err
	}

	header := make([]byte, 8)
	n, err := io.ReadFull(r, header)
	if err != nil && err != io.ErrUnexpectedEOF {
		return "", fmt.Errorf("%w: could not read profile photo", errs.ErrInvalidInput)
	}
	if err := validateProfileImageMagic(header[:n], mime); err != nil {
		return "", err
	}
	body := io.MultiReader(bytes.NewReader(header[:n]), r)

	ext := profileImageExt(mime)
	imgDir := filepath.Join(s.cfg.StaticDir, "images")
	if err := os.MkdirAll(imgDir, 0o750); err != nil {
		return "", err
	}
	for _, alt := range []string{"jpg", "png"} {
		if alt != ext {
			_ = os.Remove(filepath.Join(imgDir, pastorProfileBaseName+"."+alt))
		}
	}

	absPath := filepath.Join(imgDir, pastorProfileBaseName+"."+ext)
	f, err := os.OpenFile(absPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, body); err != nil {
		return "", err
	}
	return "/static/images/" + pastorProfileBaseName + "." + ext, nil
}
