package handler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/xo/rline"
	"github.com/xo/usql/env"
	"github.com/xo/usql/feed"
	"github.com/xo/usql/text"
)

// TestRunCommandMetaCommand checks that the text of -c runs a meta command
// that stands alone.
func TestRunCommandMetaCommand(t *testing.T) {
	// stdout captures what the meta command writes
	stdout := new(bytes.Buffer)
	l, err := rline.New(
		rline.WithStdin(strings.NewReader("")),
		rline.WithStdout(stdout),
		rline.WithStderr(io.Discard),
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
	if err := h.RunCommand(`\echo hello`); err != nil {
		t.Fatalf("RunCommand: %v", err)
	}
	if got, want := stdout.String(), "hello\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

// TestHistory checks that \hist writes the history oldest first, with the
// number of each entry, and only the last entries when it is given a count,
// and that \s writes it as psql does, to the output or to a file.
func TestHistory(t *testing.T) {
	// a meta command reads a backslash as the start of another command, so
	// the path of the file is written with forward slashes, which Windows
	// also takes
	file := filepath.ToSlash(filepath.Join(t.TempDir(), "history.txt"))
	tests := []struct {
		cmd  string
		want string
		err  string
	}{
		{`\hist`, "    1  select 1;\n    2  select\n       2;\n    3  \\dt\n", ""},
		{`\hist 2`, "    2  select\n       2;\n    3  \\dt\n", ""},
		{`\history 9`, "    1  select 1;\n    2  select\n       2;\n    3  \\dt\n", ""},
		{`\history 0`, "", ""},
		{`\history x`, "", `\history: "x" is not a count`},
		{`\hist x`, "", `\hist: "x" is not a count`},
		{`\s`, "select 1;\nselect\n2;\n\\dt\n", ""},
		{`\s ` + file, "Wrote history to file \"" + file + "\".\n", ""},
	}
	for _, test := range tests {
		t.Run(test.cmd, func(t *testing.T) {
			stdout := new(bytes.Buffer)
			l, err := rline.New(
				rline.WithStdin(strings.NewReader("")),
				rline.WithStdout(stdout),
				rline.WithStderr(io.Discard),
				rline.WithColor(false),
			)
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			for _, entry := range []string{"select 1;", "select\n2;", `\dt`} {
				l.AddHistory(entry)
			}
			h, err := New(l, feed.NewLines(strings.NewReader("")), &user.User{}, ".", memfs.New(), true)
			if err != nil {
				t.Fatal(err)
			}
			err = h.RunCommand(test.cmd)
			switch {
			case test.err != "" && (err == nil || err.Error() != test.err):
				t.Fatalf("RunCommand = %v, want %q", err, test.err)
			case test.err == "" && err != nil:
				t.Fatalf("RunCommand: %v", err)
			}
			if got := stdout.String(); got != test.want {
				t.Errorf("stdout = %q, want %q", got, test.want)
			}
		})
	}
	// \s FILE wrote the history as \s writes it to the output
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(b), "select 1;\nselect\n2;\n\\dt\n"; got != want {
		t.Errorf("%s = %q, want %q", file, got, want)
	}
}

// TestErrVerbose checks that \errverbose says that there is no error before a
// statement fails, and then writes the error of the last statement that
// failed, as the driver gives it.
func TestErrVerbose(t *testing.T) {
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
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "e.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	if err := h.RunCommand(`\errverbose`); err != nil {
		t.Fatal(err)
	}
	if got, want := stdout.String(), "There is no previous error.\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	// SQLite cannot describe a query without running it
	if err := h.RunCommand(`select 1 as a \gdesc`); err == nil || !strings.Contains(err.Error(), `\gdesc: describing a query without running it is not supported`) {
		t.Errorf("\\gdesc on SQLite = %v, want the refusal", err)
	}
	_ = h.RunCommand(`select * from nope;`)
	stderr.Reset()
	if err := h.RunCommand(`\errverbose`); err != nil {
		t.Fatal(err)
	}
	if got, want := stderr.String(), sqliteErrVerbose; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

// TestGsetRows checks that \gset refuses a query that returns no row or more
// than one, as psql does, and sets the variables from a single row.
func TestGsetRows(t *testing.T) {
	l, err := rline.New(
		rline.WithStdin(strings.NewReader("")),
		rline.WithStdout(new(bytes.Buffer)),
		rline.WithStderr(new(bytes.Buffer)),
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
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "g.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	if err := h.RunCommand(`select 1 as gset_a where 1 = 0 \gset`); !errors.Is(err, text.ErrNoRowsGset) {
		t.Errorf("\\gset with no rows = %v, want %v", err, text.ErrNoRowsGset)
	}
	if err := h.RunCommand(`select 1 as gset_a union all select 2 \gset`); !errors.Is(err, text.ErrTooManyRows) {
		t.Errorf("\\gset with two rows = %v, want %v", err, text.ErrTooManyRows)
	}
	// a setting of usql is not a variable, so \gset fails, and a script
	// that ends with it exits with an error
	if err := h.RunCommand(`select 'more' as pager \gset`); err == nil || !strings.Contains(err.Error(), `use \uset pager`) {
		t.Errorf("\\gset of the setting pager = %v, want the error of \\set", err)
	}
	if err := h.RunCommand(`select 'on' as "ON_ERROR_STOP" \gset`); err == nil || !strings.Contains(err.Error(), `use \uset on_error_stop`) {
		t.Errorf("\\gset of ON_ERROR_STOP = %v, want the error of \\set", err)
	}
	if err := h.RunCommand(`select 7 as gset_a \gset`); err != nil {
		t.Fatal(err)
	}
	if got, _ := env.Vars().Get("gset_a"); got != "7" {
		t.Errorf("gset_a = %q, want 7", got)
	}
	_ = env.Vars().Unset("gset_a")
}

// TestQueryBufferRaw checks that \p and \w write the query buffer with its
// variables replaced, as it is sent, and as it was written with -raw. \raw is
// \p -raw, \exec is \p, and -exec is not an option.
func TestQueryBufferRaw(t *testing.T) {
	stdout := new(bytes.Buffer)
	l, err := rline.New(
		rline.WithStdin(strings.NewReader("")),
		rline.WithStdout(stdout),
		rline.WithStderr(new(bytes.Buffer)),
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
	dir := t.TempDir()
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(dir, "q.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	if err := env.Vars().Set("qbuf_x", "42"); err != nil {
		t.Fatal(err)
	}
	defer env.Vars().Unset("qbuf_x")
	// a meta command reads a backslash as the start of another command, so
	// the paths are written with forward slashes, which Windows also takes
	exp, raw := filepath.ToSlash(filepath.Join(dir, "exp.sql")), filepath.ToSlash(filepath.Join(dir, "raw.sql"))
	// the buffer holds the query
	if err := h.RunCommand(`select :qbuf_x as v \p \p -raw \raw \exec \w ` + exp + ` \w -raw ` + raw); err != nil {
		t.Fatal(err)
	}
	if want := "select 42 as v\nselect :qbuf_x as v\nselect :qbuf_x as v\nselect 42 as v\n"; !strings.HasPrefix(stdout.String(), want) {
		t.Errorf("stdout = %q, want it to start with %q", stdout.String(), want)
	}
	for file, want := range map[string]string{exp: "select 42 as v\n", raw: "select :qbuf_x as v\n"} {
		if b, err := os.ReadFile(file); err != nil || string(b) != want {
			t.Errorf("%s = %q, %v, want %q", file, b, err, want)
		}
	}
	// the buffer is empty, and the last query is written
	stdout.Reset()
	if err := h.RunCommand(`\p \p -raw`); err != nil {
		t.Fatal(err)
	}
	if got, want := stdout.String(), "select 42 as v\nselect :qbuf_x as v\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	for _, cmd := range []string{`\p -exec`, `\w -exec ` + exp, `\e -exec`} {
		if err := h.RunCommand(cmd); err == nil || err.Error() != `invalid option "exec"` {
			t.Errorf("%s = %v, want invalid option", cmd, err)
		}
	}
}

// TestRestrict runs a script as pg_dump writes it. Between \restrict and
// \unrestrict, statements run and meta commands do not, and only the same key
// leaves restricted mode.
func TestRestrict(t *testing.T) {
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
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "r.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	script := strings.Join([]string{
		`\unrestrict abc`,
		`\restrict abc`,
		`\echo blocked`,
		`select 'ran' as statement;`,
		`\unrestrict wrong`,
		`\unrestrict abc`,
		`\echo after`,
	}, "\n")
	_ = h.IncludeReader(strings.NewReader(script), "dump.sql")
	out := stdout.String()
	for _, s := range []string{"ran", "after"} {
		if !strings.Contains(out, s) {
			t.Errorf("stdout lacks %q:\n%s", s, out)
		}
	}
	if strings.Contains(out, "blocked") {
		t.Errorf("\\echo ran in restricted mode:\n%s", out)
	}
	errs := stderr.String()
	for _, s := range []string{
		`\unrestrict: not currently in restricted mode`,
		`backslash commands are restricted: only \unrestrict is allowed`,
		`\unrestrict: wrong key`,
	} {
		if !strings.Contains(errs, s) {
			t.Errorf("stderr lacks %q:\n%s", s, errs)
		}
	}
	if h.restrictKey != "" {
		t.Errorf("restricted after \\unrestrict abc")
	}
}

