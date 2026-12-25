package drivers

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/xo/dbmeta"
	"github.com/xo/dburl"
)

// refused is an error of a driver that has the method AuthenticationRefused.
type refused bool

func (e refused) Error() string { return fmt.Sprintf("refused %t", bool(e)) }

func (e refused) AuthenticationRefused() bool { return bool(e) }

// TestIsPasswordErrMethod checks that IsPasswordErr finds an error that says
// that the server refused the credential, anywhere in the tree of the error.
func TestIsPasswordErrMethod(t *testing.T) {
	t.Parallel()
	u := &dburl.URL{SchemeName: "none"}
	tests := []struct {
		name string
		err  error
		exp  bool
	}{
		{"refused", refused(true), true},
		{"not refused", refused(false), false},
		{"no method", errors.New("refused"), false},
		{"wrapped", fmt.Errorf("connecting: %w", refused(true)), true},
		{"in an Error of usql", &Error{Driver: "none", Err: fmt.Errorf("a: %w", refused(true))}, true},
		// errors.As would stop at the first error, which returns false
		{"after a false one", fmt.Errorf("%w: %w", refused(false), refused(true)), true},
		{"joined after a false one", errors.Join(refused(false), fmt.Errorf("b: %w", refused(true))), true},
		{"joined, none refused", errors.Join(refused(false), errors.New("c")), false},
		{"lost by %v", fmt.Errorf("d: %v", refused(true)), false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := IsPasswordErr(u, test.err); got != test.exp {
				t.Errorf("expected %t, got: %t", test.exp, got)
			}
		})
	}
}

// passwordServer is a server that a password is changed on. It answers a query
// with the row of the first key that the query holds, and records each
// statement that it executes.
type passwordServer struct {
	rows  map[string][]driver.Value
	execs []string
}

func (s *passwordServer) Connect(context.Context) (driver.Conn, error) { return passwordConn{s}, nil }
func (s *passwordServer) Driver() driver.Driver                        { return nil }

// passwordConn is a connection to a passwordServer.
type passwordConn struct{ s *passwordServer }

func (passwordConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("no prepare") }
func (passwordConn) Close() error                        { return nil }
func (passwordConn) Begin() (driver.Tx, error)           { return nil, errors.New("no transactions") }

func (c passwordConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.s.execs = append(c.s.execs, query)
	return driver.RowsAffected(0), nil
}

func (c passwordConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	for key, row := range c.s.rows {
		if strings.Contains(query, key) {
			return &passwordRows{row: row}, nil
		}
	}
	return nil, errors.New("no answer to the query")
}

// passwordRows is one row.
type passwordRows struct {
	row  []driver.Value
	done bool
}

func (r *passwordRows) Columns() []string { return make([]string, len(r.row)) }
func (r *passwordRows) Close() error      { return nil }

func (r *passwordRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	copy(dest, r.row)
	return nil
}

// TestChangePassword checks the statement that changes a password, for a user
// with a name and for the user of the session (W98).
func TestChangePassword(t *testing.T) {
	t.Parallel()
	type rows = map[string][]driver.Value
	mariadb := rows{
		"VERSION()":      {"13.1.2-MariaDB-ubu2604"},
		"@@sql_mode":     {""},
		"CURRENT_USER()": {"ann@%", "ann@10.0.0.1"},
	}
	mysql := rows{
		"VERSION()":      {"26.7.0"},
		"@@sql_mode":     {""},
		"CURRENT_USER()": {"ann@%", "ann@10.0.0.1"},
	}
	// the database user has the name of the login of another person
	sqlserver := rows{"SUSER_NAME()": {"boss", "ann"}}
	vertica := rows{
		"version()":                   {"Vertica Analytic Database v25.1.0-0"},
		"STANDARD_CONFORMING_STRINGS": {"standard_conforming_strings", "on"},
		"CURRENT_USER()":              {"ann", "ann"},
	}
	tests := []struct {
		name   string
		url    string
		rows   rows
		user   string
		old    string
		exp    string
		expErr error
	}{
		{"sqlserver session", "sqlserver://ann@h", sqlserver, "", "o", "ALTER LOGIN [ann] WITH PASSWORD = N'n''w' OLD_PASSWORD = N'o'", nil},
		{"sqlserver named", "sqlserver://ann@h", sqlserver, "bob", "", "ALTER LOGIN [bob] WITH PASSWORD = N'n''w'", nil},
		{"sqlserver no login", "sqlserver://ann@h", rows{"SUSER_NAME()": {"boss", nil}}, "", "o", "", dbmeta.ErrMissingParam},
		{"mariadb session", "mysql://ann@h", mariadb, "", "", "SET PASSWORD = PASSWORD('n''w')", nil},
		{"mariadb named", "mysql://ann@h", mariadb, "bob@%", "", "ALTER USER 'bob'@'%' IDENTIFIED BY 'n''w'", nil},
		{"mysql session", "mysql://ann@h", mysql, "", "", "ALTER USER 'ann'@'%' IDENTIFIED BY 'n''w'", nil},
		{"databend session", "databend://ann@h", rows{"current_user()": {"'ann'@'%'", nil}}, "", "", "ALTER USER USER() IDENTIFIED BY 'n''w'", nil},
		{"vertica session", "vertica://ann@h", vertica, "", "o", `ALTER USER "ann" IDENTIFIED BY 'n''w' REPLACE 'o'`, nil},
		{"cassandra session", "cassandra://ann@h", nil, "", "", `ALTER ROLE "ann" WITH PASSWORD = 'n''w'`, nil},
		{"cassandra no user", "cassandra://h", nil, "", "", "", dbmeta.ErrMissingParam},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			u, err := dburl.Parse(test.url)
			if err != nil {
				t.Fatal(err)
			}
			s := &passwordServer{rows: test.rows}
			db := sql.OpenDB(s)
			defer db.Close()
			if _, err := ChangePassword(u, db, test.user, "n'w", test.old); !errors.Is(err, test.expErr) {
				t.Fatalf("ChangePassword returned the error %v, want %v", err, test.expErr)
			}
			if got := strings.Join(s.execs, "\n"); got != test.exp {
				t.Errorf("\n got: %s\nwant: %s", got, test.exp)
			}
		})
	}
}

// TestChangePasswordQueryFails checks that no password changes when the query
// for the user of the session fails, because another name can be the login of
// another person (W98).
func TestChangePasswordQueryFails(t *testing.T) {
	t.Parallel()
	u, err := dburl.Parse("sqlserver://ann@h")
	if err != nil {
		t.Fatal(err)
	}
	s := &passwordServer{}
	db := sql.OpenDB(s)
	defer db.Close()
	if _, err := ChangePassword(u, db, "", "new", "old"); err == nil {
		t.Error("expected an error")
	}
	if len(s.execs) != 0 {
		t.Errorf("expected no statement, got: %q", s.execs)
	}
}
