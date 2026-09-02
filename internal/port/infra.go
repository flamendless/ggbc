package port

import (
	"context"
	"io"
	"time"

	"github.com/flamendless/ggbc/internal/enums"
)

type TokenClaims struct {
	UserID   string
	UserType enums.UserType
	JTI      string
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) (bool, error)
}

type TokenIssuer interface {
	IssueAccess(ctx context.Context, claims TokenClaims, ttl time.Duration) (string, error)
	IssueRefresh(ctx context.Context, claims TokenClaims, ttl time.Duration) (string, error)
	ParseAccess(ctx context.Context, token string) (*TokenClaims, error)
	ParseRefresh(ctx context.Context, token string) (*TokenClaims, error)
}

type Clock interface {
	Now() time.Time
}

type AuditLogParams struct {
	UserID    string
	Module    enums.AuditModule
	Activity  enums.AuditActivity
	IPAddress string
	OldValue  string
	NewValue  string
	Remarks   string
	RecordRef string
}

type AuditLogger interface {
	Log(ctx context.Context, params AuditLogParams) error
}

type StoredFile struct {
	Path             string
	OriginalFilename string
	MimeType         enums.MimeType
	Size             int64
}

type FileStorage interface {
	Save(ctx context.Context, lessonID string, filename string, r io.Reader, size int64) (*StoredFile, error)
	Open(ctx context.Context, path string) (io.ReadCloser, error)
	Delete(ctx context.Context, path string) error
}

type PermissionChecker interface {
	HasPermission(ctx context.Context, userID string, perm enums.Permission) (bool, error)
	UserTypeHasPermission(userType enums.UserType, perm enums.Permission) bool
}
