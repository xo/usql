package drivers_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/xo/dburl"
	"github.com/xo/rline"
	"github.com/xo/usql/drivers"
	"github.com/xo/usql/feed"
	"github.com/xo/usql/handler"
	_ "github.com/xo/usql/internal"
)

// update rewrites the recordings of TestDescribe instead of comparing against
// them.
//
// Read the diff before committing a rewrite. A recording holds what usql
// prints today, which is not yet what psql prints (W46), so rewriting one
// accepts whatever usql prints now.
var update = flag.Bool("update", false, "rewrite the recordings in testdata/dbrun")

// testServer is the database that the environment names.
type testServer struct {
	// name is the dbrun name of the database, such as postgres-18. It names
	// the recording.
	name string
	// raw is the URL as usql takes it, with the password.
	raw string
	// u is raw, parsed.
	u *dburl.URL
	// secrets are the parts of the URL that a recording or a log must not
	// show: the password, and the password as the URL escapes it.
	secrets []string
}

// The tests in this file run against a database that dbmeta's dbrun starts.
// No test here starts a database. Each takes the URL of the database from the
// variable serverEnv, as dbrun dsn --json prints it in the field url, and
// skips when it is not set. So go test passes on a machine with no database.
// nameEnv holds the dbrun name of the database, such as postgres-18.
// CONTRIBUTING.md says how to run them.
const (
	serverEnv = "USQL_TEST_URL"
	nameEnv   = "USQL_TEST_NAME"
)

// openServer reads the database from the environment, and skips the test
// when there is none. It connects, and returns the connection.
func openServer(t *testing.T) (*testServer, *sql.DB) {
	t.Helper()
	raw := os.Getenv(serverEnv)
	if raw == "" {
		t.Skipf("%s is not set. CONTRIBUTING.md says how to run the tests against a database", serverEnv)
	}
	name := os.Getenv(nameEnv)
	if name == "" {
		t.Fatalf("%s is set and %s is not. Set it to the dbrun name of the database, such as postgres-18", serverEnv, nameEnv)
	}
	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		t.Fatalf("%s is %q, which is not a dbrun name", nameEnv, name)
	}
	s := &testServer{name: name}
	var err error
	if s.raw, err = examplesURL(raw); err != nil {
		t.Fatalf("%s is not a URL: %v", serverEnv, err)
	}
	if s.u, err = dburl.Parse(s.raw); err != nil {
		// The error of dburl can quote the URL, which holds the password.
		t.Fatalf("%s is not a URL that usql opens. Set it to the field url that dbrun dsn --json prints", serverEnv)
	}
	if s.u.User != nil {
		if pass, ok := s.u.User.Password(); ok && pass != "" {
			s.secrets = append(s.secrets, url.QueryEscape(pass), url.PathEscape(pass), pass)
		}
	}
	if !drivers.Registered(s.u.SchemeName) {
		t.Skipf("this build of usql has no driver %s", s.u.SchemeName)
	}
	ctx := context.Background()
	db, err := drivers.Open(ctx, s.u, nil, nil)
	if err != nil {
		t.Fatalf("opening %s: %s", s.name, s.hide(err.Error()))
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := drivers.Ping(ctx, s.u, db); err != nil {
		t.Fatalf("connecting to %s: %s", s.name, s.hide(err.Error()))
	}
	return s, db
}

// openExamples is openServer, and it also checks that the fixture examples
// of dbrun is there: the tables authors and books. dbrun has the fixture for
// some products only, so the test skips on a database that does not hold it.
// A database that has a recording held it once, so there the test fails.
func openExamples(t *testing.T) (*testServer, *sql.DB) {
	t.Helper()
	s, db := openServer(t)
	var n int
	if err := db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM books").Scan(&n); err != nil {
		msg := fmt.Sprintf("%s has no table books. dbrun fixture examples %s loads it, if dbrun has the fixture for the product", s.name, s.name)
		if _, err := os.Stat(s.recording()); err == nil {
			t.Fatal(msg)
		}
		t.Skip(msg)
	}
	if n != 4 {
		t.Fatalf("%s has %d books, and the fixture examples has 4. Load it again with: dbrun fixture examples %s", s.name, n, s.name)
	}
	return s, db
}

