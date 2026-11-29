package drivers

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestURLDriverParams checks that the name of a driver and its parameters
// give the scheme, the driver of database/sql and the dialect that dburl
// gives a URL of that scheme, by its name or by an alias.
func TestURLDriverParams(t *testing.T) {
	for _, test := range []struct {
		params                  []string
		scheme, driver, dialect string
		dsn                     string
	}{
		{[]string{"sqlite3", "books.db"}, sqliteScheme, sqliteScheme, "sqlite3", "books.db"},
		{[]string{"sq", "books.db"}, sqliteScheme, sqliteScheme, "sqlite3", "books.db"},
		{[]string{"postgres", "host=localhost", "dbname=app"}, "postgres", "pgx", "postgres", "host=localhost dbname=app"},
		{[]string{"pg", "host=localhost"}, "postgres", "pgx", "postgres", "host=localhost"},
		{[]string{"tidb", "root@/app"}, "tidb", "mysql", "tidb", "root@/app"},
		{[]string{"odbc", "DSN=app"}, "odbc", "odbc", "odbc", "DSN=app"},
		{[]string{"bogus", "x"}, "bogus", "bogus", "bogus", "x"},
	} {
		u, err := URL(test.params...)
		if err != nil {
			t.Fatalf("URL(%q): %v", test.params, err)
		}
		if u.SchemeName != test.scheme || u.Driver != test.driver || u.Dialect != test.dialect || u.DSN != test.dsn {
			t.Errorf("URL(%q) = scheme %q, driver %q, dialect %q, dsn %q, want %q, %q, %q, %q",
				test.params, u.SchemeName, u.Driver, u.Dialect, u.DSN, test.scheme, test.driver, test.dialect, test.dsn)
		}
	}
}

// TestURLPathMustExist checks that a path to a database file that names no
// driver must exist, and that a driver or file: creates it.
func TestURLPathMustExist(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	missing := "missing.db"
	if _, err := URL(missing); err == nil || !strings.Contains(err.Error(), "does not exist: to create it, name its driver, as in "+sqliteShortAlias+":"+missing) {
		t.Errorf("URL(%q) = %v, want the error that the file does not exist", missing, err)
	}
	for _, s := range []string{"sq:" + missing, "file:" + missing} {
		if u, err := URL(s); err != nil || u.SchemeName != sqliteScheme {
			t.Errorf("URL(%q) = %v, %v, want %s", s, u, err, sqliteScheme)
		}
	}
	existing := "existing.db"
	if err := os.WriteFile(existing, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if u, err := URL(existing); err != nil || u.SchemeName != sqliteScheme {
		t.Errorf("URL(%q) = %v, %v, want %s", existing, u, err, sqliteScheme)
	}
	// dburl reads a directory and a socket as the socket of a server only on
	// Unix, and on Windows the drive of an absolute path reads as the scheme
	// of a URL
	if runtime.GOOS == "windows" {
		return
	}
	// a directory opens postgres
	if u, err := URL(dir); err != nil || u.SchemeName != "postgres" {
		t.Errorf("URL(%q) = %v, %v, want postgres", dir, u, err)
	}
	// an absolute path under a directory that exists is still a file, and
	// not the postgres socket of that directory
	for _, test := range []struct{ name, alias string }{
		{"absent.db", sqliteShortAlias},
		{"absent.duckdb", "dk"},
	} {
		abs := filepath.Join(dir, test.name)
		want := "does not exist: to create it, name its driver, as in " + test.alias + ":" + abs
		if _, err := URL(abs); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("URL(%q) = %v, want the error that the file does not exist", abs, err)
		}
	}
}

// TestURLDriverParamsString checks that the URL of the parameters of a file
// scheme names the file, so that \conninfo shows it, and that the URL of the
// parameters of any other scheme holds none of them, as they can hold a
// password.
func TestURLDriverParamsString(t *testing.T) {
	for _, test := range []struct {
		params []string
		want   string
	}{
		{[]string{"sqlite3", "books.db"}, "sqlite3:books.db"},
		{[]string{"sq", "books.db"}, "sq:books.db"},
		{[]string{"postgres", "host=localhost", "password=secret"}, ""},
	} {
		u, err := URL(test.params...)
		if err != nil {
			t.Fatalf("URL(%q): %v", test.params, err)
		}
		if s := u.URL.String(); s != test.want {
			t.Errorf("URL(%q).URL = %q, want %q", test.params, s, test.want)
		}
	}
}

// TestURLApplicationName checks that a URL of PostgreSQL names usql as the
// application, as psql names psql, and that a name in the URL wins.
func TestURLApplicationName(t *testing.T) {
	tests := []struct {
		urlstr, want string
	}{
		{"postgres://user@localhost/db", "application_name=usql"},
		{"pgx://user@localhost/db", "application_name=usql"},
		{"postgres://user@localhost/db?application_name=mine", "application_name=mine"},
	}
	for _, test := range tests {
		u, err := URL(test.urlstr)
		if err != nil {
			t.Fatalf("URL(%q): %v", test.urlstr, err)
		}
		if !strings.Contains(u.DSN, test.want) {
			t.Errorf("URL(%q).DSN = %q, want it to hold %q", test.urlstr, u.DSN, test.want)
		}
		if strings.Contains(u.DSN, "application_name=usql") && strings.Contains(test.want, "mine") {
			t.Errorf("URL(%q).DSN = %q, holds usql as well", test.urlstr, u.DSN)
		}
	}
	// a database that takes no application name gets none
	u, err := URL("mysql://user@localhost/db")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(u.DSN, "application_name") {
		t.Errorf("mysql DSN = %q, want no application_name", u.DSN)
	}
}
