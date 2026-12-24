package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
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

type AuthService struct {
	cfg    config.Config
	dbRO   database.IService
	dbRW   database.IService
	hasher port.PasswordHasher
	tokens port.TokenIssuer
	audit  port.AuditLogger
	clock  port.Clock
}

func NewAuthService(
	cfg config.Config,
	dbRO, dbRW database.IService,
	hasher port.PasswordHasher,
	tokens port.TokenIssuer,
	audit port.AuditLogger,
	clock port.Clock,
) *AuthService {
	return &AuthService{cfg: cfg, dbRO: dbRO, dbRW: dbRW, hasher: hasher, tokens: tokens, audit: audit, clock: clock}
}

type AuthResult struct {
	UserID       string
	Email        string
	UserType     enums.UserType
	AccessToken  string
	RefreshToken string
}

func (s *AuthService) Login(ctx context.Context, email, password, ip string) (*AuthResult, error) {
	user, err := s.dbRO.Queries().GetUserByEmail(ctx, email)
	if err != nil {
		_ = s.audit.Log(ctx, port.AuditLogParams{
			Module: enums.AUDIT_MODULE_AUTH, Activity: enums.AUDIT_ACTIVITY_LOGIN_FAILED,
			IPAddress: ip, Remarks: "unknown email",
		})
		return nil, errs.ErrUnauthorized
	}
	status := enums.ParseAccountStatusToEnum(user.AccountStatus)
	if status == enums.ACCOUNT_STATUS_LOCKED {
		return nil, errs.ErrAccountLocked
	}
	if status == enums.ACCOUNT_STATUS_INACTIVE {
		return nil, errs.ErrUnauthorized
	}
	ok, err := s.hasher.Verify(password, user.PasswordHash)
	if err != nil || !ok {
		_ = s.dbRW.Queries().UpdateUserLoginFailure(ctx, user.ID)
		updated, uerr := s.dbRO.Queries().GetUserByID(ctx, user.ID)
		if uerr == nil && s.cfg.LoginMaxFailures > 0 && int(updated.FailedLoginCount) >= s.cfg.LoginMaxFailures {
			lockUntil := s.clock.Now().Add(s.cfg.AccountLockDuration)
			_ = s.dbRW.Queries().LockUser(ctx, db.LockUserParams{LockedUntil: sql.NullTime{Time: lockUntil, Valid: true}, ID: user.ID})
		}
		_ = s.audit.Log(ctx, port.AuditLogParams{
			UserID: user.ID, Module: enums.AUDIT_MODULE_AUTH, Activity: enums.AUDIT_ACTIVITY_LOGIN_FAILED,
			IPAddress: ip,
		})
		return nil, errs.ErrUnauthorized
	}
	_ = s.dbRW.Queries().UpdateUserLoginSuccess(ctx, user.ID)
	return s.issueTokens(ctx, user, ip)
}

func (s *AuthService) issueTokens(ctx context.Context, user db.TblUser, ip string) (*AuthResult, error) {
	jtiBytes := make([]byte, 16)
	if _, err := rand.Read(jtiBytes); err != nil {
		return nil, err
	}
	jti := hex.EncodeToString(jtiBytes)
	ut := enums.ParseUserTypeToEnum(user.UserType)
	claims := port.TokenClaims{UserID: user.ID, UserType: ut, JTI: jti}
	access, err := s.tokens.IssueAccess(ctx, claims, s.cfg.Paseto.AccessTokenTTL)
	if err != nil {
		return nil, err
	}
	refresh, err := s.tokens.IssueRefresh(ctx, claims, s.cfg.Paseto.RefreshTokenTTL)
	if err != nil {
		return nil, err
	}
	rtID, err := utils.NewUUIDv7()
	if err != nil {
		return nil, err
	}
	_ = s.dbRW.Queries().CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		ID: rtID, JtiHash: utils.HashToken(jti), UserID: user.ID,
		ExpiresAt: s.clock.Now().Add(s.cfg.Paseto.RefreshTokenTTL),
	})
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: user.ID, Module: enums.AUDIT_MODULE_AUTH, Activity: enums.AUDIT_ACTIVITY_LOGIN, IPAddress: ip,
	})
	return &AuthResult{
		UserID: user.ID, Email: user.Email, UserType: ut,
		AccessToken: access, RefreshToken: refresh,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, userID, refreshToken, ip string) error {
	if claims, err := s.tokens.ParseRefresh(ctx, refreshToken); err == nil {
		_ = s.dbRW.Queries().RevokeRefreshToken(ctx, utils.HashToken(claims.JTI))
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: userID, Module: enums.AUDIT_MODULE_AUTH, Activity: enums.AUDIT_ACTIVITY_LOGOUT, IPAddress: ip,
	})
	return nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*AuthResult, error) {
	claims, err := s.tokens.ParseRefresh(ctx, refreshToken)
	if err != nil {
		return nil, errs.ErrUnauthorized
	}
	rt, err := s.dbRO.Queries().GetRefreshTokenByJTIHash(ctx, utils.HashToken(claims.JTI))
	if err != nil || rt.RevokedAt.Valid {
		return nil, errs.ErrUnauthorized
	}
	user, err := s.dbRO.Queries().GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, errs.ErrUnauthorized
	}
	_ = s.dbRW.Queries().RevokeRefreshToken(ctx, utils.HashToken(claims.JTI))
	return s.issueTokens(ctx, user, "")
}

