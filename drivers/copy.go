package drivers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/xo/dbimp"
	"github.com/xo/dbmeta"
	dbdump "github.com/xo/dbmeta/dump"
	"github.com/xo/dburl"
	"github.com/xo/usql/text"
)

// CopyTable is the table that \copy fills. Schema and Name are the names that
// the catalog holds, without quotes. Columns are the columns that the copy
// fills, in the order of the columns of the query.
type CopyTable struct {
	Schema  string
	Name    string
	Columns []string
}

// ErrCopyNotModeled is the error for a \copy into a database that dbmeta has
// no model for, or whose model cannot read a table or write its INSERT. The
// maintainer decided on 2026-11-29 that \copy refuses such a database (W29).
type ErrCopyNotModeled struct {
	// Database is the name of the driver of the target, such as csvq.
	Database string
	// Err is the reason that dbmeta gives.
	Err error
}

// Error satisfies the error interface.
func (e *ErrCopyNotModeled) Error() string {
	return fmt.Sprintf("cannot copy into %s: dbmeta has no model that reads and fills its tables: %v", e.Database, e.Err)
}

// Unwrap returns the reason that dbmeta gives.
func (e *ErrCopyNotModeled) Unwrap() error {
	return e.Err
}

// ErrBadCopyTarget is the error for a target of \copy that is not a table
// with an optional list of columns.
var ErrBadCopyTarget = errors.New("the target of \\copy is not TABLE or TABLE(COLUMN, ...)")

// Copy runs query on the database of src, and copies its rows into table, a
// table of the database of dst such as books, app.books or books(id, title).
// It returns the number of rows that it copied.
//
// dbmeta finds the table as the database finds it, reads it, and writes each
// INSERT, as it does for \dump. It reads each value by the rules of the driver
// of src, and converts it to the type of its column. A driver of dst with a
// Copy hook sends the converted rows its own way.
//
// The rows go in batches, and each batch commits alone, so a copy that fails
// keeps the batches before it, and the number returned counts them.
func Copy(ctx context.Context, src, dst *dburl.URL, stdout, stderr func() io.Writer, query, table string) (int64, error) {
	d, ok := drivers[dst.SchemeName]
	if !ok {
		return 0, WrapErr(dst.SchemeName, text.ErrDriverNotAvailable)
	}
	if err := copyModeled(dst); err != nil {
		return 0, err
	}
	sdb, err := Open(ctx, src, stdout, stderr)
	if err != nil {
		return 0, err
	}
	defer sdb.Close()
	ddb, err := Open(ctx, dst, stdout, stderr)
	if err != nil {
		return 0, err
	}
	defer ddb.Close()
	m, err := Meta(ctx, dst, ddb)
	if err != nil {
		return 0, err
	}
	// One connection reads the table, sets the session and runs each INSERT,
	// because a setting of the session holds on its connection only.
	conn, err := ddb.Conn(ctx)
	if err != nil {
		return 0, fmt.Errorf("getting a connection to %s: %w", dst.SchemeName, err)
	}
	defer conn.Close()
	l, target, err := copyLoader(ctx, m, conn, dbmeta.Dialect(src.Dialect), table)
	if err != nil {
		return 0, fmt.Errorf("copying into %s: %w", table, err)
	}
	// The query runs on one connection too, after the statements that set the
	// session in which the loader reads the values, such as the UTC time zone
	// of MySQL.
	sconn, err := sdb.Conn(ctx)
	if err != nil {
		return 0, fmt.Errorf("getting a connection to %s: %w", src.SchemeName, err)
	}
	defer sconn.Close()
	for _, stmt := range l.SourceSession() {
		if _, err := sconn.ExecContext(ctx, stmt); err != nil {
			return 0, fmt.Errorf("setting the session of the source with %q: %w", stmt, err)
		}
	}
	rows, err := sconn.QueryContext(ctx, query)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return 0, fmt.Errorf("reading the columns of the query: %w", err)
	}
	if len(cols) != len(target.Columns) {
		return 0, fmt.Errorf("the query gives %d columns, and the copy into %s fills %d: %s",
			len(cols), target.Name, len(target.Columns), strings.Join(target.Columns, ", "))
	}
	r := newCopyRows(rows, l)
	if d.Copy != nil {
		// The hook takes a connection of its own from the pool.
		_ = conn.Close()
		return d.Copy(ctx, ddb, r, target)
	}
	return copyInsert(ctx, conn, l, r)
}

// copyModeled returns an error when dbmeta cannot read a table of the
// database of u, or cannot bind the values of an INSERT for it. It asks no
// server.
func copyModeled(u *dburl.URL) error {
	c := dbdump.Support(dbmeta.Dialect(u.Dialect))
	switch {
	case !c.Source:
		return &ErrCopyNotModeled{Database: u.SchemeName, Err: c.SourceWhy}
	case !c.Load:
		return &ErrCopyNotModeled{Database: u.SchemeName, Err: c.LoadWhy}
	}
	return nil
}

