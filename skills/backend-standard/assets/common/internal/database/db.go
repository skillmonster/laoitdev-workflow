// Package database opens and configures the MySQL connection pool.
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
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

// safeText lists the MySQL errors whose text names only schema or locks. The text of any other one
// may quote a stored or submitted value ("Duplicate entry 'mali@example.com' for key ...").
var safeText = map[uint16]bool{
	1048: true, // column cannot be null
	1054: true, // unknown column
	1146: true, // table does not exist
	1205: true, // lock wait timeout
	1213: true, // deadlock
	1364: true, // no default value
	1406: true, // data too long for column
	1451: true, // foreign key: parent row in use
	1452: true, // foreign key: no parent row
}

// ErrInfo describes a driver error for the log without the row values its text can carry; ok is
// false when err is not one. utils.ErrField is the caller.
func ErrInfo(err error) (code, constraint, text string, ok bool) {
	var me *mysql.MySQLError
	if !errors.As(err, &me) {
		return "", "", "", false
	}
	code = strconv.Itoa(int(me.Number))
	text = "mysql error " + code
	if safeText[me.Number] {
		text = me.Message
	}
	if me.Number == 1062 { // the key name follows the value, so take the last match
		if i := strings.LastIndex(me.Message, " for key '"); i >= 0 {
			constraint = strings.TrimSuffix(me.Message[i+len(" for key '"):], "'")
		}
	}
	return code, constraint, text, true
}
