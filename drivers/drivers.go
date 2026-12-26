// Package drivers handles the registration, default implementation, and
// handles hooks for usql database drivers.
package drivers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode"

	"github.com/xo/dbimp"
	"github.com/xo/dbmeta"
	"github.com/xo/dburl"
	"github.com/xo/transit"
	"github.com/xo/usql/feed"
	"github.com/xo/usql/text"
)

// DB is the common interface for database operations, compatible with
// database/sql.DB and database/sql.Tx.
type DB interface {
	Exec(string, ...interface{}) (sql.Result, error)
	ExecContext(context.Context, string, ...interface{}) (sql.Result, error)
	Query(string, ...interface{}) (*sql.Rows, error)
	QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error)
	QueryRow(string, ...interface{}) *sql.Row
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
	Prepare(string) (*sql.Stmt, error)
	PrepareContext(context.Context, string) (*sql.Stmt, error)
}

// Driver holds funcs for a driver.
type Driver struct {
	// Open will be used by Open if defined.
	Open func(context.Context, *dburl.URL, func() io.Writer, func() io.Writer) (func(string, string) (*sql.DB, error), error)
	// Version will be used by Version if defined, for a database that dbmeta
	// has no model for. dbmeta reads the version of every other one.
	Version func(context.Context, DB) (string, error)
	// IsPasswordErr will be used by IsPasswordErr if defined.
	IsPasswordErr func(error) bool
	// ColumnTypes returns the value to scan a column of a result into, for a
	// driver whose columns need a type that database/sql does not pick.
	ColumnTypes func(*sql.ColumnType) (interface{}, error)
	// Err will be used by Error.Error if defined.
	Err func(error) (string, string)
	// ErrVerbose returns every field of an error that the driver gives, for
	// \errverbose, as the client of the database writes them. query is the
	// statement that failed, for the position of the error in it. It returns
	// "" for an error that is not the driver's own.
	ErrVerbose func(err error, query string) string
	// SQLState returns the SQLSTATE of an error of the driver, the code of
	// five characters that the SQL standard gives an error. It returns ""
	// when the error has none. A driver whose error has a SQLState method,
	// as the errors of pgx and lib/pq have, needs no hook.
	SQLState func(error) string
	// Describe returns the columns of the result of query without running
	// it, by the numbers of their types, for \gdesc. conn is the connection
	// of the session.
	Describe func(ctx context.Context, conn DB, query string) ([]ResultType, error)
	// ConvertBytes will be used by ConvertBytes to convert a raw []byte
	// slice to a string if defined.
	ConvertBytes func([]byte, string) (string, error)
	// Copy sends the rows of \copy into the table with a protocol of the Go
	// driver, such as the COPY of PostgreSQL. dbmeta read the table, and the
	// rows give one value for each column of the table, which dbmeta's loader
	// converted to the type of the column. A driver with no Copy gets the
	// INSERT that dbmeta writes.
	Copy func(ctx context.Context, db *sql.DB, rows *CopyRows, table CopyTable) (int64, error)
	// CopyFromStdin runs sqlstr, a statement that reads its rows from the
	// client, as COPY ... FROM STDIN does in PostgreSQL, and sends it the rows
	// that r gives. It returns the number of rows that the statement copied.
	// dbmeta's Dialect.CopyFromStdin decides which statements those are, so
	// usql calls it only for one. conn is the connection of the session.
	CopyFromStdin func(ctx context.Context, conn DB, sqlstr string, r io.Reader) (int64, error)
	// TxStatus returns the state of the transaction of a connection of the
	// driver, for the %x of the prompt. It returns TxUnknown when it cannot
	// read it.
	TxStatus func(driverConn any) TxStatus
	// SessionZone returns the name of the time zone of a connection of the
	// driver, as the server reports it, such as Asia/Kolkata. A timestamp
	// with a time zone prints in that zone when \pset timezone is not set,
	// as psql prints it. It returns "" when it cannot read it. A driver that
	// gives each timestamp in the zone of the session, as lib/pq does, needs
	// no hook.
	SessionZone func(driverConn any) string
	// ConnInfo returns facts about the connection that only the driver
	// knows, such as the process of the server, as pairs of a name and a
	// value. \conninfo shows them.
	ConnInfo func(context.Context, DB) ([][2]string, error)
	// Messages prepares to read the messages that the server sends beside the
	// result of a statement, such as the text of PRINT in SQL Server. typ is
	// the command tag of the statement, and conn is the connection of the
	// session. The statement runs with the context that it returns. After the
	// statement, usql calls the function, and prints each message to standard
	// error. The function is nil when there is nothing to read. A driver that
	// prints a message as it arrives, as pgx does, needs no hook.
	Messages func(ctx context.Context, conn DB, typ string) (context.Context, func() []string)
	// IgnoresReadOnly is set for a driver that begins a transaction that can
	// write when [sql.TxOptions] asks for a read-only one. usql refuses to
	// begin a read-only transaction with such a driver.
	IgnoresReadOnly bool
}