// TestConnect connects to the database of the environment, and reads its
// version as the banner of usql does. It needs no fixture, so it runs on
// every database that dbrun starts.
func TestConnect(t *testing.T) {
	s, db := openServer(t)
	ver, err := drivers.Version(context.Background(), s.u, db)
	if err != nil {
		t.Fatalf("reading the version of %s: %s", s.name, s.hide(err.Error()))
	}
	t.Logf("%s: %s", s.name, s.hide(ver))
}

// examplesURL returns the URL of the database that holds the fixture
// examples. On MySQL and MariaDB, dbrun puts the fixture in the database
// examples, and its URL names no database, so the path becomes /examples.
func examplesURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		// The error of net/url quotes the URL, which holds the password.
		return "", errors.New("it does not parse")
	}
	if strings.EqualFold(u.Scheme, "mysql") && (u.Path == "" || u.Path == "/") {
		u.Path = "/examples"
	}
	return u.String(), nil
}

// recording is the path of the recording of TestDescribe for the database.
func (s *testServer) recording() string {
	return filepath.Join("testdata", "dbrun", s.name+".txt")
}

// hide replaces each secret in s.
func (s *testServer) hide(str string) string {
	for _, secret := range s.secrets {
		str = strings.ReplaceAll(str, secret, "PASSWORD")
	}
	return str
}

// run runs script in a handler of usql that is connected to dsn, or to
// nothing when dsn is empty, and returns what it wrote to its standard output
// and to its standard error, in the order it wrote them.
func (s *testServer) run(t *testing.T, dsn, script string) string {
	t.Helper()
	// one buffer for both, so that an error shows where it happened
	out := new(bytes.Buffer)
	l, err := rline.New(
		rline.WithStdin(strings.NewReader("")),
		rline.WithStdout(out),
		rline.WithStderr(out),
		rline.WithColor(false),
	)
	if err != nil {
		t.Fatalf("making the line editor: %v", err)
	}
	defer l.Close()
	u := &user.User{Username: "usql", HomeDir: t.TempDir()}
	h, err := handler.New(l, feed.NewLines(strings.NewReader(script)), u, t.TempDir(), memfs.New(), true)
	if err != nil {
		t.Fatalf("making the handler: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := h.Open(ctx, dsn); err != nil {
		t.Fatalf("opening the database: %s", s.hide(err.Error()))
	}
	defer h.Close()
	// An error of a statement or a command is in the output already, and the
	// recording shows it. Run returns the last one.
	_ = h.Run()
	return out.String()
}

// describeScript is what TestDescribe runs. Each command names the tables of
// the fixture, because a server of dbrun can hold the objects of other tests,
// which a bare \dt or \di would list.
var describeScript = []string{
	`\dt authors`,
	`\dt books`,
	`\d authors`,
	`\d books`,
	`\di *authors*`,
	`\di *books*`,
	`SELECT book_id, author_id, title FROM books ORDER BY book_id;`,
}

// randomNameRE matches the names that SQL Server makes up for a constraint
// that the statement did not name, such as PK__books__3213E83F1F4C7A2B and
// FK__books__author_id__3296789C. The hexadecimal end differs on each load of
// the fixture.
var randomNameRE = regexp.MustCompile(`\b((?:PK|FK|UQ|DF|CK)__[A-Za-z0-9_]+?__)([0-9A-F]{8}(?:[0-9A-F]{8})?)\b`)

// systemNameRE matches the names that Oracle gives to a constraint that the
// statement did not name, such as SYS_C008924. The number comes from a counter
// of the database, so it grows on each load of the fixture.
var systemNameRE = regexp.MustCompile(`\b(SYS_C)([0-9]+)\b`)

// scrub replaces what changes between two runs against the same release. A
// name keeps its length, so that the columns of a table stay aligned.
func scrub(s string) string {
	for _, re := range []*regexp.Regexp{randomNameRE, systemNameRE} {
		s = re.ReplaceAllStringFunc(s, func(m string) string {
			sub := re.FindStringSubmatch(m)
			return sub[1] + strings.Repeat("X", len(sub[2]))
		})
	}
	return s
}

// TestDescribe runs the describe commands against the database of the
// environment, and compares what usql prints with the recording of that
// database in testdata/dbrun.
//
// A database with no recording still runs every command, so that a panic or
// a hang shows up, and the test skips the comparison. Run it with -update to
// write the recording.
func TestDescribe(t *testing.T) {
	s, _ := openExamples(t)
	var b strings.Builder
	for _, cmd := range describeScript {
		fmt.Fprintf(&b, "-- %s\n", cmd)
		got := s.run(t, s.raw, cmd+"\n")
		b.WriteString(got)
		if !strings.HasSuffix(got, "\n") {
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	got := recordingHeader(s.name) + scrub(s.hide(b.String()))
	path := s.recording()
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", path)
		return
	}
	want, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		t.Skipf("%s has no recording. The commands ran, and nothing was compared. Write it with: go test -run TestDescribe ./drivers -update", s.name)
	case err != nil:
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the output differs from %s. Read the diff, and run go test -run TestDescribe ./drivers -update if the change is right.\n%s",
			path, lineDiff(string(want), got))
	}
}

