// Package libpq defines and registers usql's PostgreSQL lib/pq driver.
//
// It registers as pq, the scheme that dburl gives pq:// and libpq:// URLs.
// lib/pq itself registers as postgres in database/sql, which is the driver
// dburl opens. postgres:// URLs go to the pgx driver, and to this driver when
// the build has no pgx.
//
// See: https://github.com/lib/pq
package libpq

import (
	"bufio"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/lib/pq" // DRIVER
	"github.com/xo/dburl"
	"github.com/xo/usql/drivers"
	"github.com/xo/usql/drivers/pgwire/pgshared"
	"github.com/xo/usql/env"
	"github.com/xo/usql/text"
)

func init() {
	drivers.Register("pq", Driver())
}

// Driver returns the lib/pq driver. A database that speaks the PostgreSQL
// protocol, such as Redshift, uses it through pgwire when the build has no
// pgx.
func Driver() drivers.Driver {
	openConn := func(stdout, stderr func() io.Writer, dsn string) (*sql.DB, error) {
		conn, err := pq.NewConnector(dsn)
		if err != nil {
			return nil, err
		}
		noticeConn := pq.ConnectorWithNoticeHandler(conn, func(notice *pq.Error) {
			out := stderr()
			fmt.Fprintln(out, notice.Severity+": ", notice.Message)
			if notice.Hint != "" {
				fmt.Fprintln(out, "HINT: ", notice.Hint)
			}
		})
		notificationConn := pq.ConnectorWithNotificationHandler(noticeConn, func(notification *pq.Notification) {
			var payload string
			if notification.Extra != "" {
				payload = fmt.Sprintf(text.NotificationPayload, notification.Extra)
			}
			fmt.Fprintln(stdout(), fmt.Sprintf(text.NotificationReceived, notification.Channel, payload, notification.BePid))
		})
		return sql.OpenDB(notificationConn), nil
	}
	return drivers.Driver{
		ColumnTypes: pgshared.Dest,
		Open: func(ctx context.Context, u *dburl.URL, stdout, stderr func() io.Writer) (func(string, string) (*sql.DB, error), error) {
			return func(_, dsn string) (*sql.DB, error) {
				conn, err := openConn(stdout, stderr, dsn)
				if err != nil {
					return nil, err
				}
				// special retry handling case, since there's no lib/pq retry mode
				if env.Setting("sslmode") == "retry" && !u.Query().Has("sslmode") {
					switch err = conn.PingContext(ctx); {
					case errors.Is(err, pq.ErrSSLNotSupported):
						s := "sslmode=disable " + dsn
						conn, err = openConn(stdout, stderr, s)
						if err != nil {
							return nil, err
						}
						u.DSN = s
					case err != nil:
						return nil, err
					}
				}
				return conn, nil
			}, nil
		},
		Err: func(err error) (string, string) {
			if e, ok := err.(*pq.Error); ok {
				return string(e.Code), e.Message
			}
			return "", err.Error()
		},
		ErrVerbose: func(err error, query string) string {
			var e *pq.Error
			if !errors.As(err, &e) {
				return ""
			}
			number := func(s string) int {
				n, _ := strconv.Atoi(s)
				return n
			}
			return pgshared.Verbose(pgshared.ErrorFields{
				Severity:         e.Severity,
				Code:             string(e.Code),
				Message:          e.Message,
				Detail:           e.Detail,
				Hint:             e.Hint,
				Position:         number(e.Position),
				InternalPosition: number(e.InternalPosition),
				InternalQuery:    e.InternalQuery,
				Where:            e.Where,
				SchemaName:       e.Schema,
				TableName:        e.Table,
				ColumnName:       e.Column,
				DataTypeName:     e.DataTypeName,
				ConstraintName:   e.Constraint,
				File:             e.File,
				Line:             number(e.Line),
				Routine:          e.Routine,
			}, query)
		},
		IsPasswordErr: func(err error) bool {
			if e, ok := err.(*pq.Error); ok {
				return e.Code.Name() == "invalid_password"
			}
			return false
		},
		// lib/pq copies through a prepared COPY statement, which takes a row for
		// each Exec, and an Exec with no arguments ends the stream
		Copy: func(ctx context.Context, db *sql.DB, rows *sql.Rows, table string) (int64, error) {
			schema, name, columns, err := drivers.CopyTarget(ctx, db, table)
			if err != nil {
				return 0, err
			}
			target := pq.QuoteIdentifier(name)
			if schema != "" {
				target = pq.QuoteIdentifier(schema) + "." + target
			}
			quoted := make([]string, len(columns))
			for i, c := range columns {
				quoted[i] = pq.QuoteIdentifier(c)
			}
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				return 0, fmt.Errorf("failed to begin transaction: %w", err)
			}
			defer tx.Rollback()
			stmt, err := tx.PrepareContext(ctx, "COPY "+target+" ("+strings.Join(quoted, ", ")+") FROM STDIN")
			if err != nil {
				return 0, fmt.Errorf("failed to prepare copy: %w", err)
			}
			defer stmt.Close()
			types, err := rows.ColumnTypes()
			if err != nil {
				return 0, fmt.Errorf("failed to fetch source column types: %w", err)
			}
			src := drivers.NewCopyRows(rows, len(columns))
			for src.Next() {
				values, err := src.Values()
				if err != nil {
					return 0, err
				}
				// lib/pq reads most types as bytes, which a copy writes as bytea
				for i, v := range values {
					if b, ok := v.([]byte); ok && types[i].DatabaseTypeName() != "BYTEA" {
						values[i] = string(b)
					}
				}
				if _, err := stmt.ExecContext(ctx, values...); err != nil {
					return 0, fmt.Errorf("failed to exec copy: %w", err)
				}
			}
			if err := src.Err(); err != nil {
				return 0, err
			}
			res, err := stmt.ExecContext(ctx)
			if err != nil {
				return 0, fmt.Errorf("failed to end copy: %w", err)
			}
			n, err := res.RowsAffected()
			if err != nil {
				return 0, fmt.Errorf("failed to check rows affected: %w", err)
			}
			if err := tx.Commit(); err != nil {
				return n, fmt.Errorf("failed to commit transaction: %w", err)
			}
			return n, nil
		},
		// lib/pq sends the rows of a COPY ... FROM STDIN one line at a time,
		// through the statement that it prepares for the copy
		CopyFromStdin: func(ctx context.Context, conn drivers.DB, sqlstr string, r io.Reader) (int64, bool, error) {
			ok, err := pgshared.CopyFromStdin(sqlstr)
			if !ok || err != nil {
				return 0, ok, err
			}
			var n int64
			raw, err := drivers.Raw(ctx, conn, func(dc any) error {
				var err error
				n, err = copyFromStdin(ctx, dc, sqlstr, r)
				return err
			})
			if !raw {
				return 0, true, drivers.ErrCopyFromStdinNotSupported
			}
			return n, true, err
		},
	}
}