// drivers are registered drivers.
var drivers = make(map[string]Driver)

// Available returns the available drivers.
func Available() map[string]Driver {
	return drivers
}

// Register registers driver d with name.
func Register(name string, d Driver) {
	if _, ok := drivers[name]; ok {
		panic(fmt.Sprintf("driver %s is already registered", name))
	}
	drivers[name] = d
}

// Registered returns whether or not a driver is registered.
func Registered(name string) bool {
	_, ok := drivers[name]
	return ok
}

// LowerColumnNames reports whether column names are shown in lower case,
// which is so for a database that stores a name that is not quoted in upper
// case, such as Oracle.
func LowerColumnNames(u *dburl.URL) bool {
	info, ok := dbmeta.Dialect(u.Dialect).Info()
	return ok && info.Fold == dbmeta.FoldUpper
}

// IgnoresReadOnly reports whether the driver of u begins a transaction that
// can write when it is asked for a read-only one.
func IgnoresReadOnly(u *dburl.URL) bool {
	return drivers[u.SchemeName].IgnoresReadOnly
}

// Messages prepares to read the messages of the server for a statement of u
// that has the command tag typ. The statement must run with the context that it
// returns. After the statement, the function returns the messages. See
// [Driver.Messages].
func Messages(ctx context.Context, u *dburl.URL, conn DB, typ string) (context.Context, func() []string) {
	if f := drivers[u.SchemeName].Messages; f != nil {
		if ctx, read := f(ctx, conn, typ); read != nil {
			return ctx, read
		}
	}
	return ctx, func() []string { return nil }
}

// UseColumnTypes reports whether the driver takes its column types from the
// database rather than from the raw bytes.
func UseColumnTypes(u *dburl.URL) bool {
	return dbmeta.Dialect(u.Dialect).ScanTypes()
}

// Open opens a sql.DB connection for a driver.
func Open(ctx context.Context, u *dburl.URL, stdout, stderr func() io.Writer) (*sql.DB, error) {
	d, ok := drivers[u.SchemeName]
	if !ok {
		return nil, WrapErr(u.SchemeName, text.ErrDriverNotAvailable)
	}
	// a caller with no terminal, such as a test, passes nil, and a driver
	// writes a notice of the server to standard error
	if stdout == nil {
		stdout = func() io.Writer { return os.Stdout }
	}
	if stderr == nil {
		stderr = func() io.Writer { return os.Stderr }
	}
	f := sql.Open
	if d.Open != nil {
		var err error
		if f, err = d.Open(ctx, u, stdout, stderr); err != nil {
			return nil, WrapErr(u.SchemeName, err)
		}
	}
	// the registry is keyed by the scheme, and database/sql by the driver
	db, err := f(u.Driver, u.DSN)
	if err != nil {
		return nil, WrapErr(u.SchemeName, err)
	}
	return db, nil
}

