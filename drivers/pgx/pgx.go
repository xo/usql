// Package pgx defines and registers usql's PostgreSQL PGX driver.
//
// dburl opens pgx:// and postgres:// URLs with it, so it registers under both
// schemes. When the build has no pgx, internal gives the postgres scheme to
// the libpq driver. The redshift, cockroachdb, cratedb and questdb drivers
// register the same driver under their own names, through pgwire.
//
// See: https://github.com/jackc/pgx
// Tags: postgres
package pgx

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib" // DRIVER
	"github.com/xo/dburl"
	"github.com/xo/usql/drivers"
	"github.com/xo/usql/drivers/pgwire/pgshared"
	"github.com/xo/usql/text"
)

func init() {
	drivers.Register("pgx", Driver())
	drivers.Register("postgres", Driver())
}

// Driver returns the pgx driver. dburl opens a database that speaks the
// PostgreSQL protocol, such as CockroachDB, through pgx, which it names in
// URL.Driver, and usql registers this driver under that database's own name.
func Driver() drivers.Driver {
	return drivers.Driver{
		Open: func(ctx context.Context, u *dburl.URL, stdout, stderr func() io.Writer) (func(string, string) (*sql.DB, error), error) {
			return func(_, dsn string) (*sql.DB, error) {
				config, err := pgx.ParseConfig(dsn)
				if err != nil {
					return nil, err
				}
				config.OnNotice = func(_ *pgconn.PgConn, notice *pgconn.Notice) {
					out := stderr()
					fmt.Fprintln(out, notice.Severity+": ", notice.Message)
					if notice.Hint != "" {
						fmt.Fprintln(out, "HINT: ", notice.Hint)
					}
				}
				config.OnNotification = func(_ *pgconn.PgConn, notification *pgconn.Notification) {
					var payload string
					if notification.Payload != "" {
						payload = fmt.Sprintf(text.NotificationPayload, notification.Payload)
					}
					fmt.Fprintln(stdout(), fmt.Sprintf(text.NotificationReceived, notification.Channel, payload, notification.PID))
				}
				// pgx defaults to sslmode=prefer, so it needs none of the
				// retry of the lib/pq driver, which defaults to require.
				return stdlib.OpenDB(*config), nil
			}, nil
		},
		ColumnTypes: pgshared.Dest,
		ConnInfo:    connInfo,
		TxStatus:    txStatus,
		SessionZone: sessionZone,
		Err: func(err error) (string, string) {
			var e *pgconn.PgError
			if errors.As(err, &e) {
				return e.Code, e.Message
			}
			return "", err.Error()
		},
		// pgx prepares the statement unnamed, which describes its result
		// without running it, as psql's \gdesc does with PQdescribePrepared
		Describe: func(ctx context.Context, conn drivers.DB, query string) ([]drivers.ResultType, error) {
			var types []drivers.ResultType
			ok, err := drivers.Raw(ctx, conn, func(dc any) error {
				c, ok := dc.(*stdlib.Conn)
				if !ok {
					return drivers.ErrDescribeNotSupported
				}
				sd, err := c.Conn().Prepare(ctx, "", query)
				if err != nil {
					return err
				}
				for _, f := range sd.Fields {
					types = append(types, drivers.ResultType{Name: f.Name, OID: f.DataTypeOID, Modifier: f.TypeModifier})
				}
				return nil
			})
			if !ok {
				return nil, drivers.ErrDescribeNotSupported
			}
			return types, err
		},
		ErrVerbose: func(err error, query string) string {
			var e *pgconn.PgError
			if !errors.As(err, &e) {
				return ""
			}
			return pgshared.Verbose(pgshared.ErrorFields{
				Severity:         e.Severity,
				Code:             e.Code,
				Message:          e.Message,
				Detail:           e.Detail,
				Hint:             e.Hint,
				Position:         int(e.Position),
				InternalPosition: int(e.InternalPosition),
				InternalQuery:    e.InternalQuery,
				Where:            e.Where,
				SchemaName:       e.SchemaName,
				TableName:        e.TableName,
				ColumnName:       e.ColumnName,
				DataTypeName:     e.DataTypeName,
				ConstraintName:   e.ConstraintName,
				File:             e.File,
				Line:             int(e.Line),
				Routine:          e.Routine,
			}, query)
		},
		// class 28 is a refused authorization: PostgreSQL says 28P01, and Redshift
		// says 28000
		IsPasswordErr: func(err error) bool {
			var e *pgconn.PgError
			return errors.As(err, &e) && strings.HasPrefix(e.Code, "28")
		},
		// pgx copies through CopyFrom, on the connection that it holds
		Copy: func(ctx context.Context, db *sql.DB, rows *drivers.CopyRows, table drivers.CopyTable) (int64, error) {
			ident := pgx.Identifier{table.Name}
			if table.Schema != "" {
				ident = pgx.Identifier{table.Schema, table.Name}
			}
			conn, err := db.Conn(ctx)
			if err != nil {
				return 0, fmt.Errorf("getting a connection from the pool: %w", err)
			}
			defer conn.Close()
			var n int64
			err = conn.Raw(func(driverConn any) error {
				c, ok := driverConn.(*stdlib.Conn)
				if !ok {
					return fmt.Errorf("the connection is a %T, not a pgx connection", driverConn)
				}
				var err error
				n, err = c.Conn().CopyFrom(ctx, ident, table.Columns, rows)
				return err
			})
			return n, err
		},
		// pgx sends the rows of a COPY ... FROM STDIN with the CopyFrom of its
		// connection, which reads them from r as it sends them
		CopyFromStdin: func(ctx context.Context, conn drivers.DB, sqlstr string, r io.Reader) (int64, error) {
			var n int64
			raw, err := drivers.Raw(ctx, conn, func(dc any) error {
				c, ok := dc.(*stdlib.Conn)
				if !ok {
					return drivers.ErrCopyFromStdinNotSupported
				}
				tag, err := c.Conn().PgConn().CopyFrom(ctx, r, sqlstr)
				n = tag.RowsAffected()
				return err
			})
			if !raw {
				return 0, drivers.ErrCopyFromStdinNotSupported
			}
			return n, err
		},
	}
}