// copyInsert copies the rows with the INSERT of the loader, a batch at a
// time. Each INSERT runs alone, outside a transaction, so each batch commits
// as it runs. The maintainer decided on 2026-11-08 that \copy commits after
// each batch (W77).
func copyInsert(ctx context.Context, conn *sql.Conn, l *dbdump.Loader, src *CopyRows) (int64, error) {
	for _, stmt := range l.TargetSession() {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return 0, fmt.Errorf("setting the session of the target with %q: %w", stmt, err)
		}
	}
	if stmt := l.Prologue(); stmt != "" {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return 0, fmt.Errorf("preparing the table for the copy: %w", err)
		}
	}
	size := l.BatchSize()
	// full is the INSERT of a whole batch, which is prepared once.
	var full *sql.Stmt
	defer func() {
		if full != nil {
			_ = full.Close()
		}
	}()
	var n, count int64
	args := make([]any, 0, size*len(l.Columns()))
	flush := func() error {
		var res sql.Result
		var err error
		if count == int64(size) {
			if full == nil {
				if full, err = conn.PrepareContext(ctx, l.InsertArgs(size)); err != nil {
					return err
				}
			}
			res, err = full.ExecContext(ctx, args...)
		} else {
			res, err = conn.ExecContext(ctx, l.InsertArgs(int(count)), args...)
		}
		if err != nil {
			return err
		}
		affected, err := res.RowsAffected()
		switch {
		case errors.Is(err, dbimp.ErrNotSupported):
			// The server gives no count, and the batch is its rows.
			affected = count
		case err != nil:
			return fmt.Errorf("reading the number of rows inserted: %w", err)
		}
		n += affected
		args, count = args[:0], 0
		return nil
	}
	for src.Next() {
		row, err := src.Values()
		if err != nil {
			return n, err
		}
		args, count = append(args, row...), count+1
		if count == int64(size) {
			if err := flush(); err != nil {
				return n, fmt.Errorf("copying the rows after row %d: %w", n, err)
			}
		}
	}
	if err := src.Err(); err != nil {
		return n, err
	}
	if count > 0 {
		if err := flush(); err != nil {
			return n, fmt.Errorf("copying the rows after row %d: %w", n, err)
		}
	}
	if stmt := l.Epilogue(); stmt != "" {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return n, fmt.Errorf("ending the copy: %w", err)
		}
	}
	return n, nil
}

// copyLoader finds the table that \copy fills, reads it with dbmeta, as \dump
// reads a table, and returns the loader of its rows. from is the dialect of
// the driver that gives the values. spec is the table as the user wrote it,
// such as books, app.books, [dbo].[books] or books(id, title). dbmeta splits
// and folds each name as the database reads it.
func copyLoader(ctx context.Context, m *dbmeta.Meta, q dbmeta.Queryer, from dbmeta.Dialect, spec string) (*dbdump.Loader, CopyTable, error) {
	d := m.Dialect()
	table, list, err := splitCopyTarget(d, spec)
	if err != nil {
		return nil, CopyTable{}, err
	}
	schema, name, err := copyTableName(d, table)
	if err != nil {
		return nil, CopyTable{}, err
	}
	if schema, name, err = dbdump.ResolveTable(ctx, m, q, schema, name); err != nil {
		return nil, CopyTable{}, fmt.Errorf("finding the table: %w", err)
	}
	snap, err := dbdump.ReadTable(ctx, m, q, schema, name)
	if err != nil {
		return nil, CopyTable{}, err
	}
	l, err := dbdump.NewTargetLoader(snap, schema, name, from, dbdump.Policy{})
	if err != nil {
		return nil, CopyTable{}, fmt.Errorf("preparing the copy into %s.%s: %w", schema, name, err)
	}
	if len(list) > 0 {
		named := make([]string, len(list))
		for i, c := range list {
			parts, err := d.SplitIdentifier(c)
			switch {
			case err != nil:
				return nil, CopyTable{}, fmt.Errorf("%w: %w", ErrBadCopyTarget, err)
			case len(parts) != 1 || parts[0] == "":
				return nil, CopyTable{}, fmt.Errorf("%w: %q is not the name of a column", ErrBadCopyTarget, c)
			}
			named[i] = parts[0]
		}
		if l, err = l.WithColumns(named...); err != nil {
			return nil, CopyTable{}, err
		}
	}
	return l, CopyTable{Schema: schema, Name: name, Columns: l.Columns()}, nil
}

// copyTableName splits the table of the target of \copy, such as app.books,
// with [dbmeta.Dialect.SplitIdentifier], and returns the schema and the name
// that the catalog holds. The schema is empty when the table has no schema.
// A table with more than a schema and a name is refused, as is an empty part,
// such as the schema of .books or of SQL Server's db..books.
func copyTableName(d dbmeta.Dialect, table string) (string, string, error) {
	parts, err := d.SplitIdentifier(table)
	switch {
	case err != nil:
		return "", "", fmt.Errorf("%w: %w", ErrBadCopyTarget, err)
	case len(parts) > 2:
		return "", "", fmt.Errorf("%w: %q has more than a schema and a name", ErrBadCopyTarget, table)
	case slices.Contains(parts, ""):
		return "", "", fmt.Errorf("%w: %q has an empty part", ErrBadCopyTarget, table)
	case len(parts) == 2:
		return parts[0], parts[1], nil
	}
	return "", parts[0], nil
}

