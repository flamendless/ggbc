package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/db"

	_ "github.com/mattn/go-sqlite3"
)

type DBMode string

const (
	DBModeRO DBMode = "ro"
	DBModeRW DBMode = "rw"
)

type IService interface {
	Health() map[string]string
	Close() error
	Queries() *db.Queries
	SQLDB() *sql.DB
}

type service struct {
	db      *sql.DB
	queries *db.Queries
}

func (s *service) Queries() *db.Queries { return s.queries }
func (s *service) SQLDB() *sql.DB       { return s.db }

var (
	mu           sync.Mutex
	dbInstanceRO IService
	dbInstanceRW IService
)

func New(cfg config.DBConfig, mode DBMode) (IService, error) {
	mu.Lock()
	defer mu.Unlock()

	switch mode {
	case DBModeRO:
		if dbInstanceRO != nil {
			return dbInstanceRO, nil
		}
	case DBModeRW:
		if dbInstanceRW != nil {
			return dbInstanceRW, nil
		}
	default:
		return nil, fmt.Errorf("unknown db mode: %s", mode)
	}

	dsn := cfg.Path + "?_foreign_keys=on&_journal_mode=WAL&mode=" + string(mode)
	sqlDB, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	switch mode {
	case DBModeRO:
		sqlDB.SetMaxOpenConns(cfg.ReadMaxConns)
	case DBModeRW:
		sqlDB.SetMaxOpenConns(1)
		if _, err := sqlDB.Exec("PRAGMA foreign_keys = ON"); err != nil {
			_ = sqlDB.Close()
			return nil, err
		}
		if _, err := sqlDB.Exec("PRAGMA journal_mode = WAL"); err != nil {
			_ = sqlDB.Close()
			return nil, err
		}
	}

	svc := &service{db: sqlDB, queries: db.New(sqlDB)}
	slog.Info("database initialized", slog.String("mode", string(mode)), slog.String("path", cfg.Path))

	switch mode {
	case DBModeRO:
		dbInstanceRO = svc
	case DBModeRW:
		dbInstanceRW = svc
	}
	return svc, nil
}

func (s *service) Health() map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	stats := map[string]string{"status": "up"}
	if err := s.db.PingContext(ctx); err != nil {
		stats["status"] = "down"
		stats["error"] = err.Error()
		return stats
	}
	dbStats := s.db.Stats()
	stats["open_connections"] = strconv.Itoa(dbStats.OpenConnections)
	return stats
}

func (s *service) Close() error {
	mu.Lock()
	defer mu.Unlock()
	if s == dbInstanceRO {
		dbInstanceRO = nil
	}
	if s == dbInstanceRW {
		dbInstanceRW = nil
	}
	return s.db.Close()
}

var _ IService = (*service)(nil)
