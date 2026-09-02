package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"aidanwoods.dev/go-paseto"
	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/port"
)

const (
	claimUserID    = "uid"
	claimUserType  = "utype"
	claimJTI       = "jti"
	claimTokenType = "typ"
	tokenTypeAccess  = "access"
	tokenTypeRefresh = "refresh"
)

type TokenIssuer struct {
	key      paseto.V4SymmetricKey
	parser   paseto.Parser
	issuer   string
	audience string
}

func NewTokenIssuer(cfg config.PasetoConfig) (*TokenIssuer, error) {
	key, err := paseto.V4SymmetricKeyFromBytes([]byte(cfg.SecretKey))
	if err != nil {
		return nil, fmt.Errorf("paseto key: %w", err)
	}
	parser := paseto.NewParser()
	parser.AddRule(paseto.NotExpired())
	parser.AddRule(func(token paseto.Token) error { return paseto.ValidAt(time.Now())(token) })
	return &TokenIssuer{key: key, parser: parser, issuer: cfg.Issuer, audience: cfg.Audience}, nil
}

var _ port.TokenIssuer = (*TokenIssuer)(nil)

func (t *TokenIssuer) IssueAccess(ctx context.Context, claims port.TokenClaims, ttl time.Duration) (string, error) {
	return t.issue(claims, ttl, tokenTypeAccess)
}

func (t *TokenIssuer) IssueRefresh(ctx context.Context, claims port.TokenClaims, ttl time.Duration) (string, error) {
	return t.issue(claims, ttl, tokenTypeRefresh)
}

func (t *TokenIssuer) ParseAccess(ctx context.Context, token string) (*port.TokenClaims, error) {
	return t.parse(token, tokenTypeAccess)
}

func (t *TokenIssuer) ParseRefresh(ctx context.Context, token string) (*port.TokenClaims, error) {
	return t.parse(token, tokenTypeRefresh)
}

func (t *TokenIssuer) issue(claims port.TokenClaims, ttl time.Duration, tokenType string) (string, error) {
	now := time.Now()
	token := paseto.NewToken()
	token.SetIssuedAt(now)
	token.SetNotBefore(now)
	token.SetExpiration(now.Add(ttl))
	token.SetIssuer(t.issuer)
	token.SetAudience(t.audience)
	token.SetString(claimUserID, claims.UserID)
	if err := token.Set(claimUserType, int64(claims.UserType)); err != nil {
		return "", err
	}
	token.SetString(claimJTI, claims.JTI)
	token.SetString(claimTokenType, tokenType)
	return token.V4Encrypt(t.key, nil), nil
}

func (t *TokenIssuer) parse(raw, expectedType string) (*port.TokenClaims, error) {
	parsed, err := t.parser.ParseV4Local(t.key, raw, nil)
	if err != nil {
		return nil, err
	}
	iss, _ := parsed.GetIssuer()
	if iss != t.issuer {
		return nil, errors.New("invalid token issuer")
	}
	aud, _ := parsed.GetAudience()
	if aud != t.audience {
		return nil, errors.New("invalid token audience")
	}
	typ, _ := parsed.GetString(claimTokenType)
	if typ != expectedType {
		return nil, errors.New("invalid token type")
	}
	userID, err := parsed.GetString(claimUserID)
	if err != nil {
		return nil, errors.New("missing user id")
	}
	jti, err := parsed.GetString(claimJTI)
	if err != nil {
		return nil, errors.New("missing jti")
	}
	var userTypeInt int64
	if err := parsed.Get(claimUserType, &userTypeInt); err != nil {
		return nil, errors.New("missing user type")
	}
	return &port.TokenClaims{
		UserID:   userID,
		UserType: enums.UserType(userTypeInt),
		JTI:      jti,
	}, nil
}
