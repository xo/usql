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
	"github.com/xo/usql/drivers"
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

// TestPromptSuperuser checks that %# shows # for a superuser and >
// otherwise, in a transaction too, as psql does.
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
	h.superuser = true
	if got := h.Prompt("%#"); got != "#" {
		t.Errorf("%%# for a superuser = %q, want #", got)
	}
}

// TestPromptSuperuserSQLite checks that %# shows > on SQLite, which has no
// superuser, and that the handler forgets a superuser when it disconnects.
// dbmeta has no statement for SQLite, so the handler runs none.
func TestPromptSuperuserSQLite(t *testing.T) {
	h, _, _ := newTestHandler(t, feed.NewLines(strings.NewReader("")))
	// the handler reads the superuser only for a prompt at a terminal
	h.iactive = true
	h.superuser = true
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "s.db")); err != nil {
		t.Fatal(err)
	}
	if got := h.Prompt("%#"); got != ">" {
		t.Errorf("%%# on SQLite = %q, want >", got)
	}
	h.superuser = true
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	if h.superuser {
		t.Error("after the connection closed, the handler still has a superuser")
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

// TestPromptLine checks that %l shows the number of the line in the current
// statement, as psql's %l does. prompt2 shows the number of the row after
// the one of prompt1, and prompt3 shows the number of the last line of the
// statement that runs.
func TestPromptLine(t *testing.T) {
	h, _, _ := newTestHandler(t, feed.NewLines(strings.NewReader("")))
	tests := []struct {
		it   feed.Item
		want [3]string
	}{
		{feed.Item{}, [3]string{"1", "2", "1"}},
		// a statement with no ';' goes on, on the line after its last. An
		// empty line is not counted, as in psql.
		{feed.Item{Text: "select\n\n1"}, [3]string{"3", "4", "3"}},
		// the line of the ';' is the line of the statement that runs
		{feed.Item{Text: "copy t\nfrom stdin;", Terminated: true}, [3]string{"2", "3", "2"}},
	}
	for _, test := range tests {
		h.lines = 0
		h.countLines(test.it)
		for i, want := range test.want {
			if got := h.render("%l", i+1); got != want {
				t.Errorf("%%l in prompt%d after %q = %q, want %q", i+1, test.it.Text, got, want)
			}
		}
	}
}

// TestPromptLineInput checks %l in the prompt of each read, as lines are
// read and run. The count starts again after a statement is sent, after a
// meta command and after an interrupt. A comment before a statement and an
// empty line are not counted, as in psql.
func TestPromptLineInput(t *testing.T) {
	r := &promptLines{lines: []string{
		"select",
		"1",
		"",
		"2;",
		"-- note",
		`select 1 \echo x`,
		"select",
		"^C",
		// an entry of two rows, as the line editor reads it
		"select\n1",
		`\r`,
	}}
	h, _, _ := newTestHandler(t, r)
	var err error
	h.src, err = feed.NewSource(r, drivers.Language(nil), func() string {
		return h.render("%l", 1) + "/" + h.render("%l", 2)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := []string{
		"1/2", "2/3", "3/4", "3/4",
		// after the statement of four lines is sent
		"1/2", "1/2",
		// after \echo
		"1/2", "2/3",
		// after the interrupt
		"1/2", "3/4",
		// after \r, at the end of the input
		"1/2",
	}
	if !slices.Equal(r.prompts, want) {
		t.Errorf("prompts = %q, want %q", r.prompts, want)
	}
}

// promptLines is a feed.LineReader of lines that keeps the prompt of each
// read. The line ^C is an interrupt.
type promptLines struct {
	lines   []string
	prompts []string
}

// ReadLine returns the next line.
func (r *promptLines) ReadLine(prompt string) (string, error) {
	r.prompts = append(r.prompts, prompt)
	if len(r.lines) == 0 {
		return "", io.EOF
	}
	line := r.lines[0]
	r.lines = r.lines[1:]
	if line == "^C" {
		return "", rline.ErrInterrupted
	}
	return line, nil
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

// TestPromptInterrupted checks that Ctrl-C at \prompt leaves the variable as it
// was, prints no error, and goes back to the prompt, as in psql (W101).
func TestPromptInterrupted(t *testing.T) {
	t.Cleanup(func() {
		_ = env.Vars().Unset("x")
		_ = env.Vars().Unset("y")
	})
	for _, cmd := range []string{`\prompt x`, `\prompt -int x`, `\prompt -password x`} {
		if err := env.Vars().Set("x", "before"); err != nil {
			t.Fatal(err)
		}
		_ = env.Vars().Unset("y")
		stderr := new(bytes.Buffer)
		term := &terminal{in: strings.NewReader(cmd + "\r12\x03\\set y after\r\x04")}
		l, err := rline.New(rline.WithTerminal(term), rline.WithStderr(stderr), rline.WithColor(false))
		if err != nil {
			t.Fatal(err)
		}
		h, err := New(l, l, &user.User{}, ".", memfs.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if err := h.Run(); err != nil {
			t.Fatalf("%s: Run: %v", cmd, err)
		}
		if got, _ := env.Vars().Get("x"); got != "before" {
			t.Errorf("%s: x = %q, want %q", cmd, got, "before")
		}
		if got := stderr.String(); strings.Contains(got, "error") {
			t.Errorf("%s: expected no error, got: %q", cmd, got)
		}
		if got, _ := env.Vars().Get("y"); got != "after" {
			t.Errorf("%s: expected the next command to run, y = %q", cmd, got)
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

// setPrompt2 sets prompt2 for a test, and puts back its value at the end.
func setPrompt2(t *testing.T, prompt2 string) {
	t.Helper()
	old := env.Setting("prompt2")
	t.Cleanup(func() { _ = env.Vars().SetSetting("prompt2", old) })
	if err := env.Vars().SetSetting("prompt2", prompt2); err != nil {
		t.Fatal(err)
	}
}

// TestRowPrompt checks the prompt2 of each row of an entry after a line end,
// with %l and %R for that row, as psql shows them (W26, W3).
func TestRowPrompt(t *testing.T) {
	setPrompt2(t, "%l%R> ")
	tests := []struct {
		pending string
		lines   int
		before  string
		want    string
	}{
		{"", 0, "select 'a\n", "2'> "},
		{"", 0, "select 'a\nb\n", "3'> "},
		{"", 0, "select (1,\n", "2(> "},
		{"", 0, "select 1 /* x\n", "2*> "},
		{"", 0, "select \"a\n", "2\"> "},
		{"", 0, "select $$a\n", "2$> "},
		{"", 0, "select 1\n", "2-> "},
		// an empty line is not counted
		{"", 0, "select (1,\n\n", "2(> "},
		// a comment before a statement is not part of it
		{"", 0, "-- note\nselect (1,\n", "2(> "},
		// the text of \e that the source holds and has not fed comes first
		{"select (1,\n2\n", 0, "3,\n", "4(> "},
		// a statement that ends before the open one does not count
		{"", 0, "select 1;\nselect 'a\n", "2'> "},
		{"", 0, "select (1); select (\n", "2(> "},
		{"", 0, "select 1;\n", "1-> "},
		// the lines that the handler counted go on, until a ';' or a meta
		// command
		{"", 2, "x\n", "4-> "},
		{"", 2, "x;\ny\n", "2-> "},
		{"", 2, "x \\echo a\ny\n", "2-> "},
	}
	for _, test := range tests {
		h, _, _ := newTestHandler(t, feed.NewLines(strings.NewReader("")))
		h.Push(test.pending)
		h.lines = test.lines
		if got := h.RowPrompt(test.before); got != test.want {
			t.Errorf("pending %q, %d lines, before %q: RowPrompt = %q, want %q", test.pending, test.lines, test.before, got, test.want)
		}
	}
	// a row of raw input, as for \prompt, keeps the marker
	h, _, _ := newTestHandler(t, feed.NewLines(strings.NewReader("")))
	h.reading = true
	if got := h.RowPrompt("a\n"); got != "" {
		t.Errorf("RowPrompt while reading raw input = %q, want nothing", got)
	}
}

// TestRowPromptTyped types an entry of three rows at a terminal, and checks
// that the line editor draws the prompt2 of each row after a line end, with
// its own %l and %R.
func TestRowPromptTyped(t *testing.T) {
	setPrompt2(t, "%l%R> ")
	term := &terminal{in: strings.NewReader("select 'a\rb\r' as x;\r\x04")}
	var h *Handler
	l, err := rline.New(
		rline.WithTerminal(term),
		rline.WithStderr(io.Discard),
		rline.WithColor(false),
		rline.WithPrompt("", ""),
		rline.WithContinue(func(text string) bool { return h.Continue(text) }),
		rline.WithRowPrompt(func(before string) string { return h.RowPrompt(before) }),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if h, err = New(l, l, &user.User{}, ".", memfs.New(), true); err != nil {
		t.Fatal(err)
	}
	if err := h.Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	out := strings.ReplaceAll(cursorForward.ReplaceAllString(term.out.String(), ""), "\r\n", "\n")
	for _, s := range []string{"2'> b", "3'> ' as x;"} {
		if !strings.Contains(out, s) {
			t.Errorf("the terminal lacks %q:\n%q", s, out)
		}
	}
	if got := l.History(); len(got) == 0 || got[0] != "select 'a\nb\n' as x;" {
		t.Errorf("history = %q, want the entry of three rows first", got)
	}
}
