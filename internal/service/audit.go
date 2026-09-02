package service

import (
	"context"
	"database/sql"

	"github.com/flamendless/ggbc/internal/database"
	"github.com/flamendless/ggbc/internal/db"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/utils"
)

type AuditLogger struct {
	dbRW database.IService
}

func NewAuditLogger(dbRW database.IService) *AuditLogger {
	return &AuditLogger{dbRW: dbRW}
}

var _ port.AuditLogger = (*AuditLogger)(nil)

func (a *AuditLogger) Log(ctx context.Context, params port.AuditLogParams) error {
	id, err := utils.NewUUIDv7()
	if err != nil {
		return err
	}
	var userID sql.NullString
	if params.UserID != "" {
		userID = sql.NullString{String: params.UserID, Valid: true}
	}
	return a.dbRW.Queries().CreateAuditLog(ctx, db.CreateAuditLogParams{
		ID:        id,
		UserID:    userID,
		Module:    params.Module.String(),
		Activity:  params.Activity.String(),
		IpAddress: params.IPAddress,
		OldValue:  params.OldValue,
		NewValue:  params.NewValue,
		Remarks:   params.Remarks,
		RecordRef: params.RecordRef,
	})
}

type PermissionService struct {
	dbRO database.IService
}

func NewPermissionService(dbRO database.IService) *PermissionService {
	return &PermissionService{dbRO: dbRO}
}

var _ port.PermissionChecker = (*PermissionService)(nil)

func (p *PermissionService) UserTypeHasPermission(userType enums.UserType, perm enums.Permission) bool {
	if userType.IsSuperuser() {
		return true
	}
	for _, allowed := range enums.PermissionsForUserType(userType) {
		if allowed == perm {
			return true
		}
	}
	return false
}

func (p *PermissionService) HasPermission(ctx context.Context, userID string, perm enums.Permission) (bool, error) {
	user, err := p.dbRO.Queries().GetUserByID(ctx, userID)
	if err != nil {
		return false, err
	}
	ut := enums.ParseUserTypeToEnum(user.UserType)
	return p.UserTypeHasPermission(ut, perm), nil
}
