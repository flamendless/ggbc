package enums

import (
	"path/filepath"
	"strings"
)

//go:generate go tool stringer -type=MimeType -trimprefix=MIME_TYPE_

type MimeType int

const (
	MIME_TYPE_UNDEFINED MimeType = iota
	MIME_TYPE_DOC
	MIME_TYPE_DOCX
	MIME_TYPE_PDF
	MIME_TYPE_PPT
	MIME_TYPE_PPTX
	MIME_TYPE_MD
	MIME_TYPE_JPEG
	MIME_TYPE_PNG
)

var AllMimeTypes = []MimeType{
	MIME_TYPE_DOC,
	MIME_TYPE_DOCX,
	MIME_TYPE_PDF,
	MIME_TYPE_PPT,
	MIME_TYPE_PPTX,
	MIME_TYPE_MD,
	MIME_TYPE_JPEG,
	MIME_TYPE_PNG,
}

func ParseMimeTypeToEnum(e string) MimeType {
	switch strings.ToUpper(e) {
	case MIME_TYPE_DOC.String():
		return MIME_TYPE_DOC
	case MIME_TYPE_DOCX.String():
		return MIME_TYPE_DOCX
	case MIME_TYPE_PDF.String():
		return MIME_TYPE_PDF
	case MIME_TYPE_PPT.String():
		return MIME_TYPE_PPT
	case MIME_TYPE_PPTX.String():
		return MIME_TYPE_PPTX
	case MIME_TYPE_MD.String():
		return MIME_TYPE_MD
	case MIME_TYPE_JPEG.String():
		return MIME_TYPE_JPEG
	case MIME_TYPE_PNG.String():
		return MIME_TYPE_PNG
	default:
		return MIME_TYPE_UNDEFINED
	}
}

func (m MimeType) IsValid() bool { return m != MIME_TYPE_UNDEFINED }

func (m MimeType) IsProfileImage() bool {
	return m == MIME_TYPE_JPEG || m == MIME_TYPE_PNG
}

func (m MimeType) IsAnonDocument() bool {
	switch m {
	case MIME_TYPE_DOC, MIME_TYPE_DOCX, MIME_TYPE_PDF, MIME_TYPE_PPT, MIME_TYPE_PPTX, MIME_TYPE_MD:
		return true
	default:
		return false
	}
}

func (m MimeType) ContentType() string {
	switch m {
	case MIME_TYPE_DOC:
		return "application/msword"
	case MIME_TYPE_DOCX:
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case MIME_TYPE_PDF:
		return "application/pdf"
	case MIME_TYPE_PPT:
		return "application/vnd.ms-powerpoint"
	case MIME_TYPE_PPTX:
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	case MIME_TYPE_MD:
		return "text/markdown"
	case MIME_TYPE_JPEG:
		return "image/jpeg"
	case MIME_TYPE_PNG:
		return "image/png"
	default:
		return ""
	}
}

func MimeTypeFromContentType(ct string) MimeType {
	ct = strings.ToLower(strings.TrimSpace(ct))
	if i := strings.Index(ct, ";"); i >= 0 {
		ct = strings.TrimSpace(ct[:i])
	}
	for _, mt := range AllMimeTypes {
		if mt.ContentType() == ct {
			return mt
		}
	}
	return MIME_TYPE_UNDEFINED
}

// MimeTypeFromExtension detects MIME type from a file extension or filename (e.g. "sermon.pdf").
func MimeTypeFromExtension(name string) MimeType {
	ext := strings.ToLower(strings.TrimSpace(name))
	if ext == "" {
		return MIME_TYPE_UNDEFINED
	}
	if !strings.HasPrefix(ext, ".") && strings.Contains(ext, ".") {
		ext = filepath.Ext(ext)
	}
	ext = strings.TrimPrefix(ext, ".")
	switch ext {
	case "doc":
		return MIME_TYPE_DOC
	case "docx":
		return MIME_TYPE_DOCX
	case "pdf":
		return MIME_TYPE_PDF
	case "ppt":
		return MIME_TYPE_PPT
	case "pptx":
		return MIME_TYPE_PPTX
	case "md", "markdown":
		return MIME_TYPE_MD
	case "jpg", "jpeg":
		return MIME_TYPE_JPEG
	case "png":
		return MIME_TYPE_PNG
	default:
		return MIME_TYPE_UNDEFINED
	}
}