func (s *AuthService) CreateUser(ctx context.Context, email, password string, userType enums.UserType, first, last string) (db.TblUser, error) {
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return db.TblUser{}, err
	}
	id, err := utils.NewUUIDv7()
	if err != nil {
		return db.TblUser{}, err
	}
	return s.dbRW.Queries().CreateUser(ctx, db.CreateUserParams{
		ID: id, Email: email, PasswordHash: hash,
		UserType: userType.String(), AccountStatus: enums.ACCOUNT_STATUS_ACTIVE.String(),
		FirstName: first, LastName: last,
	})
}

func (s *AuthService) CountUsers(ctx context.Context) (int64, error) {
	return s.dbRO.Queries().CountUsers(ctx)
}

func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.dbRO.Queries().GetUserByEmail(ctx, email)
	if err != nil {
		return nil // do not reveal
	}
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return err
	}
	token := hex.EncodeToString(tokenBytes)
	id, err := utils.NewUUIDv7()
	if err != nil {
		return err
	}
	return s.dbRW.Queries().CreatePasswordResetToken(ctx, db.CreatePasswordResetTokenParams{
		ID: id, TokenHash: utils.HashToken(token), UserID: user.ID,
		ExpiresAt: s.clock.Now().Add(24 * time.Hour),
	})
}

func (s *AuthService) ResetPassword(ctx context.Context, token, newPassword, ip string) error {
	prt, err := s.dbRO.Queries().GetPasswordResetTokenByHash(ctx, utils.HashToken(token))
	if err != nil || prt.UsedAt.Valid || prt.ExpiresAt.Before(s.clock.Now()) {
		return errs.ErrInvalidInput
	}
	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	if err := s.dbRW.Queries().UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		PasswordHash: hash, ID: prt.UserID,
	}); err != nil {
		return err
	}
	_ = s.dbRW.Queries().MarkPasswordResetTokenUsed(ctx, prt.ID)
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: prt.UserID, Module: enums.AUDIT_MODULE_AUTH,
		Activity: enums.AUDIT_ACTIVITY_PASSWORD_RESET, IPAddress: ip,
	})
	return nil
}

func (s *AuthService) ParseAccess(ctx context.Context, token string) (*port.TokenClaims, error) {
	if token == "" {
		return nil, errs.ErrUnauthorized
	}
	claims, err := s.tokens.ParseAccess(ctx, token)
	if err != nil {
		return nil, errs.ErrUnauthorized
	}
	return claims, nil
}

func (s *AuthService) GetUser(ctx context.Context, id string) (db.TblUser, error) {
	user, err := s.dbRO.Queries().GetUserByID(ctx, id)
	if err != nil {
		return db.TblUser{}, errs.ErrNotFound
	}
	return user, nil
}

func (s *AuthService) ListUsers(ctx context.Context) ([]db.TblUser, error) {
	return s.dbRO.Queries().ListUsers(ctx)
}

func (s *AuthService) SetUserType(ctx context.Context, actorID, targetID string, userType enums.UserType, ip string) (db.TblUser, error) {
	user, err := s.dbRO.Queries().GetUserByID(ctx, targetID)
	if err != nil {
		return db.TblUser{}, errs.ErrNotFound
	}
	updated, err := s.dbRW.Queries().UpdateUser(ctx, db.UpdateUserParams{
		Email: user.Email, UserType: userType.String(),
		AccountStatus: user.AccountStatus, FirstName: user.FirstName, LastName: user.LastName, ID: targetID,
	})
	if err != nil {
		return db.TblUser{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_USER, Activity: enums.AUDIT_ACTIVITY_UPDATE,
		IPAddress: ip, OldValue: user.UserType, NewValue: userType.String(), RecordRef: targetID,
	})
	return updated, nil
}

