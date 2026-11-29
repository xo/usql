package handler

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os/user"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/xo/rline"
	"github.com/xo/usql/drivers"
	"github.com/xo/usql/env"
	"github.com/xo/usql/feed"
	"github.com/xo/usql/text"
)

// copyScheme is the name of the driver of TestCopyFromStdin: the ModernC
// SQLite driver, with a CopyFromStdin that inserts each row.
const copyScheme = "usqlcopytest"

// fakeCopy is the CopyFromStdin of the driver of TestCopyFromStdin. dbmeta's
// postgres dialect decides that a statement is a copy, and fakeCopy inserts
// each row of two values into the table of the statement. It fails a copy
// into the table nope before it reads a row, as PostgreSQL fails a copy into
// a table that does not exist.
func fakeCopy(ctx context.Context, conn drivers.DB, sqlstr string, r io.Reader) (int64, error) {
	table := strings.Fields(sqlstr)[1]
	if table == "nope" {
		return 0, errors.New(`relation "nope" does not exist`)
	}
	var n int64
	rows := bufio.NewScanner(r)
	for rows.Scan() {
		a, b, _ := strings.Cut(rows.Text(), "\t")
		if _, err := conn.ExecContext(ctx, "insert into "+table+" values (?, ?)", a, b); err != nil {
			return n, err
		}
		n++
	}
	return n, rows.Err()
}

// registerCopy registers the driver of copyScheme, once.
func registerCopy() {
	if drivers.Registered(copyScheme) {
		return
	}
	d := drivers.Available()["moderncsqlite"]
	d.CopyFromStdin = fakeCopy
	drivers.Register(copyScheme, d)
}

// TestCopyFromStdin runs a script as pg_dump writes it, through a driver
// that copies. The rows of a COPY ... FROM STDIN go to the driver, and none
// runs as a statement or a meta command. The rows of a copy that fails are
// dropped, and the rest of the line of the statement runs after the rows.
func TestCopyFromStdin(t *testing.T) {
	registerCopy()
	stdout, stderr := new(bytes.Buffer), new(bytes.Buffer)
	l, err := rline.New(
		rline.WithStdin(strings.NewReader("")),
		rline.WithStdout(stdout),
		rline.WithStderr(stderr),
		rline.WithColor(false),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	h, err := New(l, feed.NewLines(strings.NewReader("")), &user.User{}, ".", memfs.New(), true)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Open(context.Background(), "moderncsqlite:"+filepath.Join(t.TempDir(), "c.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	// the statements run on SQLite, and dbmeta's postgres dialect says which
	// one is a copy, which goes through fakeCopy
	u := *h.u
	u.SchemeName, u.Dialect = copyScheme, "postgres"
	h.u = &u
	script := strings.Join([]string{
		"create table t (a int, b text);",
		"copy t (a, b) from stdin; select 'rest of the line' as rest;",
		"1\tone",
		"2\tselect 2;",
		"3\t\\echo not a command",
		`\.`,
		"copy nope (a, b) from stdin;",
		"4\tfour",
		`\.`,
		"select count(*) || ' rows' as n from t;",
	}, "\n")
	_ = h.IncludeReader(strings.NewReader(script), "dump.sql")
	out, errs := stdout.String(), stderr.String()
	for _, s := range []string{"COPY 3", "rest of the line", "3 rows"} {
		if !strings.Contains(out, s) {
			t.Errorf("stdout lacks %q:\n%s", s, out)
		}
	}
	if strings.Contains(out, "not a command") {
		t.Errorf("a row ran as a meta command:\n%s", out)
	}
	if want := "error: " + copyScheme + ": relation \"nope\" does not exist\n"; errs != want {
		t.Errorf("stderr = %q, want %q", errs, want)
	}
}

// TestCopyFromStdinTyped types the rows of a COPY ... FROM STDIN at a
// terminal. The handler writes psql's words that ask for the rows, and the
// prompt of the setting prompt3 for each row, and the rows stay out of the
// history.
func TestCopyFromStdinTyped(t *testing.T) {
	registerCopy()
	t.Cleanup(func() { _ = env.Vars().SetSetting("prompt3", ">> ") })
	// the first is the default of prompt3, and %R shows nothing in prompt3,
	// as in psql
	for _, prompt3 := range []string{">> ", "row%R> "} {
		if err := env.Vars().SetSetting("prompt3", prompt3); err != nil {
			t.Fatal(err)
		}
		shown := strings.ReplaceAll(prompt3, "%R", "")
		term := &terminal{in: strings.NewReader("copy t (a, b) from stdin;\r5\r66\r\\.\rselect count(*) || ' rows' as n from t;\r\x04")}
		l, err := rline.New(rline.WithTerminal(term), rline.WithColor(false))
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		h, err := New(l, l, &user.User{}, ".", memfs.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if !h.Interactive() {
			t.Fatal("the handler is not interactive")
		}
		if err := h.Open(context.Background(), "moderncsqlite:"+filepath.Join(t.TempDir(), "c.db")); err != nil {
			t.Fatal(err)
		}
		// Windows cannot remove the file of the database while it is open
		defer h.Close()
		// the statements run on SQLite, and dbmeta's postgres dialect says
		// which one is a copy, which goes through fakeCopy
		u := *h.u
		u.SchemeName, u.Dialect = copyScheme, "postgres"
		h.u = &u
		if err := h.RunCommand("create table t (a int, b text);"); err != nil {
			t.Fatal(err)
		}
		if err := h.Run(); err != nil {
			t.Fatalf("Run: %v", err)
		}
		out := term.out.String()
		for _, s := range []string{text.CopyIntro, shown + "5", shown + "66", "COPY 2", "2 rows"} {
			if !strings.Contains(strings.ReplaceAll(out, "\r\n", "\n"), s) {
				t.Errorf("prompt3 %q: the terminal lacks %q:\n%s", prompt3, s, out)
			}
		}
		// the history is newest first. The line editor keeps no line of one
		// character, such as the row 5, and the handler drops the row 66.
		got := strings.Join(l.History(), " | ")
		if want := "select count(*) || ' rows' as n from t; | copy t (a, b) from stdin;"; got != want {
			t.Errorf("prompt3 %q: history = %q, want %q", prompt3, got, want)
		}
	}
}
