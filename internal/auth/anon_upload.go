package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/flamendless/ggbc/internal/config"
)

const CookieAnonUpload = "ggbc_anon_upload"

// SignAnonUploadKey derives HMAC key from app config (CSRF secret, min 32 bytes).
func SignAnonUploadKey(cfg config.Config) []byte {
	key := []byte(cfg.CSRFSecret)
	if len(key) < 32 {
		key = []byte(cfg.Paseto.SecretKey)
	}
	return key
}

func SetAnonUploadCookie(h http.Header, cfg config.Config) {
	exp := time.Now().Add(cfg.AnonUploadSessionTTL).Unix()
	payload := strconv.FormatInt(exp, 10)
	sig := signAnonPayload(SignAnonUploadKey(cfg), payload)
	value := base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + base64.RawURLEncoding.EncodeToString(sig)

	secure := cfg.IsProduction()
	addCookie(h, &http.Cookie{
		Name:     CookieAnonUpload,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(cfg.AnonUploadSessionTTL.Seconds()),
	})
}

func ClearAnonUploadCookie(h http.Header, cfg config.Config) {
	secure := cfg.IsProduction()
	addCookie(h, &http.Cookie{
		Name:     CookieAnonUpload,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func AnonUploadSessionValid(r *http.Request, cfg config.Config) bool {
	c, err := r.Cookie(CookieAnonUpload)
	if err != nil || c.Value == "" {
		return false
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 2 {
		return false
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	sigBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	payload := string(payloadBytes)
	key := SignAnonUploadKey(cfg)
	expected := signAnonPayload(key, payload)
	if !hmac.Equal(sigBytes, expected) {
		return false
	}
	exp, err := strconv.ParseInt(payload, 10, 64)
	if err != nil {
		return false
	}
	return time.Now().Unix() <= exp
}

func signAnonPayload(key []byte, payload string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(payload))
	return mac.Sum(nil)
}

// CheckAnonUploadPassword compares password in constant time.
func CheckAnonUploadPassword(got, want string) bool {
	if want == "" {
		return false
	}
	if len(got) != len(want) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// AnonUploadPasswordConfigured reports whether the portal can be unlocked.
func AnonUploadPasswordConfigured(cfg config.Config) bool {
	return strings.TrimSpace(cfg.AnonUploadPassword) != ""
}