func (s *AuthService) DeactivateUser(ctx context.Context, actorID, targetID, ip string) (db.TblUser, error) {
	user, err := s.dbRO.Queries().GetUserByID(ctx, targetID)
	if err != nil {
		return db.TblUser{}, errs.ErrNotFound
	}
	updated, err := s.dbRW.Queries().UpdateUser(ctx, db.UpdateUserParams{
		Email: user.Email, UserType: user.UserType,
		AccountStatus: enums.ACCOUNT_STATUS_INACTIVE.String(),
		FirstName: user.FirstName, LastName: user.LastName, ID: targetID,
	})
	if err != nil {
		return db.TblUser{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_USER, Activity: enums.AUDIT_ACTIVITY_UPDATE,
		IPAddress: ip, OldValue: user.AccountStatus, NewValue: enums.ACCOUNT_STATUS_INACTIVE.String(), RecordRef: targetID,
	})
	return updated, nil
}

type InviteResult struct {
	UserID    string
	Email     string
	UserType  enums.UserType
	Token     string
	ExpiresAt time.Time
}

// InviteUser creates an inactive account and returns a one-time setup token (no email sent).
func (s *AuthService) InviteUser(ctx context.Context, actorID, email string, userType enums.UserType, ttl time.Duration, ip string) (InviteResult, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || !userType.IsValid() {
		return InviteResult{}, errs.ErrInvalidInput
	}
	tempPass := make([]byte, 24)
	if _, err := rand.Read(tempPass); err != nil {
		return InviteResult{}, err
	}
	hash, err := s.hasher.Hash(hex.EncodeToString(tempPass))
	if err != nil {
		return InviteResult{}, err
	}
	id, err := utils.NewUUIDv7()
	if err != nil {
		return InviteResult{}, err
	}
	user, err := s.dbRW.Queries().CreateUser(ctx, db.CreateUserParams{
		ID: id, Email: email, PasswordHash: hash,
		UserType: userType.String(), AccountStatus: enums.ACCOUNT_STATUS_INACTIVE.String(),
	})
	if err != nil {
		return InviteResult{}, err
	}
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return InviteResult{}, err
	}
	token := hex.EncodeToString(tokenBytes)
	prtID, err := utils.NewUUIDv7()
	if err != nil {
		return InviteResult{}, err
	}
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	expires := s.clock.Now().Add(ttl)
	if err := s.dbRW.Queries().CreatePasswordResetToken(ctx, db.CreatePasswordResetTokenParams{
		ID: prtID, TokenHash: utils.HashToken(token), UserID: user.ID, ExpiresAt: expires,
	}); err != nil {
		return InviteResult{}, err
	}
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: actorID, Module: enums.AUDIT_MODULE_USER, Activity: enums.AUDIT_ACTIVITY_CREATE,
		IPAddress: ip, RecordRef: user.ID, Remarks: email,
	})
	return InviteResult{
		UserID: user.ID, Email: user.Email, UserType: userType, Token: token, ExpiresAt: expires,
	}, nil
}

func (s *AuthService) AcceptInvite(ctx context.Context, token, newPassword, ip string) error {
	prt, err := s.dbRO.Queries().GetPasswordResetTokenByHash(ctx, utils.HashToken(token))
	if err != nil || prt.UsedAt.Valid || prt.ExpiresAt.Before(s.clock.Now()) {
		return errs.ErrInvalidInput
	}
	user, err := s.dbRO.Queries().GetUserByID(ctx, prt.UserID)
	if err != nil {
		return errs.ErrInvalidInput
	}
	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	if err := s.dbRW.Queries().UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		PasswordHash: hash, ID: user.ID,
	}); err != nil {
		return err
	}
	_, err = s.dbRW.Queries().UpdateUser(ctx, db.UpdateUserParams{
		Email: user.Email, UserType: user.UserType,
		AccountStatus: enums.ACCOUNT_STATUS_ACTIVE.String(),
		FirstName: user.FirstName, LastName: user.LastName, ID: user.ID,
	})
	if err != nil {
		return err
	}
	_ = s.dbRW.Queries().MarkPasswordResetTokenUsed(ctx, prt.ID)
	_ = s.audit.Log(ctx, port.AuditLogParams{
		UserID: user.ID, Module: enums.AUDIT_MODULE_AUTH,
		Activity: enums.AUDIT_ACTIVITY_PASSWORD_RESET, IPAddress: ip,
	})
	return nil
}

func (s *AuthService) ListPendingInvites(ctx context.Context) ([]db.ListPendingInviteTokensRow, error) {
	return s.dbRO.Queries().ListPendingInviteTokens(ctx)
}

func (s *AuthService) BootstrapSuperuser(ctx context.Context, email, password string) error {
	count, err := s.CountUsers(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("users already exist; bootstrap refused")
	}
	_, err = s.CreateUser(ctx, email, password, enums.USER_TYPE_SUPERUSER, "Super", "User")
	return err
}

func ValidateUpload(mime enums.MimeType, size int64, maxBytes int64) error {
	if !mime.IsValid() {
		return fmt.Errorf("%w: disallowed file type", errs.ErrInvalidInput)
	}
	if size > maxBytes {
		return fmt.Errorf("%w: file too large", errs.ErrInvalidInput)
	}
	return nil
}
