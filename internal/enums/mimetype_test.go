package enums

import "testing"

func TestMimeTypeFromExtensionFilename(t *testing.T) {
	if got := MimeTypeFromExtension("sermon.pdf"); got != MIME_TYPE_PDF {
		t.Fatalf("sermon.pdf: got %v want PDF", got)
	}
	if got := MimeTypeFromExtension(".docx"); got != MIME_TYPE_DOCX {
		t.Fatalf(".docx: got %v", got)
	}
	if got := MimeTypeFromExtension("notes.md"); got != MIME_TYPE_MD {
		t.Fatalf("notes.md: got %v", got)
	}
}