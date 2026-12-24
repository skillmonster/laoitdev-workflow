// Package database opens and configures the PostgreSQL connection pool.
// Postgres projects copy this file as internal/database/db.go instead of the MySQL db.go.
package database

import (
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver

	"{module}/internal/config"
)

// Connect opens a pooled *sql.DB and verifies it with a ping.
func Connect(cfg *config.Config) (*sql.DB, error) {
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:     net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:     cfg.DBName,
		RawQuery: url.Values{"sslmode": {cfg.DBSSLMode}, "timezone": {"UTC"}}.Encode(),
	}

	db, err := sql.Open("pgx", dsn.String())
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetConnMaxLifetime(cfg.DBConnMaxLifetime)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return db, nil
}

// ErrInfo describes a driver error for the log without the row values its text can carry; ok is
// false when err is not one. utils.ErrField is the caller. The detail ("Key (email)=(...) already
// exists") is never read; the message quotes a value only in class 22 (data exception) and in a
// RAISE of our own (class P0).
func ErrInfo(err error) (code, constraint, text string, ok bool) {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) {
		return "", "", "", false
	}
	text = pe.Message
	if strings.HasPrefix(pe.Code, "22") || strings.HasPrefix(pe.Code, "P0") {
		text = "postgres error " + pe.Code
	}
	return pe.Code, pe.ConstraintName, text, true
}