// recordingHeader is the first lines of a recording.
func recordingHeader(name string) string {
	return "# What usql prints for the describe commands on " + name + ", with dbrun's\n" +
		"# fixture examples. TestDescribe in drivers/dbrun_test.go writes this file.\n" +
		"# Do not edit it. Run the test with -update, and read the diff.\n\n"
}

// lineDiff lists the lines of want and got that differ, with their line
// numbers. It is enough to find the change, and git diff shows the rest after
// an -update.
func lineDiff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	var b strings.Builder
	for i := range max(len(w), len(g)) {
		var wl, gl string
		if i < len(w) {
			wl = w[i]
		}
		if i < len(g) {
			gl = g[i]
		}
		if wl != gl {
			fmt.Fprintf(&b, "line %d:\n  want: %q\n  got:  %q\n", i+1, wl, gl)
		}
	}
	return b.String()
}

// book is a row of the table books of the fixture examples.
type book struct {
	id, author int
	title      string
}

// readBooks reads the rows of a table that has the columns of books.
func readBooks(t *testing.T, db *sql.DB, table string) []book {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	rows, err := db.QueryContext(ctx, "SELECT book_id, author_id, title FROM "+table+" ORDER BY book_id")
	if err != nil {
		t.Fatalf("reading %s: %v", table, err)
	}
	defer rows.Close()
	var out []book
	for rows.Next() {
		var b book
		if err := rows.Scan(&b.id, &b.author, &b.title); err != nil {
			t.Fatalf("reading %s: %v", table, err)
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("reading %s: %v", table, err)
	}
	return out
}

// copyTable is the table that TestCopy makes on each side. CREATE TABLE in
// this form works on every database that dbrun's fixture examples supports.
const (
	copyTable  = "usql_copy_books"
	copyCreate = "CREATE TABLE " + copyTable + " (book_id INTEGER, author_id INTEGER, title VARCHAR(200))"
)

// TestCopy copies the table books with \copy, from the database of the
// environment to a new SQLite database, and from there back into a new table
// of the first database. Each copy must arrive whole.
func TestCopy(t *testing.T) {
	s, db := openExamples(t)
	if !drivers.Registered("sqlite3") {
		t.Skip("this build of usql has no driver sqlite3, which the other side of the copy needs")
	}
	ctx := context.Background()
	want := readBooks(t, db, "books")

	// the other side of the copy
	other := "sqlite3:" + filepath.ToSlash(filepath.Join(t.TempDir(), "copy.db"))
	ou, err := dburl.Parse(other)
	if err != nil {
		t.Fatal(err)
	}
	odb, err := drivers.Open(ctx, ou, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = odb.Close() })
	if _, err := odb.ExecContext(ctx, copyCreate); err != nil {
		t.Fatal(err)
	}

	// from the database to SQLite
	out := s.run(t, "", copyCommand(s.raw, other, "SELECT book_id, author_id, title FROM books", copyTable))
	if got := strings.TrimSpace(s.hide(out)); got != "COPY 4" {
		t.Fatalf("copying from %s to SQLite printed %q, want COPY 4", s.name, got)
	}
	if got := readBooks(t, odb, copyTable); !slices.Equal(got, want) {
		t.Fatalf("SQLite holds %v after the copy, want %v", got, want)
	}

	// and back, into a new table of the database
	_, _ = db.ExecContext(ctx, "DROP TABLE "+copyTable)
	if _, err := db.ExecContext(ctx, copyCreate); err != nil {
		t.Fatalf("making %s on %s: %s", copyTable, s.name, s.hide(err.Error()))
	}
	t.Cleanup(func() { _, _ = db.ExecContext(context.Background(), "DROP TABLE "+copyTable) })
	out = s.run(t, "", copyCommand(other, s.raw, "SELECT book_id, author_id, title FROM "+copyTable, copyTable))
	if got := strings.TrimSpace(s.hide(out)); got != "COPY 4" {
		t.Fatalf("copying from SQLite to %s printed %q, want COPY 4", s.name, got)
	}
	if got := readBooks(t, db, copyTable); !slices.Equal(got, want) {
		t.Fatalf("%s holds %v after the copy, want %v", s.name, got, want)
	}
}

