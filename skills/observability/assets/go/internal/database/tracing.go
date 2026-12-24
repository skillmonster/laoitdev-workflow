package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"

	"github.com/XSAM/otelsql"
	"go.opentelemetry.io/otel/attribute"
)

// openTraced replaces sql.Open in Connect when AGENTS.md lists `traces`: one span per query with the
// placeholder SQL. A failed query gets the driver code and constraint, never the error text, which
// can quote row values; so the DB span is not marked as an error, the request span is.
func openTraced(driverName, dsn string) (*sql.DB, error) {
	system := map[string]string{"mysql": "mysql", "pgx": "postgresql"}[driverName]
	return otelsql.Open(driverName, dsn,
		otelsql.WithAttributes(attribute.String("db.system.name", system)),
		otelsql.WithSpanNameFormatter(func(_ context.Context, method otelsql.Method, query string) string {
			if verb, _, _ := strings.Cut(strings.TrimSpace(query), " "); verb != "" {
				return verb // SELECT, INSERT; the statement itself is in db.query.text
			}
			return string(method)
		}),
		otelsql.WithSpanOptions(otelsql.SpanOptions{
			RecordError:          func(error) bool { return false },
			OmitConnResetSession: true,
			OmitConnPrepare:      true,
			OmitRows:             true,
			OmitConnectorConnect: true,
			// The MySQL driver answers a query with arguments by asking for a prepared statement, which
			// gets its own span; the first attempt is noise.
			SpanFilter: func(_ context.Context, method otelsql.Method, _ string, args []driver.NamedValue) bool {
				return system != "mysql" || len(args) == 0 || (method != otelsql.MethodConnQuery && method != otelsql.MethodConnExec)
			},
		}),
		otelsql.WithSpanErrorAttributesGetter(func(err error) []attribute.KeyValue {
			if errors.Is(err, driver.ErrSkip) { // the driver asks for a prepared statement; not a failure
				return nil
			}
			code, constraint, _, ok := ErrInfo(err)
			if !ok {
				return []attribute.KeyValue{attribute.String("error.type", fmt.Sprintf("%T", err))}
			}
			attrs := []attribute.KeyValue{attribute.String("error.type", code)}
			if constraint != "" {
				attrs = append(attrs, attribute.String("db.constraint", constraint))
			}
			return attrs
		}),
	)
}
