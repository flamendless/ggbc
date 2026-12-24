package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Env string

const (
	EnvDevelopment Env = "development"
	EnvProduction  Env = "production"
)

type LogFormat string

const (
	LogFormatDev  LogFormat = "dev"
	LogFormatText LogFormat = "text"
	LogFormatJSON LogFormat = "json"
)

type DBConfig struct {
	Path         string
	ReadMaxConns int
}

type PasetoConfig struct {
	SecretKey       string
	Issuer          string
	Audience        string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

type Argon2Config struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
}

type StorageConfig struct {
	Backend   string
	LocalPath string
}

type Config struct {
	Name            string
	Domain          string
	Port            string
	Addr            string
	Env             Env
	LogFmt          LogFormat
	DBPath          string
	DBReadMaxConns  int
	Paseto          PasetoConfig
	Argon2          Argon2Config
	Store           StorageConfig
	CSRFSecret      string
	UploadMaxBytes  int64
	RateLimitLogin  int
	RateLimitWindow time.Duration
	DefaultTimezone      string
	StaticDir            string
	AnonUploadPassword   string
	AnonUploadSessionTTL time.Duration
	TrustedProxies       []string
	LoginMaxFailures     int
	AccountLockDuration  time.Duration
	RateLimitAnonUpload  int
}

func (c Config) DB() DBConfig {
	return DBConfig{Path: c.DBPath, ReadMaxConns: c.DBReadMaxConns}
}

func (c Config) IsProduction() bool { return c.Env == EnvProduction }

func (c Config) HTTPBaseURL() string {
	if c.Domain == "localhost" || c.Domain == "127.0.0.1" {
		return "http://localhost:" + c.Port
	}
	scheme := "https"
	if !c.IsProduction() {
		scheme = "http"
	}
	return scheme + "://" + c.Domain + ":" + c.Port
}

func Load() (Config, error) {
	_ = godotenv.Load()
	cfg := Config{
		Name:            getenv("APP_NAME", "GGBC"),
		Domain:          getenv("DOMAIN", "localhost"),
		Port:            getenv("PORT", "8080"),
		Env:             parseEnv(getenv("ENV", string(EnvDevelopment))),
		LogFmt:          parseLogFormat(getenv("LOG_FORMAT", string(LogFormatText))),
		DBPath:          getenv("DB_PATH", "./data/ggbc.db"),
		DBReadMaxConns:  getenvInt("DB_READ_MAX_CONNS", 25),
		CSRFSecret:      getenv("CSRF_SECRET", "change-me-csrf-secret-32-bytes!!"),
		UploadMaxBytes:  int64(getenvInt("UPLOAD_MAX_BYTES", 26214400)),
		RateLimitLogin:  getenvInt("RATE_LIMIT_LOGIN", 5),
		RateLimitWindow: getenvDuration("RATE_LIMIT_WINDOW", time.Minute),
		DefaultTimezone: getenv("DEFAULT_TIMEZONE", "Asia/Manila"),
		StaticDir:       "web/static",
		Paseto: PasetoConfig{
			SecretKey:       getenv("PASETO_SECRET_KEY", "change-me-dev-only-32-byte-key!!"),
			Issuer:          getenv("PASETO_ISSUER", "ggbc"),
			Audience:        getenv("PASETO_AUDIENCE", "ggbc-api"),
			AccessTokenTTL:  getenvDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
			RefreshTokenTTL: getenvDuration("REFRESH_TOKEN_TTL", 168*time.Hour),
		},
		Argon2: Argon2Config{
			Memory:      uint32(getenvInt("ARGON2_MEMORY", 65536)),
			Iterations:  uint32(getenvInt("ARGON2_ITERATIONS", 3)),
			Parallelism: uint8(getenvInt("ARGON2_PARALLELISM", 2)),
			SaltLength:  uint32(getenvInt("ARGON2_SALT_LENGTH", 16)),
			KeyLength:   uint32(getenvInt("ARGON2_KEY_LENGTH", 32)),
		},
		Store: StorageConfig{
			Backend:   getenv("STORAGE_BACKEND", "local"),
			LocalPath: getenv("STORAGE_LOCAL_PATH", "./data/uploads"),
		},
		AnonUploadPassword:   getenv("ANON_UPLOAD_PASSWORD", "changeme"),
		AnonUploadSessionTTL: getenvDuration("ANON_UPLOAD_SESSION_TTL", 24*time.Hour),
		TrustedProxies:       splitCSV(getenv("TRUSTED_PROXIES", "")),
		LoginMaxFailures:     getenvInt("LOGIN_MAX_FAILURES", 5),
		AccountLockDuration:  getenvDuration("ACCOUNT_LOCK_DURATION", 15*time.Minute),
		RateLimitAnonUpload:  getenvInt("RATE_LIMIT_ANON_UPLOAD", 10),
	}
	cfg.Addr = cfg.Domain + ":" + cfg.Port
	if cfg.Domain == "localhost" || cfg.Domain == "127.0.0.1" {
		cfg.Addr = ":" + cfg.Port
	}
	if len(cfg.Paseto.SecretKey) != 32 {
		return cfg, fmt.Errorf("PASETO_SECRET_KEY must be exactly 32 bytes")
	}
	return cfg, nil
}

func MaskSecret(s string) string {
	if len(s) <= 2 {
		return "***"
	}
	return s[:1] + stringsRepeat("*", len(s)-2) + s[len(s)-1:]
}

func stringsRepeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	out := make([]byte, 0, len(s)*n)
	for range n {
		out = append(out, s...)
	}
	return string(out)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func parseEnv(v string) Env {
	if v == string(EnvProduction) {
		return EnvProduction
	}
	return EnvDevelopment
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseLogFormat(v string) LogFormat {
	switch LogFormat(v) {
	case LogFormatDev, LogFormatJSON:
		return LogFormat(v)
	default:
		return LogFormatText
	}
}