// copyValues holds, for each product, a column whose values a driver gives in
// a form of its own, and a query that reads them back the same way in any time
// zone of the client. The driver of MySQL gives a TIMESTAMP as the clock of the
// session in the zone of the client, and the driver of SQL Server gives a
// UNIQUEIDENTIFIER as 16 bytes in the order that the server keeps them. On
// PostgreSQL, pgx and lib/pq send the rows with COPY. The SQLite type is the
// type of the column on the other side of the copy.
var copyValues = map[string]struct {
	typ, sqliteType, insert, read, want string
}{
	"mysql": {
		typ:        "TIMESTAMP NULL",
		sqliteType: "TIMESTAMP",
		insert:     "(1, '2024-01-02 03:04:05+00:00'), (2, NULL)",
		read:       "SELECT id, UNIX_TIMESTAMP(v) FROM %s ORDER BY id",
		want:       "1|1704164645\n2|<nil>\n",
	},
	"postgres": {
		typ:        "UUID",
		sqliteType: "UUID",
		insert:     "(1, '6f9619ff-8b86-d011-b42d-00c04fc964ff'), (2, NULL)",
		read:       "SELECT id, CAST(v AS TEXT) FROM %s ORDER BY id",
		want:       "1|6f9619ff-8b86-d011-b42d-00c04fc964ff\n2|<nil>\n",
	},
	"sqlserver": {
		typ:        "UNIQUEIDENTIFIER",
		sqliteType: "UUID",
		insert:     "(1, '6F9619FF-8B86-D011-B42D-00C04FC964FF'), (2, NULL)",
		read:       "SELECT id, CAST(v AS VARCHAR(36)) FROM %s ORDER BY id",
		want:       "1|6F9619FF-8B86-D011-B42D-00C04FC964FF\n2|<nil>\n",
	},
}