// Language returns the usql grammar for the dialect of a connection.
//
// dbmeta gives the lexical forms of each database it models. Before a
// connection, the forms of PostgreSQL apply, as in psql. A database that
// dbmeta has no model for allows only block comments and comments that start
// with two dashes, which is what nearly every such driver set before dbmeta
// held the grammar. Allowing more is not safe: a hash comment would swallow
// SQL Server's #temp table names over ODBC.
func Language(u *dburl.URL) *transit.Language {
	if u == nil {
		return feed.Language(dbmeta.Syntax{DollarQuotes: true, BlockComments: true, DashComments: true}, false)
	}
	if lang, ok := feed.DialectLanguage(dbmeta.Dialect(u.Dialect)); ok {
		return lang
	}
	return feed.Language(dbmeta.Syntax{BlockComments: true, DashComments: true}, false)
}

// Version returns information about the database connection for a driver.
// dbmeta reads it for every database it has a model for.
func Version(ctx context.Context, u *dburl.URL, db DB) (string, error) {
	// a driver that reads the release itself wins, as InfluxDB's does from
	// GET /ping, because no statement of InfluxDB names its release
	if d, ok := drivers[u.SchemeName]; ok && d.Version != nil {
		ver, err := d.Version(ctx, db)
		return ver, WrapErr(u.SchemeName, err)
	}
	// a product with no statement for its version is named, as DynamoDB is
	if product, ok := dbmeta.Dialect(u.Dialect).Product(); ok {
		return product, nil
	}
	if _, ok := dbmeta.Dialect(u.Dialect).Info(); ok {
		m, err := Meta(ctx, u, db)
		if err != nil {
			return "", WrapErr(u.SchemeName, err)
		}
		return m.String(), nil
	}
	var ver string
	err := db.QueryRowContext(ctx, `SELECT version();`).Scan(&ver)
	if err != nil || ver == "" {
		ver = "<unknown>"
	}
	return ver, nil
}

// ConnInfo returns the facts about the connection that the driver of u knows,
// as pairs of a name and a value. It returns nothing for a driver that has no
// ConnInfo.
func ConnInfo(ctx context.Context, u *dburl.URL, db DB) ([][2]string, error) {
	d, ok := drivers[u.SchemeName]
	if !ok || d.ConnInfo == nil {
		return nil, nil
	}
	info, err := d.ConnInfo(ctx, db)
	return info, WrapErr(u.SchemeName, err)
}

// OwnVersion reports whether the driver of u reads the release of its
// database itself, rather than through dbmeta.
func OwnVersion(u *dburl.URL) bool {
	d, ok := drivers[u.SchemeName]
	return ok && d.Version != nil
}

// User returns the current database user for a driver.
func User(ctx context.Context, u *dburl.URL, db DB) (string, error) {
	if _, ok := dbmeta.Dialect(u.Dialect).Info(); ok {
		m, err := Meta(ctx, u, db)
		if err != nil {
			return "", WrapErr(u.SchemeName, err)
		}
		if user, ok, err := dbmeta.First(dbmeta.CurrentUser.All(ctx, m, db, nil)); err == nil && ok && user.Name != "" {
			return user.Name, nil
		}
	}
	var user string
	_ = db.QueryRowContext(ctx, `SELECT current_user`).Scan(&user)
	return user, nil
}

// Process returns the command tag of the statement sqlstr, the statement to
// run, and whether to run it as a query, which dbmeta decides for the dialect
// from the whole statement. It removes a trailing semicolon where dbmeta says
// the database refuses one.
func Process(u *dburl.URL, sqlstr string) (string, string, bool) {
	if info, ok := dbmeta.Dialect(u.Dialect).Info(); ok {
		switch info.Terminator {
		case dbmeta.TerminatorStripped:
			sqlstr = endRE.ReplaceAllString(sqlstr, "")
		case dbmeta.TerminatorStrippedUnlessEnd:
			if !endAnchorRE.MatchString(sqlstr) {
				sqlstr = endRE.ReplaceAllString(sqlstr, "")
			}
		}
	}
	typ, q := dbmeta.Dialect(u.Dialect).Classify(sqlstr)
	return typ, sqlstr, q
}

