// Package drivers handles the registration, default implementation, and
// handles hooks for usql database drivers.
package drivers

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"regexp"
	"strings"
	"unicode"

	"github.com/xo/dbimp"
	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/all" // every model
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
	// Name is a name to override the driver name with.
	Name string
	// ForceParams will be used to force parameters if defined.
	ForceParams func(*dburl.URL)
	// Open will be used by Open if defined.
	Open func(context.Context, *dburl.URL, func() io.Writer, func() io.Writer) (func(string, string) (*sql.DB, error), error)
	// Version will be used by Version if defined, for a database that dbmeta
	// has no model for. dbmeta reads the version of every other one.
	Version func(context.Context, DB) (string, error)
	// IsPasswordErr will be used by IsPasswordErr if defined.
	IsPasswordErr func(error) bool
	// ColumnTypes is a callback that will be used if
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
	// ConvertMap will be used by ConvertMap to convert a map[string]interface{}
	// to a string if defined.
	ConvertMap func(map[string]interface{}) (string, error)
	// ConvertSlice will be used by ConvertSlice to convert a []interface{} to
	// a string if defined.
	ConvertSlice func([]interface{}) (string, error)
	// ConvertDefault will be used by ConvertDefault to convert a interface{}
	// to a string if defined.
	ConvertDefault func(interface{}) (string, error)
	// Copy rows into the database table
	Copy func(ctx context.Context, db *sql.DB, rows *sql.Rows, table string) (int64, error)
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
	// ConnInfo returns facts about the connection that only the driver
	// knows, such as the process of the server, as pairs of a name and a
	// value. \conninfo shows them.
	ConnInfo func(context.Context, DB) ([][2]string, error)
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