// TestCopyValues copies the column of copyValues within the database of the
// environment, to SQLite, and back from SQLite. Each copy must keep the
// values. It runs on MySQL, PostgreSQL and SQL Server only, and on
// PostgreSQL once with the driver of the URL and once with lib/pq.
func TestCopyValues(t *testing.T) {
	s, db := openServer(t)
	v, ok := copyValues[s.u.Dialect]
	if !ok {
		t.Skipf("copyValues has no column for %s", s.u.Dialect)
	}
	if !drivers.Registered("sqlite3") {
		t.Skip("this build of usql has no driver sqlite3, which the other side of the copy needs")
	}
	schemes := []string{s.u.SchemeName}
	if s.u.Dialect == "postgres" {
		schemes = append(schemes, "pq")
	}
	_, rest, _ := strings.Cut(s.raw, ":")
	for _, scheme := range schemes {
		t.Run(scheme, func(t *testing.T) {
			if !drivers.Registered(scheme) {
				t.Skipf("this build of usql has no driver %s", scheme)
			}
			copyValuesWith(t, s, db, scheme+":"+rest, v.typ, v.sqliteType, v.insert, v.read, v.want)
		})
	}
}

// copyValuesWith runs TestCopyValues with the URL raw.
func copyValuesWith(t *testing.T, s *testServer, db *sql.DB, raw, typ, sqliteType, insert, read, want string) {
	ctx := context.Background()
	const from, to, back = "usql_copy_from", "usql_copy_to", "usql_copy_back"
	for _, table := range []string{from, to, back} {
		_, _ = db.ExecContext(ctx, "DROP TABLE "+table)
		if _, err := db.ExecContext(ctx, "CREATE TABLE "+table+" (id INTEGER, v "+typ+")"); err != nil {
			t.Fatalf("making %s on %s: %s", table, s.name, s.hide(err.Error()))
		}
		t.Cleanup(func() { _, _ = db.ExecContext(context.Background(), "DROP TABLE "+table) })
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO "+from+" VALUES "+insert); err != nil {
		t.Fatalf("filling %s on %s: %s", from, s.name, s.hide(err.Error()))
	}
	if got := queryText(t, db, fmt.Sprintf(read, from)); got != want {
		t.Fatalf("%s holds %q, want %q", from, got, want)
	}
	copyTo := func(src, dst, query, table string) {
		t.Helper()
		out := s.run(t, "", copyCommand(src, dst, query, table))
		if got := strings.TrimSpace(s.hide(out)); got != "COPY 2" {
			t.Fatalf("copying %q into %s printed %q, want COPY 2", query, table, got)
		}
	}

	// within the database
	copyTo(raw, raw, "SELECT id, v FROM "+from, to)
	if got := queryText(t, db, fmt.Sprintf(read, to)); got != want {
		t.Errorf("the copy within %s holds %q, want %q", s.name, got, want)
	}

	// to SQLite, and back
	other := "sqlite3:" + filepath.ToSlash(filepath.Join(t.TempDir(), "values.db"))
	ou, err := dburl.Parse(other)
	if err != nil {
		t.Fatal(err)
	}
	odb, err := drivers.Open(ctx, ou, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = odb.Close() })
	if _, err := odb.ExecContext(ctx, "CREATE TABLE "+to+" (id INTEGER, v "+sqliteType+")"); err != nil {
		t.Fatal(err)
	}
	copyTo(raw, other, "SELECT id, v FROM "+from, to)
	t.Logf("SQLite holds %q", queryText(t, odb, "SELECT id, CAST(v AS TEXT) FROM "+to+" ORDER BY id"))
	copyTo(other, raw, "SELECT id, v FROM "+to, back)
	if got := queryText(t, db, fmt.Sprintf(read, back)); got != want {
		t.Errorf("the copy from %s to SQLite and back holds %q, want %q", s.name, got, want)
	}
}

// copyCommand is a \copy command. Each argument is in single quotes.
func copyCommand(src, dst, query, table string) string {
	q := func(s string) string {
		return "'" + strings.ReplaceAll(s, "'", `\'`) + "'"
	}
	return `\copy ` + q(src) + " " + q(dst) + " " + q(query) + " " + q(table) + "\n"
}