// copyNeedsTransaction is the text of the error of lib/pq when it prepares a
// COPY outside a transaction. lib/pq does not export the error.
const copyNeedsTransaction = "pq: COPY is only allowed inside a transaction"

// copyFromStdin sends the rows that r gives to sqlstr, a COPY ... FROM STDIN,
// on dc, a connection of lib/pq. lib/pq prepares a COPY only inside a
// transaction, so on a connection that is not in one, the copy runs in a
// transaction of its own. It returns the number of rows copied.
func copyFromStdin(ctx context.Context, dc any, sqlstr string, r io.Reader) (int64, error) {
	c, ok := dc.(driver.Conn)
	if !ok {
		return 0, drivers.ErrCopyFromStdinNotSupported
	}
	stmt, err := c.Prepare(sqlstr)
	switch {
	case err == nil:
		return sendRows(ctx, stmt, r)
	case err.Error() != copyNeedsTransaction:
		return 0, err
	}
	tx, err := c.Begin()
	if err != nil {
		return 0, err
	}
	// lib/pq marks the connection bad on a rollback after a commit, so
	// only a copy that fails rolls back
	if stmt, err = c.Prepare(sqlstr); err != nil {
		_ = tx.Rollback()
		return 0, err
	}
	n, err := sendRows(ctx, stmt, r)
	if err != nil {
		_ = tx.Rollback()
		return 0, err
	}
	return n, tx.Commit()
}

// sendRows sends the rows that r gives to stmt, a COPY ... FROM STDIN that
// lib/pq prepared, and ends the copy. It returns the number of rows copied.
func sendRows(ctx context.Context, stmt driver.Stmt, r io.Reader) (int64, error) {
	defer stmt.Close()
	// lib/pq takes one row at a time, and writes its line end
	data, ok := stmt.(interface {
		CopyData(ctx context.Context, line string) (driver.Result, error)
	})
	if !ok {
		return 0, drivers.ErrCopyFromStdinNotSupported
	}
	rows := bufio.NewReader(r)
	for {
		line, err := rows.ReadString('\n')
		if line != "" {
			if _, err := data.CopyData(ctx, strings.TrimSuffix(line, "\n")); err != nil {
				return 0, err
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, err
		}
	}
	// an Exec with no arguments ends the rows, and returns the count
	res, err := stmt.Exec(nil)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