// Register registers driver d with name and associated aliases.
func Register(name string, d Driver, aliases ...string) {
	if _, ok := drivers[name]; ok {
		panic(fmt.Sprintf("driver %s is already registered", name))
	}
	drivers[name] = d
	for _, alias := range aliases {
		if _, ok := drivers[alias]; ok {
			panic(fmt.Sprintf("alias %s is already registered", name))
		}
		drivers[alias] = d
	}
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

// UseColumnTypes reports whether the driver takes its column types from the
// database rather than from the raw bytes.
func UseColumnTypes(u *dburl.URL) bool {
	return dbmeta.Dialect(u.Dialect).ScanTypes()
}

// ForceParams forces parameters on the DSN for a driver.
func ForceParams(u *dburl.URL) {
	d, ok := drivers[u.SchemeName]
	if ok && d.ForceParams != nil {
		d.ForceParams(u)
	}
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
	if e, ok := err.(*Error); ok {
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

// CanChangePassword returns whether or not the a driver supports changing
// passwords.
func CanChangePassword(u *dburl.URL) error {
	if info, ok := dbmeta.Dialect(u.Dialect).Info(); ok && info.ChangePassword != nil {
		return nil
	}
	return text.ErrPasswordNotSupportedByDriver
}

// ChangePassword initiates a user password change for the a driver. If user is
// not supplied, then the current user will be retrieved from User.
//
// dbmeta builds the statement, with the quoting rules of the database, and
// usql runs it.
func ChangePassword(u *dburl.URL, db DB, user, new, old string) (string, error) {
	if err := CanChangePassword(u); err != nil {
		return "", err
	}
	ctx := context.Background()
	if user == "" {
		var err error
		if user, err = User(ctx, u, db); err != nil {
			return "", err
		}
	}
	// how a string is quoted can depend on a setting of the server. The
	// statement holds the password, so it is never logged.
	d := dbmeta.Dialect(u.Dialect)
	q, err := d.Quoting(ctx, db)
	if err != nil {
		return "", WrapErr(u.SchemeName, err)
	}
	stmt, err := d.ChangePassword(dbmeta.PasswordChange{User: user, Password: new, Old: old}, q)
	if err != nil {
		return "", WrapErr(u.SchemeName, err)
	}
	_, err = db.ExecContext(ctx, stmt)
	return user, WrapErr(u.SchemeName, err)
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

// ConvertMap returns a func to handle converting a map[string]interface{} for
// a driver.
func ConvertMap(u *dburl.URL) func(map[string]interface{}) (string, error) {
	if d, ok := drivers[u.SchemeName]; ok && d.ConvertMap != nil {
		return d.ConvertMap
	}
	return func(v map[string]interface{}) (string, error) {
		buf, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(buf), nil
	}
}

// ConvertSlice returns a func to handle converting a []interface{} for a
// driver.
func ConvertSlice(u *dburl.URL) func([]interface{}) (string, error) {
	if d, ok := drivers[u.SchemeName]; ok && d.ConvertSlice != nil {
		return d.ConvertSlice
	}
	return func(v []interface{}) (string, error) {
		buf, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(buf), nil
	}
}

// ConvertDefault returns a func to handle converting a interface{} for a
// driver.
func ConvertDefault(u *dburl.URL) func(interface{}) (string, error) {
	if d, ok := drivers[u.SchemeName]; ok && d.ConvertDefault != nil {
		return d.ConvertDefault
	}
	return func(v interface{}) (string, error) {
		return fmt.Sprintf("%v", v), nil
	}
}

// CopyWithInsertNoTransaction is CopyWithInsert for a database that takes a
// write only outside a transaction, such as Trino.
func CopyWithInsertNoTransaction(placeholder func(int) string) func(ctx context.Context, db *sql.DB, rows *sql.Rows, table string) (int64, error) {
	return func(ctx context.Context, db *sql.DB, rows *sql.Rows, table string) (int64, error) {
		return FlexibleCopyWithInsert(ctx, db, rows, table, placeholder, false)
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

// Copy copies the result set to the destination sql.DB.
func Copy(ctx context.Context, u *dburl.URL, stdout, stderr func() io.Writer, rows *sql.Rows, table string) (int64, error) {
	d, ok := drivers[u.SchemeName]
	if !ok {
		return 0, WrapErr(u.SchemeName, text.ErrDriverNotAvailable)
	}
	copyFn := d.Copy
	if copyFn == nil {
		// a database that writes its placeholder one way takes each row as an
		// INSERT, and one that refuses a write inside a transaction takes it alone
		dialect := dbmeta.Dialect(u.Dialect)
		if _, ok := dialect.Placeholder(1); !ok {
			return 0, fmt.Errorf(text.NotSupportedByDriver, "copy", u.SchemeName)
		}
		placeholder := func(n int) string {
			s, _ := dialect.Placeholder(n)
			return s
		}
		copyFn = CopyWithInsert(placeholder)
		if dialect.WritesNeedAutocommit() {
			copyFn = CopyWithInsertNoTransaction(placeholder)
		}
	}
	db, err := Open(ctx, u, stdout, stderr)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	return copyFn(ctx, db, rows, table)
}

// CopyWithInsert builds a typical copy handler based on insert.
func CopyWithInsert(placeholder func(int) string) func(ctx context.Context, db *sql.DB, rows *sql.Rows, table string) (int64, error) {
	if placeholder == nil {
		placeholder = func(n int) string { return fmt.Sprintf("$%d", n) }
	}
	return func(ctx context.Context, db *sql.DB, rows *sql.Rows, table string) (int64, error) {
		return FlexibleCopyWithInsert(ctx, db, rows, table, placeholder, true)
	}
}

func FlexibleCopyWithInsert(ctx context.Context, db *sql.DB, rows *sql.Rows, table string, placeholder func(int) string, withTransaction bool) (int64, error) {
	columns, err := rows.Columns()
	if err != nil {
		return 0, fmt.Errorf("failed to fetch source rows columns: %w", err)
	}
	clen := len(columns)
	query := table
	if !strings.HasPrefix(strings.ToLower(query), "insert into") {
		leftParen := strings.IndexRune(table, '(')
		if leftParen == -1 {
			colRows, err := db.QueryContext(ctx, "SELECT * FROM "+table+" WHERE 1=0")
			if err != nil {
				return 0, fmt.Errorf("failed to execute query to determine target table columns: %w", err)
			}
			columns, err := colRows.Columns()
			_ = colRows.Close()
			if err != nil {
				return 0, fmt.Errorf("failed to fetch target table columns: %w", err)
			}
			table += "(" + strings.Join(columns, ", ") + ")"
		}
		// TODO if the db supports multiple rows per insert, create batches of 100 rows
		placeholders := make([]string, clen)
		for i := 0; i < clen; i++ {
			placeholders[i] = placeholder(i + 1)
		}
		query = "INSERT INTO " + table + " VALUES (" + strings.Join(placeholders, ", ") + ")"
	}
	var stmt *sql.Stmt
	var tx *sql.Tx
	if withTransaction {
		tx, err = db.BeginTx(ctx, nil)
		// a server with no transaction, such as ClickHouse, takes each insert
		// alone
		if errors.Is(err, dbimp.ErrNotSupported) {
			tx, err = nil, nil
		}
		if err != nil {
			return 0, fmt.Errorf("failed to begin transaction: %w", err)
		}
	}
	if tx != nil {
		stmt, err = tx.PrepareContext(ctx, query)
	} else {
		stmt, err = db.PrepareContext(ctx, query)
	}
	if err != nil {
		return 0, fmt.Errorf("failed to prepare insert query: %w", err)
	}
	defer stmt.Close()
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return 0, fmt.Errorf("failed to fetch source column types: %w", err)
	}
	values := make([]interface{}, clen)
	valueRefs := make([]reflect.Value, clen)
	actuals := make([]interface{}, clen)
	for i := 0; i < len(columnTypes); i++ {
		// a destination that takes a NULL, so that a row with one is copied
		valueRefs[i] = reflect.ValueOf(destForScanType(columnTypes[i].ScanType()))
		values[i] = valueRefs[i].Interface()
	}
	var n int64
	for rows.Next() {
		err = rows.Scan(values...)
		if err != nil {
			return n, fmt.Errorf("failed to scan row: %w", err)
		}
		//We can't use values... in Exec() below, because some drivers
		//don't accept pointer to an argument instead of the arg itself.
		for i := range values {
			actuals[i] = valueRefs[i].Elem().Interface()
			// a destination such as sql.NullString goes as its value, which
			// every driver takes, and a prepared statement of some drivers,
			// such as csvq's, takes only that
			if v, ok := actuals[i].(driver.Valuer); ok {
				if actuals[i], err = v.Value(); err != nil {
					return n, fmt.Errorf("failed to convert value: %w", err)
				}
			}
		}
		res, err := stmt.ExecContext(ctx, actuals...)
		if err != nil {
			return n, fmt.Errorf("failed to exec insert: %w", err)
		}
		rn, err := res.RowsAffected()
		switch {
		case errors.Is(err, dbimp.ErrNotSupported):
			// the server gives no count, and one insert is one row
			rn = 1
		case err != nil:
			return n, fmt.Errorf("failed to check rows affected: %w", err)
		}
		n += rn
	}
	// TODO if using batches, flush the last batch,
	// TODO prepare another statement and count remaining rows
	if tx != nil {
		err = tx.Commit()
		if err != nil {
			return n, fmt.Errorf("failed to commit transaction: %w", err)
		}
	}
	return n, rows.Err()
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