// copyInScript loads rows as pg_dump writes them, with COPY ... FROM STDIN
// and the rows after it in the script, up to the line \. (W79). The copy
// into a table that does not exist fails, and its rows must not run as
// statements. The table is temporary, so the copy must run on the
// connection of the session.
const copyInScript = "create temp table usql_copy_in (a int, b text);\n" +
	"copy usql_copy_in (a, b) from stdin; select 'rest of the line' as rest;\n" +
	"1\tone\n" +
	"2\t\\N\n" +
	"3\tback\\\\slash\n" +
	"\\.\n" +
	"copy usql_copy_nope (a, b) from stdin;\n" +
	"4\tfour\n" +
	"\\.\n" +
	"select string_agg(coalesce(b, 'null'), ',' order by a) as copied from usql_copy_in;\n"

// TestCopyFromStdin runs copyInScript on a PostgreSQL database, with the
// driver of the URL and with lib/pq, which copy in different ways.
func TestCopyFromStdin(t *testing.T) {
	s, _ := openServer(t)
	if s.u.Dialect != "postgres" {
		t.Skipf("%s is not PostgreSQL", s.name)
	}
	_, rest, _ := strings.Cut(s.raw, ":")
	for _, scheme := range []string{s.u.SchemeName, "pq"} {
		t.Run(scheme, func(t *testing.T) {
			if !drivers.Registered(scheme) {
				t.Skipf("this build of usql has no driver %s", scheme)
			}
			out := s.hide(s.run(t, scheme+":"+rest, copyInScript))
			for _, want := range []string{
				"COPY 3",
				"rest of the line",
				`relation "usql_copy_nope" does not exist`,
				`one,null,back\slash`,
			} {
				if !strings.Contains(out, want) {
					t.Errorf("the output lacks %q:\n%s", want, out)
				}
			}
			if n := strings.Count(out, "error:"); n != 1 {
				t.Errorf("the output has %d errors, want 1:\n%s", n, out)
			}
		})
	}
}

// TestGexec runs \gexec with a query of 64 rows, each a statement. A driver
// that cannot start a query while the rows of another are open, such as
// go-mssqldb, hung when \gexec ran each statement before it had read every
// row. A hang shows as the timeout of go test.
func TestGexec(t *testing.T) {
	s, _ := openExamples(t)
	const script = `SELECT 'SELECT COUNT(*) AS n FROM books' AS q FROM books a, books b, books c \gexec`
	out := s.hide(s.run(t, s.raw, script))
	if n := strings.Count(out, "(1 row)"); n != 64 {
		t.Errorf("\\gexec ran %d statements, want 64:\n%s", n, out)
	}
	if strings.Contains(out, "error:") {
		t.Errorf("\\gexec failed:\n%s", out)
	}
}

// TestMessages checks that usql prints the messages that a server sends beside
// the result of a statement: after an error too, and only once.
func TestMessages(t *testing.T) {
	s, _ := openServer(t)
	var script, exp string
	switch s.u.Dialect {
	case "sqlserver":
		script = `print 'one';
select 2 as two;
raiserror('three', 5, 1);
print 'four' select 1/0 as x;
`
		exp = "one\nPRINT\n two \n-----\n   2\n(1 row)\n\nthree\nRAISERROR\nfour\nerror: sqlserver: 8134: Divide by zero error encountered.\n"
	case "oracle":
		script = `begin dbms_output.put_line('one'); dbms_output.put_line('two'); end;
begin null; end;
begin dbms_output.put_line('three'); raise_application_error(-20001, 'four'); end;
call dbms_output.put_line('five');
`
		exp = "one\ntwo\nBEGIN\nBEGIN\nthree\nerror: oracle: ORA-20001: four\nORA-06512: at line 1\nfive\nCALL\n"
	default:
		t.Skipf("the server %s sends no message that this test reads", s.name)
	}
	if got := s.run(t, s.raw, script); got != exp {
		t.Errorf("expected:\n%s\ngot:\n%s", exp, got)
	}
}