// splitCopyTarget splits the target of \copy, such as app.books(id, title),
// into the table and the names of its list of columns. Each name keeps its
// quotes, so that dbmeta can split and fold it. A comma or a parenthesis
// between the quotes of a name of d is part of the name: double quotes,
// backticks, and brackets where d writes them.
func splitCopyTarget(d dbmeta.Dialect, spec string) (string, []string, error) {
	syn, _ := d.Syntax()
	spec = strings.TrimSpace(spec)
	parts, open := splitQuoted(spec, '(', syn.Brackets)
	if !open {
		return spec, nil, nil
	}
	table, rest := strings.TrimSpace(parts[0]), parts[1]
	inner, ok := strings.CutSuffix(strings.TrimSpace(rest), ")")
	if !ok || table == "" {
		return "", nil, fmt.Errorf("%w: %q", ErrBadCopyTarget, spec)
	}
	names, _ := splitQuoted(inner, ',', syn.Brackets)
	for i, c := range names {
		if names[i] = strings.TrimSpace(c); names[i] == "" {
			return "", nil, fmt.Errorf("%w: %q", ErrBadCopyTarget, spec)
		}
	}
	return table, names, nil
}

// splitQuoted splits s at each sep that is outside double quotes, backticks,
// and brackets when brackets is set, and reports whether it found one. A '('
// splits once only.
func splitQuoted(s string, sep byte, brackets bool) ([]string, bool) {
	var parts []string
	var end byte
	start := 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case end != 0:
			switch {
			case c == end && i+1 < len(s) && s[i+1] == end:
				// a doubled quote is a quote in the name
				i++
			case c == end:
				end = 0
			}
		case c == '"' || c == '`':
			end = c
		case c == '[' && brackets:
			end = ']'
		case c == sep:
			parts = append(parts, s[start:i])
			start = i + 1
			if sep == '(' {
				return append(parts, s[start:]), true
			}
		}
	}
	return append(parts, s[start:]), len(parts) > 0
}

// CopyRows gives the rows of the query of \copy, with each value converted by
// dbmeta's loader to the type of its column. It satisfies pgx's
// CopyFromSource.
type CopyRows struct {
	rows   *sql.Rows
	loader *dbdump.Loader
	values []any
	// n is the number of the current row, from 1.
	n int64
}

// newCopyRows returns the CopyRows of rows, which l converts.
func newCopyRows(rows *sql.Rows, l *dbdump.Loader) *CopyRows {
	r := &CopyRows{rows: rows, loader: l, values: make([]any, len(l.Columns()))}
	for i := range r.values {
		r.values[i] = new(any)
	}
	return r
}

// Next advances to the next row.
func (r *CopyRows) Next() bool {
	if !r.rows.Next() {
		return false
	}
	r.n++
	return true
}

// Values returns the values of the current row, converted to the types of
// the columns of the table.
func (r *CopyRows) Values() ([]any, error) {
	if err := r.rows.Scan(r.values...); err != nil {
		return nil, fmt.Errorf("scanning row %d of the query: %w", r.n, err)
	}
	row := make([]any, len(r.values))
	for i, v := range r.values {
		row[i] = *(v.(*any))
	}
	args, err := r.loader.Args([][]any{row})
	if err != nil {
		return nil, fmt.Errorf("converting row %d of the query: %w", r.n, err)
	}
	return args, nil
}

// Err returns the error of the rows.
func (r *CopyRows) Err() error {
	return r.rows.Err()
}

// ErrCopyFromStdinNotSupported is the error when the driver or the connection
// cannot send the rows of a COPY ... FROM STDIN, as inside a transaction of
// \begin that does not run on the connection of the session.
var ErrCopyFromStdinNotSupported = errors.New("COPY FROM STDIN is not supported on this connection")

// CopyFromStdin runs sqlstr when the dialect of u says that it reads its rows
// from the client, as COPY ... FROM STDIN does in PostgreSQL, and sends it the
// rows that r gives. It returns the number of rows copied, and reports whether
// sqlstr was such a statement. dbmeta decides, so a COPY joined to another
// statement fails with dbmeta.ErrCopyFromStdinNotAlone, and a driver with no
// CopyFromStdin fails instead of waiting for rows that never come. conn is the
// connection of the session.
func CopyFromStdin(ctx context.Context, u *dburl.URL, conn DB, sqlstr string, r io.Reader) (int64, bool, error) {
	switch ok, err := dbmeta.Dialect(u.Dialect).CopyFromStdin(sqlstr); {
	case !ok:
		return 0, false, nil
	case err != nil:
		return 0, true, err
	}
	d, ok := drivers[u.SchemeName]
	if !ok || d.CopyFromStdin == nil {
		return 0, true, ErrCopyFromStdinNotSupported
	}
	n, err := d.CopyFromStdin(ctx, conn, sqlstr, r)
	return n, true, err
}
