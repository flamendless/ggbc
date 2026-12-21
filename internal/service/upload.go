package service

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/utils"
)

const ProfileImageMaxBytes = 5 * 1024 * 1024

const AnonUploadMaxBytes = 10 * 1024 * 1024

func ValidateAnonDocument(mime enums.MimeType, size int64, contentType string) error {
	if !mime.IsAnonDocument() {
		return fmt.Errorf("%w: allowed types are Word, PDF, PowerPoint, or Markdown", errs.ErrInvalidInput)
	}
	if size <= 0 {
		return fmt.Errorf("%w: file is empty", errs.ErrInvalidInput)
	}
	if size > AnonUploadMaxBytes {
		return fmt.Errorf("%w: file must be 10 MB or smaller", errs.ErrInvalidInput)
	}
	if contentType != "" {
		ct := enums.MimeTypeFromContentType(contentType)
		if mime == enums.MIME_TYPE_MD {
			lower := strings.ToLower(strings.TrimSpace(contentType))
			if ct != mime && !strings.HasPrefix(lower, "text/") {
				return fmt.Errorf("%w: content type does not match file", errs.ErrInvalidInput)
			}
		} else if !ct.IsAnonDocument() || ct != mime {
			return fmt.Errorf("%w: content type does not match file", errs.ErrInvalidInput)
		}
	}
	return nil
}

const GalleryImageMaxBytes = ProfileImageMaxBytes

func ValidateGalleryImage(mime enums.MimeType, contentType string, size int64) error {
	return ValidateProfileImage(mime, contentType, size)
}

func validateGalleryImageMagic(header []byte, mime enums.MimeType) error {
	return validateProfileImageMagic(header, mime)
}

func SaveGalleryImage(cfg config.Config, subdir, baseName string, r io.Reader, filename string, size int64, contentType string) (string, error) {
	mime := enums.MimeTypeFromExtension(filename)
	if err := ValidateGalleryImage(mime, contentType, size); err != nil {
		return "", err
	}

	header := make([]byte, 8)
	n, err := io.ReadFull(r, header)
	if err != nil && err != io.ErrUnexpectedEOF {
		return "", fmt.Errorf("%w: could not read image", errs.ErrInvalidInput)
	}
	if err := validateGalleryImageMagic(header[:n], mime); err != nil {
		return "", err
	}
	body := io.MultiReader(bytes.NewReader(header[:n]), r)

	ext := profileImageExt(mime)
	imgDir := filepath.Join(cfg.StaticDir, "images", filepath.FromSlash(subdir))
	if err := os.MkdirAll(imgDir, 0o750); err != nil {
		return "", err
	}

	name := baseName
	if name == "" {
		name, err = utils.NewUUIDv7()
		if err != nil {
			return "", err
		}
	}

	absPath := filepath.Join(imgDir, name+"."+ext)
	f, err := os.OpenFile(absPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, body); err != nil {
		return "", err
	}
	return "/static/images/" + strings.ReplaceAll(subdir, "\\", "/") + "/" + name + "." + ext, nil
}

func RemoveStaticImage(staticDir, webPath string) error {
	const prefix = "/static/images/"
	if !utils.StringsHasPrefix(webPath, prefix) {
		return nil
	}
	rel := webPath[len(prefix):]
	abs := filepath.Join(staticDir, "images", filepath.FromSlash(rel))
	if err := os.Remove(abs); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func ValidateProfileImage(mime enums.MimeType, contentType string, size int64) error {
	if !mime.IsProfileImage() {
		return fmt.Errorf("%w: profile photo must be PNG or JPEG", errs.ErrInvalidInput)
	}
	if size <= 0 {
		return fmt.Errorf("%w: profile photo is empty", errs.ErrInvalidInput)
	}
	if size > ProfileImageMaxBytes {
		return fmt.Errorf("%w: profile photo must be 5 MB or smaller", errs.ErrInvalidInput)
	}
	if contentType != "" {
		ct := enums.MimeTypeFromContentType(contentType)
		if !ct.IsProfileImage() || ct != mime {
			return fmt.Errorf("%w: profile photo content type does not match file", errs.ErrInvalidInput)
		}
	}
	return nil
}

func validateProfileImageMagic(header []byte, mime enums.MimeType) error {
	switch mime {
	case enums.MIME_TYPE_JPEG:
		if len(header) < 3 || header[0] != 0xFF || header[1] != 0xD8 || header[2] != 0xFF {
			return fmt.Errorf("%w: profile photo is not a valid JPEG", errs.ErrInvalidInput)
		}
	case enums.MIME_TYPE_PNG:
		if len(header) < 8 || header[0] != 0x89 || header[1] != 0x50 || header[2] != 0x4E || header[3] != 0x47 ||
			header[4] != 0x0D || header[5] != 0x0A || header[6] != 0x1A || header[7] != 0x0A {
			return fmt.Errorf("%w: profile photo is not a valid PNG", errs.ErrInvalidInput)
		}
	default:
		return fmt.Errorf("%w: profile photo must be PNG or JPEG", errs.ErrInvalidInput)
	}
	return nil
}

func profileImageExt(mime enums.MimeType) string {
	if mime == enums.MIME_TYPE_PNG {
		return "png"
	}
	return "jpg"
}