// ColumnTypes returns the column types callback for a driver.
func ColumnTypes(u *dburl.URL) func(*sql.ColumnType) (interface{}, error) {
	return drivers[u.SchemeName].ColumnTypes
}

// IsPasswordErr returns true if an err is a password error for a driver.
func IsPasswordErr(u *dburl.URL, err error) bool {
	drv := u.SchemeName
	var e *Error
	if errors.As(err, &e) {
		drv, err = e.Driver, e.Err
	}
	// an error of the driver says that the server refused the credential, as
	// every dbimp driver's error does
	if authenticationRefused(err) {
		return true
	}
	if d, ok := drivers[drv]; ok && d.IsPasswordErr != nil {
		return d.IsPasswordErr(err)
	}
	return false
}

// authenticationRefuser is an error of a driver that says whether the server
// refused the credential: a wrong password, key or token. A refusal for lack
// of a permission is not one. usql declares the interface, and a driver
// implements the method without importing usql.
type authenticationRefuser interface {
	AuthenticationRefused() bool
}

// authenticationRefused reports whether an error in the tree of err is an
// authenticationRefuser that returns true. It asks each error of the tree,
// where errors.As stops at the first error that has the method, even when that
// one returns false and a later one would return true.
func authenticationRefused(err error) bool {
	for err != nil {
		if e, ok := err.(authenticationRefuser); ok && e.AuthenticationRefused() {
			return true
		}
		switch u := err.(type) {
		case interface{ Unwrap() []error }:
			for _, e := range u.Unwrap() {
				if authenticationRefused(e) {
					return true
				}
			}
			return false
		case interface{ Unwrap() error }:
			err = u.Unwrap()
		default:
			return false
		}
	}
	return false
}

// RequirePreviousPassword returns true if the database requires the previous
// password when a user changes their own password.
func RequirePreviousPassword(u *dburl.URL) bool {
	info, ok := dbmeta.Dialect(u.Dialect).Info()
	return ok && info.OldPassword
}

// CanChangePassword returns whether or not a driver supports changing
// passwords.
func CanChangePassword(u *dburl.URL) error {
	if info, ok := dbmeta.Dialect(u.Dialect).Info(); ok && info.ChangePassword != nil {
		return nil
	}
	return text.ErrPasswordNotSupportedByDriver
}

// ChangePassword changes the password of a user, and returns the name of the
// user. An empty user is the user of the session, and old is then the
// previous password, when RequirePreviousPassword says that the database needs
// it.
//
// dbmeta builds the statement, with the quoting rules of the database, and
// usql runs it.
func ChangePassword(u *dburl.URL, db DB, user, new, old string) (string, error) {
	if err := CanChangePassword(u); err != nil {
		return "", err
	}
	ctx := context.Background()
	d := dbmeta.Dialect(u.Dialect)
	change := dbmeta.PasswordChange{User: user, Password: new, Old: old}
	if user == "" {
		m, err := Meta(ctx, u, db)
		if err != nil {
			return "", WrapErr(u.SchemeName, err)
		}
		if change.User, err = sessionUser(ctx, u, m, db); err != nil {
			return "", WrapErr(u.SchemeName, err)
		}
		// MariaDB takes another statement for the own account of a user
		change.Self, change.Versions = true, m.Version()
	}
	// how a string is quoted can depend on a setting of the server. The
	// statement holds the password, so it is never logged.
	q, err := d.Quoting(ctx, db)
	if err != nil {
		return change.User, WrapErr(u.SchemeName, err)
	}
	stmt, err := d.ChangePassword(change, q)
	if err != nil {
		return change.User, WrapErr(u.SchemeName, err)
	}
	_, err = db.ExecContext(ctx, stmt)
	return change.User, WrapErr(u.SchemeName, err)
}

