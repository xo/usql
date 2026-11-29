package drivers_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo/dbmeta"
	dbdump "github.com/xo/dbmeta/dump"
	"github.com/xo/dburl"
	"github.com/xo/usql/drivers"
)

// copySource is the table that TestCopyEmbedded copies from. It has more
// rows than two batches of the loader, and NULLs, quotes and bytes.
const copySource = `CREATE TABLE src (id INTEGER PRIMARY KEY, name TEXT, price REAL, data BLOB);
INSERT INTO src
WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 1201)
SELECT i, CASE WHEN i % 7 = 0 THEN NULL ELSE 'it''s ' || i END, i / 4.0, CASE WHEN i % 5 = 0 THEN NULL ELSE x'00ff' END FROM n`

// TestCopyEmbedded copies from SQLite into SQLite and DuckDB with the INSERT
// that dbmeta's loader writes, and checks the refusals of a target that is
// not a table of the database.
func TestCopyEmbedded(t *testing.T) {
	for _, scheme := range []string{"sqlite3", "duckdb"} {
		if !drivers.Registered(scheme) {
			t.Skipf("this build of usql has no driver %s", scheme)
		}
	}
	ctx := context.Background()
	src := openEmbedded(t, "sqlite3", "src")
	src.exec(t, strings.Split(copySource, ";\n")...)
	want := tableText(t, src, "SELECT id, name, price, coalesce(hex(data), '') FROM src ORDER BY id")
	for _, scheme := range []string{"sqlite3", "duckdb"} {
		t.Run(scheme, func(t *testing.T) {
			dst := openEmbedded(t, scheme, "dst")
			dst.exec(t,
				"CREATE TABLE dst (id INTEGER PRIMARY KEY, name TEXT, price DOUBLE, data BLOB, twice INTEGER GENERATED ALWAYS AS (id * 2) VIRTUAL)",
				`CREATE TABLE "Two" (name TEXT, id INTEGER)`,
			)
			copyRows(t, src, dst, "SELECT id, name, price, data FROM src", "dst", 1201)
			if got := tableText(t, dst, "SELECT id, name, price, coalesce(upper(hex(data)), '') FROM dst ORDER BY id"); got != want {
				t.Errorf("the copy differs from the source:\n%s", firstDiff(want, got))
			}
			if got := tableText(t, dst, "SELECT count(*) FROM dst WHERE twice = id * 2"); got != "1201\n" {
				t.Errorf("the generated column has %q rows that are right, want 1201", got)
			}
			copyRows(t, src, dst, "SELECT id, name FROM src WHERE id <= 3", `"Two"(id, name)`, 3)
			if got := tableText(t, dst, `SELECT id, name FROM "Two" ORDER BY id`); got != "1|it's 1\n2|it's 2\n3|it's 3\n" {
				t.Errorf("the copy into two columns holds %q", got)
			}
			if scheme == "sqlite3" {
				// SQLite reads a name between brackets, as SQL Server does,
				// and a dot or a comma between them is part of the name
				dst.exec(t, `CREATE TABLE "Odd.Name" ("a,b" INTEGER, name TEXT)`)
				copyRows(t, src, dst, "SELECT id, name FROM src WHERE id <= 2", "[main].[Odd.Name]([a,b], [name])", 2)
				if got := tableText(t, dst, `SELECT "a,b", name FROM "Odd.Name" ORDER BY 1`); got != "1|it's 1\n2|it's 2\n" {
					t.Errorf("the copy into [main].[Odd.Name] holds %q", got)
				}
			}
			for _, test := range []struct {
				query, table string
				want         error
				text         string
			}{
				{"SELECT id FROM src", "nope", dbmeta.ErrNotFound, "copying into nope: finding the table"},
				{"SELECT id FROM src", "dst(nope)", dbmeta.ErrNotFound, "has no column nope"},
				{"SELECT id, id FROM src", "dst(id, twice)", dbdump.ErrComputedColumn, "twice"},
				{"SELECT id, id FROM src", "dst(id, id)", dbdump.ErrBadValue, "named twice"},
				{"SELECT id FROM src", "dst", nil, "the query gives 1 columns, and the copy into dst fills 4: id, name, price, data"},
				{"SELECT id FROM src", "dst(id", drivers.ErrBadCopyTarget, "dst(id"},
				{"SELECT id FROM src", "a.b.dst", drivers.ErrBadCopyTarget, "more than a schema and a name"},
				{"SELECT 'x'", "dst(id)", dbdump.ErrBadValue, "converting row 1 of the query"},
			} {
				_, err := copyErr(t, src, dst, test.query, test.table)
				if err == nil || test.want != nil && !errors.Is(err, test.want) || !strings.Contains(err.Error(), test.text) {
					t.Errorf("copying %q into %q: %v, want %v with %q", test.query, test.table, err, test.want, test.text)
				}
			}
		})
	}
	// csvq gives every value as text, and the loader converts it to the type
	// of the column
	t.Run("from csvq", func(t *testing.T) {
		if !drivers.Registered("csvq") {
			t.Skip("this build of usql has no driver csvq")
		}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "authors.csv"), []byte("author_id,name,born\n1,Isaac Asimov,1920-01-02\n2,Stephen King,\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		u, err := dburl.Parse("csvq:" + filepath.ToSlash(dir))
		if err != nil {
			t.Fatal(err)
		}
		dst := openEmbedded(t, "sqlite3", "authors")
		dst.exec(t, "CREATE TABLE authors (author_id INTEGER, name TEXT, born DATE)")
		copyRows(t, embeddedDB{u: u}, dst, "SELECT author_id, name, NULLIF(born, '') FROM authors", "authors", 2)
		// dbmeta binds a date for SQLite as the text that a dump writes.
		want := "1|integer|Isaac Asimov|1920-01-02\n2|integer|Stephen King|<nil>\n"
		if got := tableText(t, dst, "SELECT author_id, typeof(author_id), name, CAST(born AS TEXT) FROM authors ORDER BY author_id"); got != want {
			t.Errorf("the copy from csvq holds %q, want %q", got, want)
		}
	})
	t.Run("not modeled", func(t *testing.T) {
		if !drivers.Registered("csvq") {
			t.Skip("this build of usql has no driver csvq")
		}
		u, err := dburl.Parse("csvq:" + filepath.ToSlash(t.TempDir()))
		if err != nil {
			t.Fatal(err)
		}
		_, err = drivers.Copy(ctx, u, u, nil, nil, "SELECT 1", "t")
		var e *drivers.ErrCopyNotModeled
		if !errors.As(err, &e) || !strings.Contains(err.Error(), "cannot copy into csvq") {
			t.Errorf("copying into csvq: %v, want the refusal that names csvq", err)
		}
	})
}

