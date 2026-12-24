package service

import (
	"testing"

	"github.com/flamendless/ggbc/internal/enums"
)

func TestValidateProfileImage(t *testing.T) {
	t.Run("accepts jpeg within limit", func(t *testing.T) {
		if err := ValidateProfileImage(enums.MIME_TYPE_JPEG, "image/jpeg", 1024); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("accepts png within limit", func(t *testing.T) {
		if err := ValidateProfileImage(enums.MIME_TYPE_PNG, "image/png", 1024); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("rejects pdf", func(t *testing.T) {
		if err := ValidateProfileImage(enums.MIME_TYPE_PDF, "application/pdf", 1024); err == nil {
			t.Fatal("expected error for pdf")
		}
	})

	t.Run("rejects oversize", func(t *testing.T) {
		if err := ValidateProfileImage(enums.MIME_TYPE_JPEG, "image/jpeg", ProfileImageMaxBytes+1); err == nil {
			t.Fatal("expected error for oversize file")
		}
	})

	t.Run("rejects mismatched content type", func(t *testing.T) {
		if err := ValidateProfileImage(enums.MIME_TYPE_JPEG, "image/png", 1024); err == nil {
			t.Fatal("expected error for mismatched content type")
		}
	})
}

func TestMimeTypeFromFilenameIntegration(t *testing.T) {
	mt := enums.MimeTypeFromExtension("sermon.pdf")
	if err := ValidateAnonDocument(mt, 1024, "application/pdf"); err != nil {
		t.Fatalf("sermon.pdf validation: %v", err)
	}
}

func TestValidateAnonDocument(t *testing.T) {
	if err := ValidateAnonDocument(enums.MIME_TYPE_PDF, 1024, "application/pdf"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateAnonDocument(enums.MIME_TYPE_JPEG, 1024, ""); err == nil {
		t.Fatal("expected jpeg rejected")
	}
	if err := ValidateAnonDocument(enums.MIME_TYPE_PDF, AnonUploadMaxBytes+1, ""); err == nil {
		t.Fatal("expected oversize error")
	}
}

func TestValidateProfileImageMagic(t *testing.T) {
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	png := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

	if err := validateProfileImageMagic(jpeg, enums.MIME_TYPE_JPEG); err != nil {
		t.Fatal(err)
	}
	if err := validateProfileImageMagic(png, enums.MIME_TYPE_PNG); err != nil {
		t.Fatal(err)
	}
	if err := validateProfileImageMagic([]byte{0x00, 0x00}, enums.MIME_TYPE_JPEG); err == nil {
		t.Fatal("expected invalid jpeg magic error")
	}
}