// sessionUser returns the name that changes the password of the user of the
// session. It is not the name that User returns: on SQL Server that is the
// database user, which can have the name of the login of another person (W98).
// So an error of the query is an error here, and no other name takes its place.
//
// Cassandra has no query for the user, so the name is the user of the URL.
func sessionUser(ctx context.Context, u *dburl.URL, m *dbmeta.Meta, db DB) (string, error) {
	user, _, err := dbmeta.First(dbmeta.CurrentUser.All(ctx, m, db, nil))
	switch {
	case errors.Is(err, dbmeta.ErrNotSupported) && u.User != nil:
		user.Name = u.User.Username()
	case err != nil && !errors.Is(err, dbmeta.ErrNotSupported):
		return "", err
	}
	return m.Dialect().PasswordUser(user)
}

// Columns returns the column names for the SQL row result for a driver.
func Columns(u *dburl.URL, rows *sql.Rows) ([]string, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, WrapErr(u.SchemeName, err)
	}
	if LowerColumnNames(u) {
		for i, s := range cols {
			if j := strings.IndexFunc(s, func(r rune) bool {
				return unicode.IsLetter(r) && unicode.IsLower(r)
			}); j == -1 {
				cols[i] = strings.ToLower(s)
			}
		}
	}
	for i, c := range cols {
		if strings.TrimSpace(c) == "" {
			cols[i] = fmt.Sprintf("col%d", i)
		}
	}
	return cols, nil
}

// ConvertBytes returns a func to handle converting bytes for a driver.
func ConvertBytes(u *dburl.URL) func([]byte, string) (string, error) {
	if d, ok := drivers[u.SchemeName]; ok && d.ConvertBytes != nil {
		return d.ConvertBytes
	}
	return func(buf []byte, _ string) (string, error) {
		return string(buf), nil
	}
}

// RowsAffected returns the rows affected for the SQL result for a driver.
func RowsAffected(u *dburl.URL, res sql.Result) (int64, error) {
	count, err := res.RowsAffected()
	// a server that gives no count of the rows changed, such as for CREATE TABLE,
	// has changed none that usql can count, and that is not a failure
	if err != nil && (err.Error() == "no RowsAffected available after DDL statement" || errors.Is(err, dbimp.ErrNotSupported)) {
		return 0, nil
	}
	if err != nil {
		return 0, WrapErr(u.SchemeName, err)
	}
	return count, nil
}

// Ping pings the database for a driver.
func Ping(ctx context.Context, u *dburl.URL, db *sql.DB) error {
	return WrapErr(u.SchemeName, db.PingContext(ctx))
}

// Meta returns dbmeta's model of the database of a connection. It reads the
// version of the server, because dbmeta chooses every query by it. A
// database that dbmeta has no model for answers none of the describe
// commands.
func Meta(ctx context.Context, u *dburl.URL, db DB) (*dbmeta.Meta, error) {
	d := dbmeta.Dialect(u.Dialect)
	if _, ok := d.Info(); !ok {
		return nil, fmt.Errorf(text.NotSupportedByDriver, `describe commands`, u.SchemeName)
	}
	// an unknown version selects the newest form of every query, so a version
	// that cannot be read is not an error here
	if m, err := dbmeta.Open(ctx, d, db); err == nil {
		return m, nil
	}
	return dbmeta.New(d, dbmeta.VersionSet{})
}

func init() {
	dburl.OdbcIgnoreQueryPrefixes = []string{"usql_"}
}

var (
	endRE = regexp.MustCompile(`;?\s*$`)
	// endAnchorRE is the END of a PL/SQL block, with the name of a package or
	// a unit after it, as in END payroll;
	endAnchorRE = regexp.MustCompile(`(?i)(^|\s)end(\s+("[^"]+"|[\pL\pN_$#]+))?\s*;\s*$`)
)
