package handler

import (
	"context"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/xo/dbmeta"
	"github.com/xo/dburl"
	"github.com/xo/rline"
	"github.com/xo/usql/env"
	"github.com/xo/usql/feed"
)

// TestResultVars sets ERROR, SQLSTATE, ROW_COUNT, LAST_ERROR_MESSAGE and
// LAST_ERROR_SQLSTATE after each statement, as psql does. A statement that
// succeeds keeps the last error. SQLite gives no SQLSTATE, so the SQLSTATE of
// its error is empty.
func TestResultVars(t *testing.T) {
	h, _, _ := newConfigHandler(t)
	if err := h.Open(context.Background(), "moderncsqlite:"+filepath.Join(t.TempDir(), "v.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	const lastErr = "no such column: nope"
	for _, test := range []struct {
		stmt string
		// want holds the values of ERROR, SQLSTATE, ROW_COUNT,
		// LAST_ERROR_MESSAGE and LAST_ERROR_SQLSTATE
		want [5]string
	}{
		{"create table t (a int);", [5]string{"false", "00000", "0", "", "00000"}},
		{"insert into t values (1), (2);", [5]string{"false", "00000", "2", "", "00000"}},
		{"select nope from t;", [5]string{"true", "", "0", lastErr, ""}},
		{"select * from t;", [5]string{"false", "00000", "2", lastErr, ""}},
		{"insert into nope values (1);", [5]string{"true", "", "0", "no such table: nope", ""}},
	} {
		// the last error is none yet, as when usql starts
		if test.stmt == "create table t (a int);" {
			_ = env.Vars().Set("LAST_ERROR_MESSAGE", "")
			_ = env.Vars().Set("LAST_ERROR_SQLSTATE", "00000")
		}
		_ = h.RunCommand(test.stmt)
		for i, name := range []string{"ERROR", "SQLSTATE", "ROW_COUNT", "LAST_ERROR_MESSAGE", "LAST_ERROR_SQLSTATE"} {
			if got, _ := env.Vars().Get(name); got != test.want[i] {
				t.Errorf("%s: %s = %q, want %q", test.stmt, name, got, test.want[i])
			}
		}
	}
}

// TestConnVars sets DBNAME, HOST, PORT, USER and SERVER_VERSION_NAME when
// the handler connects, from the URL and from the version that dbmeta reads,
// and unsets them when it disconnects, as psql does. SQLite has no version
// number, so SERVER_VERSION_NUM is not set.
func TestConnVars(t *testing.T) {
	h, _, _ := newConfigHandler(t)
	name := filepath.Join(t.TempDir(), "c.db")
	if err := h.Open(context.Background(), "moderncsqlite:"+name); err != nil {
		t.Fatal(err)
	}
	get := func(name string) (string, bool) {
		return env.Vars().Get(name)
	}
	for _, test := range []struct{ name, want string }{
		{"DBNAME", name},
		{"HOST", ""},
		{"PORT", ""},
		{"USER", ""},
	} {
		if got, ok := get(test.name); !ok || got != test.want {
			t.Errorf("%s = %q (set %t), want %q", test.name, got, ok, test.want)
		}
	}
	if got, _ := get("SERVER_VERSION_NAME"); !strings.HasPrefix(got, "3.") {
		t.Errorf("SERVER_VERSION_NAME = %q, want the version of SQLite 3", got)
	}
	if got, ok := get("SERVER_VERSION_NUM"); ok {
		t.Errorf("SERVER_VERSION_NUM = %q, want it unset on SQLite", got)
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	for _, name := range connVars {
		if got, ok := get(name); ok {
			t.Errorf("after the connection closed, %s = %q, want it unset", name, got)
		}
	}
}

// TestServerVersionNum sets SERVER_VERSION_NUM from the version that the
// model of the database holds, in the form that dbmeta builds for it. The
// test opens SQLite and gives the handler the model of PostgreSQL 18.6, so
// that no PostgreSQL server is needed.
func TestServerVersionNum(t *testing.T) {
	h, _, _ := newConfigHandler(t)
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "n.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open. The
	// test changes the URL, and the URL of the connection closes it.
	defer func(u *dburl.URL) {
		h.u = u
		h.Close()
	}(h.u)
	u, err := dburl.Parse("postgres://localhost/app")
	if err != nil {
		t.Fatal(err)
	}
	var vs dbmeta.VersionSet
	vs.Set("", dbmeta.Version{Parts: []uint32{18, 6}})
	if h.meta, err = dbmeta.New(dbmeta.Dialect(u.Dialect), vs); err != nil {
		t.Fatal(err)
	}
	h.u = u
	h.setConnVars(context.Background())
	if got, _ := env.Vars().Get("SERVER_VERSION_NUM"); got != "180006" {
		t.Errorf("SERVER_VERSION_NUM = %q, want 180006", got)
	}
}

// TestURLFields reads the host, the port, the database and the user of a
// URL, as dburl reads them, for the variables of the connection.
func TestURLFields(t *testing.T) {
	for _, test := range []struct {
		url  string
		want [4]string
	}{
		{"postgres://bob:secret@db.example:5433/app", [4]string{"db.example", "5433", "app", "bob"}},
		{"mysql://ann@db.example/shop", [4]string{"db.example", "", "shop", "ann"}},
		{"sq:/tmp/x.db", [4]string{"", "", "/tmp/x.db", ""}},
	} {
		u, err := dburl.Parse(test.url)
		if err != nil {
			t.Fatal(err)
		}
		host, port, dbname, user := urlFields(u)
		if got := [4]string{host, port, dbname, user}; got != test.want {
			t.Errorf("%s: urlFields = %q, want %q", test.url, got, test.want)
		}
	}
}

// TestPromptInInclude runs \prompt in a file of \i. The answer comes from
// the input of the handler that runs the file, as psql reads it from the
// standard input with -f, and not from the next line of the file. For -f, the
// handler reads no input of its own, and the answer comes from the standard
// input. For a pipe, the answer is the next line of the pipe.
func TestPromptInInclude(t *testing.T) {
	const script = "\\prompt who 'Name: '\n\\echo got :who\n\\echo next\n"
	for _, test := range []struct {
		name string
		// stdin is the standard input, and pipe is set when the handler
		// reads it, as for a pipe. Otherwise the handler reads nothing, as
		// for -f.
		stdin string
		pipe  bool
	}{
		{"file of -f", "Bob\n", false},
		{"pipe", "\\i " + "SCRIPT" + "\nBob\n\\echo after\n", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			name := filepath.Join(dir, "p.sql")
			if err := os.WriteFile(name, []byte(script), 0o600); err != nil {
				t.Fatal(err)
			}
			// a backslash of a Windows path would start a meta command, and
			// Windows opens a path with forward slashes too
			stdin := strings.ReplaceAll(test.stdin, "SCRIPT", filepath.ToSlash(name))
			l, stdout := newPromptLine(t, stdin)
			var r feed.LineReader = feed.NewLines(strings.NewReader(""))
			if test.pipe {
				r = l
			}
			h, err := New(l, r, &user.User{}, dir, memfs.New(), true)
			if err != nil {
				t.Fatal(err)
			}
			if test.pipe {
				err = h.Run()
			} else {
				err = h.Include(name, false)
			}
			if err != nil {
				t.Fatal(err)
			}
			want := "got Bob\nnext\n"
			if test.pipe {
				want += "after\n"
			}
			if got := stdout.String(); got != want {
				t.Errorf("stdout = %q, want %q", got, want)
			}
		})
	}
}

// newPromptLine returns a line editor that reads stdin and writes to the
// buffer that it returns.
func newPromptLine(t *testing.T, stdin string) (*rline.Prompt, *strings.Builder) {
	t.Helper()
	stdout := new(strings.Builder)
	l, err := rline.New(
		rline.WithStdin(strings.NewReader(stdin)),
		rline.WithStdout(stdout),
		rline.WithStderr(stdout),
		rline.WithColor(false),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l, stdout
}
