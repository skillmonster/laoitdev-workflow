// Package database opens and configures the PostgreSQL connection pool.
// Postgres projects copy this file as internal/database/db.go instead of the MySQL db.go.
package database

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"{module}/internal/config"
)

// Connect opens the pgx pool and verifies it with a ping. Connecting has a timeout, and the server
// cancels a statement that runs longer than DBIOTimeout (statement_timeout), so neither a silent
// database nor one bad query holds a connection forever.
func Connect(cfg *config.Config) (*pgxpool.Pool, error) {
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:     net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:     cfg.DBName,
		RawQuery: url.Values{"sslmode": {cfg.DBSSLMode}}.Encode(),
	}
	pc, err := pgxpool.ParseConfig(dsn.String())
	if err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}
	pc.ConnConfig.ConnectTimeout = cfg.DBDialTimeout
	// PgBouncer refuses statement_timeout here: see references/pgx.md of backend-postgres.
	pc.ConnConfig.RuntimeParams["timezone"] = "UTC"
	pc.ConnConfig.RuntimeParams["statement_timeout"] = strconv.FormatInt(cfg.DBIOTimeout.Milliseconds(), 10)
	pc.AfterConnect = func(_ context.Context, c *pgx.Conn) error { // else pgx scans a timestamptz into the server's local zone
		utc := &pgtype.Type{Name: "timestamptz", OID: pgtype.TimestamptzOID, Codec: &pgtype.TimestamptzCodec{ScanLocation: time.UTC}}
		c.TypeMap().RegisterType(utc)
		c.TypeMap().RegisterType(&pgtype.Type{Name: "_timestamptz", OID: pgtype.TimestamptzArrayOID, Codec: &pgtype.ArrayCodec{ElementType: utc}})
		return nil
	}
	pc.MaxConns = int32(cfg.DBMaxOpenConns) // DBMaxIdleConns is MySQL only: pgxpool closes idle ones by age
	pc.MaxConnLifetime = cfg.DBConnMaxLifetime
	pc.PingTimeout = cfg.DBDialTimeout

	ctx, cancel := context.WithTimeout(context.Background(), cfg.DBDialTimeout)
	defer cancel()
	db, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	if err := db.Ping(ctx); err != nil {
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
