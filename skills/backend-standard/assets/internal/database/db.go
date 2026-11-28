// Package database opens and configures the MySQL connection pool.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"

	"{module}/internal/config"
)

// Connect opens a pooled *sql.DB and verifies it with a ping. Dial, read and write have timeouts,
// so an unreachable or stuck server fails a request instead of hanging it.
func Connect(cfg *config.Config) (*sql.DB, error) {
	// FormatDSN escapes a password with special characters, which Sprintf would not.
	mc := mysql.NewConfig()
	mc.User = cfg.DBUser
	mc.Passwd = cfg.DBPassword
	mc.Net = "tcp"
	mc.Addr = cfg.DBHost + ":" + cfg.DBPort
	mc.DBName = cfg.DBName
	mc.ParseTime = true
	mc.Loc = time.UTC
	// Connection collation only; a UNIQUE text column picks its own collation in the migration
	// (backend-mysql: utf8mb4_unicode_ci equates Cafe/Café, Lao tone marks and all emoji).
	mc.Collation = "utf8mb4_unicode_ci"
	mc.ClientFoundRows = true // UPDATE reports matched rows, so 0 affected means "no such id", not "nothing changed"
	mc.Timeout = cfg.DBDialTimeout
	mc.ReadTimeout = cfg.DBIOTimeout
	mc.WriteTimeout = cfg.DBIOTimeout
	mc.Params = map[string]string{"time_zone": "'+00:00'"} // TIMESTAMP columns are read and written in UTC

	db, err := sql.Open("mysql", mc.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetConnMaxLifetime(cfg.DBConnMaxLifetime)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.DBDialTimeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	return db, nil
}