// embeddedDB is a new file of an embedded database. Each helper opens it and
// closes it again, because DuckDB takes one open of a file at a time.
type embeddedDB struct {
	u *dburl.URL
}

// openEmbedded returns a new file of the embedded database of scheme.
func openEmbedded(t *testing.T, scheme, name string) embeddedDB {
	t.Helper()
	u, err := dburl.Parse(scheme + ":" + filepath.ToSlash(filepath.Join(t.TempDir(), name+".db")))
	if err != nil {
		t.Fatal(err)
	}
	return embeddedDB{u: u}
}

// open opens the database, and closes it at the end of the test.
func (e embeddedDB) open(t *testing.T) *sql.DB {
	t.Helper()
	db, err := drivers.Open(context.Background(), e.u, nil, nil)
	if err != nil {
		t.Fatalf("opening %s: %v", e.u, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// exec runs each statement, and closes the database.
func (e embeddedDB) exec(t *testing.T, stmts ...string) {
	t.Helper()
	db := e.open(t)
	defer db.Close()
	for _, stmt := range stmts {
		if _, err := db.ExecContext(context.Background(), stmt); err != nil {
			t.Fatalf("running %q on %s: %v", stmt, e.u.SchemeName, err)
		}
	}
}

// tableText returns the rows of a query, one line for each row, with a | between
// the values.
func tableText(t *testing.T, e embeddedDB, query string) string {
	t.Helper()
	db := e.open(t)
	defer db.Close()
	return queryText(t, db, query)
}

// queryText returns the rows of a query, as tableText does.
func queryText(t *testing.T, db *sql.DB, query string) string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), query)
	if err != nil {
		t.Fatalf("running %q: %v", query, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	vals := make([]any, len(cols))
	for rows.Next() {
		refs := make([]any, len(cols))
		for i := range vals {
			refs[i] = &vals[i]
		}
		if err := rows.Scan(refs...); err != nil {
			t.Fatal(err)
		}
		for i, v := range vals {
			if i > 0 {
				b.WriteByte('|')
			}
			if s, ok := v.([]byte); ok {
				v = string(s)
			}
			fmt.Fprint(&b, v)
		}
		b.WriteByte('\n')
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// copyErr runs query on src and copies its rows into table of dst.
func copyErr(t *testing.T, src, dst embeddedDB, query, table string) (int64, error) {
	t.Helper()
	return drivers.Copy(context.Background(), src.u, dst.u, nil, nil, query, table)
}

// copyRows copies the rows of query into table, and fails unless it copied want
// rows.
func copyRows(t *testing.T, src, dst embeddedDB, query, table string, want int64) {
	t.Helper()
	n, err := copyErr(t, src, dst, query, table)
	if err != nil || n != want {
		t.Fatalf("copying %q into %s %s: %d rows, %v, want %d rows", query, dst.u.SchemeName, table, n, err, want)
	}
}

// firstDiff returns the first line that differs between two texts.
func firstDiff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := range min(len(w), len(g)) {
		if w[i] != g[i] {
			return fmt.Sprintf("line %d: want %q, got %q", i+1, w[i], g[i])
		}
	}
	return fmt.Sprintf("want %d lines, got %d", len(w), len(g))
}