// TestPromptTransaction checks that %x in the prompt is ? with no
// connection, nothing outside a transaction, and * inside the transaction of
// \begin. The ModernC SQLite driver cannot read the state of a transaction
// that BEGIN starts.
func TestPromptTransaction(t *testing.T) {
	l, err := rline.New(
		rline.WithStdin(strings.NewReader("")),
		rline.WithStdout(new(bytes.Buffer)),
		rline.WithStderr(new(bytes.Buffer)),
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
	if got := h.Prompt("[%x]"); got != "[?]" {
		t.Errorf("%%x with no connection = %q, want [?]", got)
	}
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "x.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	for _, test := range []struct {
		cmd  string
		want string
	}{
		{"", "[]"},
		{`\begin`, "[*]"},
		{`select 1;`, "[*]"},
		{`\commit`, "[]"},
	} {
		if test.cmd != "" {
			if err := h.RunCommand(test.cmd); err != nil {
				t.Fatalf("%s: %v", test.cmd, err)
			}
		}
		if got := h.Prompt("[%x]"); got != test.want {
			t.Errorf("%%x after %q = %q, want %q", test.cmd, got, test.want)
		}
	}
}

// TestEndOfTypedInput checks that Ctrl-D on an empty entry at a terminal
// writes psql's \q and the line end, or only the line end when quiet is on,
// so that the shell prompt starts on a row of its own.
func TestEndOfTypedInput(t *testing.T) {
	t.Cleanup(func() { _ = env.Vars().SetSetting("quiet", "off") })
	for _, quiet := range []string{"off", "on"} {
		if err := env.Vars().SetSetting("quiet", quiet); err != nil {
			t.Fatalf("setting quiet: %v", err)
		}
		term := &terminal{in: strings.NewReader("\x04")}
		l, err := rline.New(rline.WithTerminal(term), rline.WithColor(false))
		if err != nil {
			t.Fatal(err)
		}
		h, err := New(l, l, &user.User{}, ".", memfs.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if !h.Interactive() {
			t.Fatal("the handler is not interactive")
		}
		if err := h.Run(); err != nil {
			t.Fatalf("quiet %s: Run: %v", quiet, err)
		}
		l.Close()
		// rline writes a line end to a Terminal as a carriage return and a
		// line feed, as the ONLCR flag of a Unix terminal does (its D152)
		out := strings.ReplaceAll(term.out.String(), "\r\n", "\n")
		switch {
		case !strings.HasSuffix(out, "\n"):
			t.Errorf("quiet %s: the output %q does not end with a line end", quiet, out)
		case quiet == "off" && !strings.HasSuffix(out, "\\q\n"):
			t.Errorf("quiet off: the output %q does not end with \\q and a line end", out)
		case quiet == "on" && strings.Contains(out, `\q`):
			t.Errorf("quiet on: the output %q has \\q", out)
		}
	}
}

// TestEchoNoNewline checks that the text of \echo -n and \warn -n stays on
// the row, and that the prompt after it starts in the column after the text,
// as in psql (W5). A key typed at that prompt makes rline draw the line again.
// The prompt must start in that column each time, and not at the left edge,
// where it would draw over the text.
func TestEchoNoNewline(t *testing.T) {
	const prompt = "(not connected)=> "
	for _, cmd := range []string{"echo", "warn"} {
		// The keys run the command, type x, erase it, and end the input.
		term := &terminal{in: strings.NewReader(`\` + cmd + " -n foo\rx\x7f\x04")}
		l, err := rline.New(
			rline.WithTerminal(term),
			rline.WithStderr(&term.out),
			rline.WithColor(false),
		)
		if err != nil {
			t.Fatal(err)
		}
		h, err := New(l, l, &user.User{}, ".", memfs.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if err := h.Run(); err != nil {
			t.Fatalf("\\%s: Run: %v", cmd, err)
		}
		l.Close()
		out := term.out.String()
		i := strings.Index(out, "\nfoo")
		if i == -1 {
			t.Fatalf("\\%s: the output %q has no row that starts with foo", cmd, out)
		}
		cols := promptColumns(out[i+1:], prompt)
		if len(cols) == 0 {
			t.Fatalf("\\%s: no prompt after foo in %q", cmd, out[i:])
		}
		for _, col := range cols {
			if col != len("foo") {
				t.Errorf("\\%s: a prompt starts in column %d, not %d, in %q", cmd, col, len("foo"), out[i:])
			}
		}
		// Since rline v0.15.0, rline writes the prompt once, and a draw moves
		// the cursor past it from the left edge (rline's D90). Each such move
		// must pass the text and the prompt, or the line draws over them.
		starts := redrawColumns(out[i+1:])
		if len(starts) == 0 {
			t.Fatalf("\\%s: the line is not drawn again after foo in %q", cmd, out[i:])
		}
		for _, col := range starts {
			if want := len("foo") + len(prompt); col < want {
				t.Errorf("\\%s: a draw starts in column %d, before column %d, in %q", cmd, col, want, out[i:])
			}
		}
	}
}

// redrawColumns returns the column that the cursor reaches after each
// carriage return of out that the cursor moves forward from, with one or more
// sequences ESC [ n C.
func redrawColumns(out string) []int {
	re := regexp.MustCompile(`\r((?:\x1b\[[0-9]*C)+)`)
	num := regexp.MustCompile(`\x1b\[([0-9]*)C`)
	var cols []int
	for _, m := range re.FindAllStringSubmatch(out, -1) {
		col := 0
		for _, n := range num.FindAllStringSubmatch(m[1], -1) {
			v, err := strconv.Atoi(n[1])
			if err != nil {
				v = 1
			}
			col += v
		}
		cols = append(cols, col)
	}
	return cols
}

// promptColumns returns the column of the cursor at each place where prompt
// starts in out. out must start at the left edge. It follows only what rline
// writes here: text of one column for each byte, the carriage return, the
// line end, and the control sequences that move the cursor along the row.
// Other control sequences take no column.
func promptColumns(out, prompt string) []int {
	var cols []int
	col := 0
	for i := 0; i < len(out); i++ {
		switch {
		case strings.HasPrefix(out[i:], prompt):
			cols = append(cols, col)
			col += len(prompt)
			i += len(prompt) - 1
		case out[i] == '\r' || out[i] == '\n':
			col = 0
		case out[i] == '\b':
			col = max(col-1, 0)
		case out[i] == '\x1b' && i+1 < len(out) && out[i+1] == '[':
			// The final byte of the sequence is in @ to ~.
			j := i + 2
			for j < len(out) && (out[j] < '@' || out[j] > '~') {
				j++
			}
			if j == len(out) {
				return cols
			}
			n, err := strconv.Atoi(out[i+2 : j])
			if err != nil {
				n = 1
			}
			switch out[j] {
			case 'C':
				col += n
			case 'D':
				col = max(col-n, 0)
			case 'G':
				col = n - 1
			}
			i = j
		case out[i] >= ' ':
			col++
		}
	}
	return cols
}

// terminal is a terminal for rline that reads keys from in and keeps what
// rline draws in out.
type terminal struct {
	in  io.Reader
	out bytes.Buffer
}

func (t *terminal) Read(p []byte) (int, error)  { return t.in.Read(p) }
func (t *terminal) Write(p []byte) (int, error) { return t.out.Write(p) }
func (t *terminal) Size() (int, int)            { return 80, 24 }
