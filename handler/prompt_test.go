package handler

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/xo/dburl"
	"github.com/xo/rline"
	"github.com/xo/usql/env"
	"github.com/xo/usql/feed"
)

// TestPromptDatabase checks that %/ shows the database of the URL, and that
// %~ shows ~ in place of its name when it is the default database, as psql
// decides it: the database has the name of the user, or PGDATABASE names it.
func TestPromptDatabase(t *testing.T) {
	h, _, _ := newTestHandler(t, feed.NewLines(strings.NewReader("")))
	if err := h.Open(context.Background(), "moderncsqlite:"+filepath.Join(t.TempDir(), "p.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open. The
	// test changes the URL, and the URL of the connection closes it.
	defer func(u *dburl.URL) {
		h.u = u
		h.Close()
	}(h.u)
	tests := []struct {
		url        string
		user       string
		pgdatabase string
		want       string
	}{
		{"postgres://ken@localhost/ken", "", "", "/ken /~"},
		{"postgres://ken@localhost/other", "", "", "/other /other"},
		{"postgres://ken@localhost/other", "", "other", "/other /~"},
		{"postgres://localhost/bob", "bob", "", "/bob /~"},
		{"postgres://localhost/bob", "ken", "", "/bob /bob"},
		{"postgres://ken@localhost", "", "", " "},
	}
	for _, test := range tests {
		u, err := dburl.Parse(test.url)
		if err != nil {
			t.Fatal(err)
		}
		h.u, h.user, h.database = u, &user.User{Username: test.user}, sql.Null[string]{}
		// t.Setenv puts back the value of the environment at the end of
		// the test
		t.Setenv("PGDATABASE", test.pgdatabase)
		if test.pgdatabase == "" {
			if err := os.Unsetenv("PGDATABASE"); err != nil {
				t.Fatal(err)
			}
		}
		if got := h.Prompt("%/ %~"); got != test.want {
			t.Errorf("%s with user %q and PGDATABASE %q: %%/ %%~ = %q, want %q", test.url, test.user, test.pgdatabase, got, test.want)
		}
	}
}

// TestPromptEscapes checks %:name:, %`cmd`, a byte by its code, %[ and %],
// and %R in prompt3.
func TestPromptEscapes(t *testing.T) {
	h, _, _ := newTestHandler(t, feed.NewLines(strings.NewReader("")))
	if err := env.Vars().Set("prompt_test_v", "val"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = env.Vars().Unset("prompt_test_v") })
	tests := []struct {
		prompt string
		want   string
	}{
		{"[%:prompt_test_v:]", "[val]"},
		{"[%:prompt_test_unset:]", "[]"},
		{"[%:prompt_test_v", "[val"},
		{"%27|%033|%0x1b|%0x1B", "\x1b|\x1b|\x1b|\x1b"},
		// the text between %[ and %] goes to the line editor between the
		// bytes 1 and 2, which it draws in no columns
		{"%[%033[1;33m%]db%[%033[0m%]=> ", "\x01\x1b[1;33m\x02db\x01\x1b[0m\x02=> "},
	}
	for _, test := range tests {
		if got := h.Prompt(test.prompt); got != test.want {
			t.Errorf("%q = %q, want %q", test.prompt, got, test.want)
		}
	}
	if got := h.render("[%R]", 3); got != "[]" {
		t.Errorf("%%R in prompt3 = %q, want []", got)
	}
	// a shell is on every system that the tests run on, but the test does
	// not need it to be
	if shell, _ := env.Getshell(); shell == "" {
		t.Log("no shell, so %` is not tested")
		return
	}
	if got, want := h.Prompt("[%`echo hello`]"), "[hello]"; got != want {
		t.Errorf("%%`echo hello` = %q, want %q", got, want)
	}
}

// TestPromptSuperuser checks that %# shows >, in a transaction too. psql
// shows # for a superuser, and usql cannot yet tell a superuser.
func TestPromptSuperuser(t *testing.T) {
	h, _, _ := newTestHandler(t, feed.NewLines(strings.NewReader("")))
	if got := h.Prompt("%#"); got != ">" {
		t.Errorf("%%# = %q, want >", got)
	}
	h.tx = new(sql.Tx)
	t.Cleanup(func() { h.tx = nil })
	if got := h.Prompt("%#"); got != ">" {
		t.Errorf("%%# in a transaction = %q, want >", got)
	}
}

// TestPromptWidth checks that %w writes as many spaces as the last row of
// prompt1 takes on the terminal. The text between %[ and %], and escape
// sequences, take no columns, and a wide character takes two.
func TestPromptWidth(t *testing.T) {
	h, _, _ := newTestHandler(t, feed.NewLines(strings.NewReader("")))
	t.Cleanup(func() {
		_ = env.Vars().SetSetting("prompt1", "%S%N%m%/%R%# ")
		_ = env.Vars().SetSetting("prompt2", "%S%N%m%/%R%# ")
	})
	tests := []struct {
		prompt1 string
		width   int
	}{
		{"ab=> ", 5},
		{"%[%033[1m%]ab%[%033[0m%]=> ", 5},
		{"\x1b[32mab\x1b[0m=> ", 5},
		{"\x1b]0;title\a=> ", 3},
		{"漢字=> ", 7},
		{"first row\nab=> ", 5},
	}
	for _, test := range tests {
		if err := env.Vars().SetSetting("prompt1", test.prompt1); err != nil {
			t.Fatal(err)
		}
		if err := env.Vars().SetSetting("prompt2", "%w|"); err != nil {
			t.Fatal(err)
		}
		h.prompt()
		if got, want := h.render(env.Setting("prompt2"), 2), strings.Repeat(" ", test.width)+"|"; got != want {
			t.Errorf("%%w after prompt1 %q = %q, want %q", test.prompt1, got, want)
		}
	}
}

// TestPromptHistory checks that the answer to \prompt typed at a terminal
// stays out of the history, and that the entries before it stay, in their
// order (W85). The line editor keeps no line of one character, such as the
// answer y, and moves an earlier copy of a line to the newest place, as for
// the answer select 1;.
func TestPromptHistory(t *testing.T) {
	t.Cleanup(func() { _ = env.Vars().Unset("x") })
	tests := []struct {
		keys   string
		answer string
		want   []string
	}{
		{"select 1;\r\\prompt x 'q? '\ry\r\x04", "y", []string{`\prompt x 'q? '`, "select 1;"}},
		{"select 1;\r\\echo hi\r\\prompt x 'q? '\rselect 1;\r\x04", "select 1;", []string{`\prompt x 'q? '`, `\echo hi`, "select 1;"}},
	}
	for _, test := range tests {
		term := &terminal{in: strings.NewReader(test.keys)}
		l, err := rline.New(rline.WithTerminal(term), rline.WithStderr(io.Discard), rline.WithColor(false))
		if err != nil {
			t.Fatal(err)
		}
		h, err := New(l, l, &user.User{}, ".", memfs.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if err := h.Run(); err != nil {
			t.Fatalf("Run: %v", err)
		}
		if got, _ := env.Vars().Get("x"); got != test.answer {
			t.Errorf("x = %q, want %q", got, test.answer)
		}
		// the history is newest first
		if got := l.History(); !slices.Equal(got, test.want) {
			t.Errorf("history = %q, want %q", got, test.want)
		}
		l.Close()
	}
}

// TestSeparator checks that \\ separates a meta command from a meta command
// or a statement after it on the same line, and does nothing itself, as in
// psql.
func TestSeparator(t *testing.T) {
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
	if err := h.RunCommand(`\echo a \\ \echo b`); err != nil {
		t.Fatalf("RunCommand: %v", err)
	}
	if got, want := stdout.String(), "a\nb\n"; got != want {
		t.Errorf("\\echo a \\\\ \\echo b wrote %q, want %q", got, want)
	}
	if err := h.Open(context.Background(), "moderncsqlite:"+filepath.Join(t.TempDir(), "s.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	t.Cleanup(func() { _ = env.Vars().Unset("x") })
	stdout.Reset()
	if err := h.RunCommand(`\set x 7 \\ select :x as n;`); err != nil {
		t.Fatalf("RunCommand: %v", err)
	}
	if got := stdout.String(); !strings.Contains(got, " 7") || !strings.Contains(got, "(1 row)") {
		t.Errorf("\\set x 7 \\\\ select :x as n; wrote %q, want the row 7", got)
	}
	if got := stderr.String(); got != "" {
		t.Errorf("stderr = %q, want nothing", got)
	}
}
