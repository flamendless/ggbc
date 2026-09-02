package enums

import "strings"

//go:generate go tool stringer -type=AccountStatus -trimprefix=ACCOUNT_STATUS_

type AccountStatus int

const (
	ACCOUNT_STATUS_UNDEFINED AccountStatus = iota
	ACCOUNT_STATUS_ACTIVE
	ACCOUNT_STATUS_INACTIVE
	ACCOUNT_STATUS_LOCKED
	ACCOUNT_STATUS_PENDING
)

var AllAccountStatuses = []AccountStatus{
	ACCOUNT_STATUS_ACTIVE,
	ACCOUNT_STATUS_INACTIVE,
	ACCOUNT_STATUS_LOCKED,
	ACCOUNT_STATUS_PENDING,
}

func ParseAccountStatusToEnum(e string) AccountStatus {
	switch strings.ToUpper(e) {
	case ACCOUNT_STATUS_ACTIVE.String():
		return ACCOUNT_STATUS_ACTIVE
	case ACCOUNT_STATUS_INACTIVE.String():
		return ACCOUNT_STATUS_INACTIVE
	case ACCOUNT_STATUS_LOCKED.String():
		return ACCOUNT_STATUS_LOCKED
	case ACCOUNT_STATUS_PENDING.String():
		return ACCOUNT_STATUS_PENDING
	default:
		return ACCOUNT_STATUS_UNDEFINED
	}
}

func (s AccountStatus) IsValid() bool { return s != ACCOUNT_STATUS_UNDEFINED }