// txStatus returns the state of the transaction of a connection of pgx, from
// the status that the server sends with each ReadyForQuery, as libpq gives
// it to psql.
func txStatus(dc any) drivers.TxStatus {
	c, ok := dc.(*stdlib.Conn)
	if !ok {
		return drivers.TxUnknown
	}
	switch c.Conn().PgConn().TxStatus() {
	case 'I':
		return drivers.TxIdle
	case 'T':
		return drivers.TxActive
	case 'E':
		return drivers.TxFailed
	}
	return drivers.TxUnknown
}

// sessionZone returns the TimeZone of a connection of pgx. The server sends
// it when the connection starts, and again each time a statement such as SET
// TIME ZONE changes it. pgx gives a timestamp with a time zone in the zone of
// the machine, and psql prints it in this zone.
func sessionZone(dc any) string {
	c, ok := dc.(*stdlib.Conn)
	if !ok {
		return ""
	}
	return c.Conn().PgConn().ParameterStatus("TimeZone")
}

// connInfo returns what psql's \conninfo shows about a connection of pgx: the
// connection of the session, or one connection of a pool. It reads nothing
// inside a transaction.
func connInfo(ctx context.Context, db drivers.DB) ([][2]string, error) {
	var info [][2]string
	_, err := drivers.Raw(ctx, db, func(dc any) error {
		c, ok := dc.(*stdlib.Conn)
		if !ok {
			return nil
		}
		pc := c.Conn().PgConn()
		_, ssl := pc.Conn().(*tls.Conn)
		info = [][2]string{
			{"Backend PID", strconv.FormatUint(uint64(pc.PID()), 10)},
			{"SSL Connection", strconv.FormatBool(ssl)},
			{"Superuser", pc.ParameterStatus("is_superuser")},
			{"Hot Standby", pc.ParameterStatus("in_hot_standby")},
		}
		return nil
	})
	return info, err
}
