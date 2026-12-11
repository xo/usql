package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestScriptCLI runs init.sql, \i and statements on SQLite through the usql
// binary, and checks what each prints and whether usql goes on.
func TestScriptCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	write := func(name, content string) string {
		t.Helper()
		name = filepath.Join(dir, name)
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return name
	}
	db := "sq:" + filepath.Join(dir, "s.db")
	timing := write("timing.sql", "\\timing on\n")
	failing := write("failing.sql", "select 1 as a;\nselect nope;\n")
	for _, test := range []struct {
		name string
		env  []string
		args []string
		// want are lines of stdout, in order
		want []string
		// errors is the number of times that stderr has the error of nope
		errors int
		fail   bool
	}{
		{
			name: "timing from init.sql",
			env:  []string{"USQLRC=" + timing},
			args: []string{"-c", "select 1 as a", db},
			want: []string{"Timing is on.", "Time: "},
		},
		{
			name: "timing from \\i",
			args: []string{"-X", "-c", `\i ` + timing, "-c", "select 1 as a", db},
			want: []string{"Timing is on.", "Time: "},
		},
		{
			name:   "init.sql whose last statement fails",
			env:    []string{"USQLRC=" + failing},
			args:   []string{"-c", "select 2 as b", db},
			want:   []string{" a ", " b "},
			errors: 1,
		},
		{
			name:   "\\i whose last statement fails",
			args:   []string{"-X", "-c", `\i ` + failing, "-c", "select 3 as c", db},
			want:   []string{" a ", " c "},
			errors: 1,
		},
		{
			name:   "-f whose last statement fails",
			args:   []string{"-X", "-f", failing, db},
			want:   []string{" a "},
			errors: 1,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr, err := runUsql(t, dir, test.env, test.args...)
			if (err != nil) != test.fail {
				t.Errorf("error %v, want error %t\n%s", err, test.fail, stderr)
			}
			rest := stdout
			for _, line := range test.want {
				i := strings.Index(rest, line)
				if i < 0 {
					t.Fatalf("stdout has no %q after the lines before it:\n%s", line, stdout)
				}
				rest = rest[i+len(line):]
			}
			if got := strings.Count(stderr, "no such column: nope"); got != test.errors {
				t.Errorf("stderr has the error %d times, want %d:\n%s", got, test.errors, stderr)
			}
		})
	}
}

// TestExitStatusCLI checks the exit status of usql after a statement or a
// meta command fails, against what psql 18 does with the same arguments. A
// file of -f does not change the exit status, unless on_error_stop stops it,
// and then usql exits with 3. Each -c sets the exit status, and a -c that
// fails does not stop the next one, unless on_error_stop is on.
func TestExitStatusCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	write := func(name, content string) string {
		t.Helper()
		name = filepath.Join(dir, name)
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return name
	}
	db := "sq::memory:"
	stop := "--uset=on_error_stop=on"
	echo := write("echo.sql", "select nope;\n\\echo done\n")
	last := write("last.sql", "select nope;\n")
	include := write("include.sql", "\\i "+last+"\n\\echo done\n")
	for _, test := range []struct {
		name string
		args []string
		code int
		// want is in stdout, and wantNot is not
		want, wantNot string
	}{
		{"-f with a meta command after a failed statement", []string{"-f", echo}, 0, "done", ""},
		{"-f whose last statement fails", []string{"-f", last}, 0, "", ""},
		{"-c after a -c that fails", []string{"-c", "select nope", "-c", "select 1 as next"}, 0, "next", ""},
		{"-c that fails after a -c", []string{"-c", "select 1 as first", "-c", "select nope"}, 1, "first", ""},
		{"-c with a meta command after a failed statement", []string{"-c", `select nope; \echo done`}, 1, "done", ""},
		{"-c after a -f that fails", []string{"-f", last, "-c", "select 1 as next"}, 0, "next", ""},
		{"-c after a missing -f", []string{"-f", filepath.Join(dir, "nosuch.sql"), "-c", "select 1 as next"}, 0, "next", ""},
		{"-f stopped at a statement", []string{stop, "-f", echo, "-c", "select 1 as next"}, 3, "", "done"},
		{"-f stopped at \\i", []string{stop, "-f", include, "-c", "select 1 as next"}, 3, "", "done"},
		{"-c stopped", []string{stop, "-c", "select nope", "-c", "select 1 as next"}, 1, "", "next"},
	} {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr, err := runUsql(t, dir, nil, append(append([]string{"-X"}, test.args...), db)...)
			if code := exitCode(t, err); code != test.code {
				t.Errorf("exit status %d, want %d\n%s", code, test.code, stderr)
			}
			if !strings.Contains(stdout, test.want) || (test.wantNot != "" && strings.Contains(stdout, test.wantNot)) {
				t.Errorf("stdout = %q, want %q and not %q", stdout, test.want, test.wantNot)
			}
		})
	}
}

// exitCode returns the exit status of the usql that runUsql ran, which
// returned err.
func exitCode(t *testing.T, err error) int {
	t.Helper()
	var exitErr *exec.ExitError
	switch {
	case errors.As(err, &exitErr):
		return exitErr.ExitCode()
	case err != nil:
		t.Fatal(err)
	}
	return 0
}

// TestRowCountCLI prints a count only after a statement that changes rows.
// SQLite keeps the count of the last INSERT, UPDATE or DELETE after any other
// statement.
func TestRowCountCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	stdout, stderr, err := runUsql(t, dir, nil, "-X",
		"-c", "create table t (a int)",
		"-c", "insert into t values (1), (2), (3)",
		"-c", "create index i on t (a)",
		"-c", "begin",
		"-c", "commit",
		"-c", "delete from t",
		"sq:"+filepath.Join(dir, "c.db"))
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if want := "CREATE TABLE\nINSERT 3\nCREATE INDEX\nBEGIN\nCOMMIT\nDELETE 3\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

// TestBeginReadOnlyCLI refuses \begin -read-only on SQLite, whose driver
// would begin a transaction that writes. on_error_stop stops usql at the
// failed -c, as in psql, so the INSERT does not run.
func TestBeginReadOnlyCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	db := "sq:" + filepath.Join(dir, "r.db")
	stdout, stderr, err := runUsql(t, dir, nil, "-X", "--uset=on_error_stop=on", "-c", "create table t (a int)", "-c", `\begin -read-only`, "-c", "insert into t values (1)", db)
	if err == nil {
		t.Errorf("no error, want one\n%s", stdout)
	}
	if want := "error: sqlite3: read-only transaction not supported by driver\n"; stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	if strings.Contains(stdout, "INSERT") {
		t.Errorf("the INSERT ran:\n%s", stdout)
	}
}

// TestSingleTransactionCLI runs -1 as psql runs it. Without on_error_stop,
// usql commits after the last -c, even when it failed, and exits with the
// status of that -c. With on_error_stop, the failed -c stops usql, and the
// transaction is rolled back.
func TestSingleTransactionCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	for _, test := range []struct {
		name string
		args []string
		want string
	}{
		{"without on_error_stop", nil, "0"},
		{"with on_error_stop", []string{"--uset=on_error_stop=on"}, "5"},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			db := "sq:" + filepath.Join(dir, "t.db")
			if _, stderr, err := runUsql(t, dir, nil, "-X", "-c", "create table p (price int)", "-c", "insert into p values (5)", db); err != nil {
				t.Fatalf("%v\n%s", err, stderr)
			}
			args := append(append([]string{"-X", "-1"}, test.args...), "-c", "update p set price = 0", "-c", "select nope", db)
			_, stderr, err := runUsql(t, dir, nil, args...)
			if code := exitCode(t, err); code != 1 {
				t.Errorf("exit status %d, want 1\n%s", code, stderr)
			}
			stdout, stderr, err := runUsql(t, dir, nil, "-X", "-A", "-t", "-c", "select price from p", db)
			if err != nil {
				t.Fatalf("%v\n%s", err, stderr)
			}
			if got := strings.TrimSpace(stdout); got != test.want {
				t.Errorf("price = %q, want %q", got, test.want)
			}
		})
	}
}

// TestMissingFileCLI names a file of -f or \i that does not exist, as psql
// does, and names it once.
func TestMissingFileCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	for _, args := range [][]string{
		{"-f", "missing.sql"},
		{"-c", `\i missing.sql`},
	} {
		_, stderr, _ := runUsql(t, dir, nil, append(append([]string{"-X"}, args...), "sq::memory:")...)
		if want := "error: missing.sql: no such file or directory\n"; stderr != want {
			t.Errorf("%v: stderr = %q, want %q", args, stderr, want)
		}
	}
}

// TestEchoCLI runs a script with -a, -b and -e, which set psql's ECHO, and
// checks what each prints, as psql 18 prints it. -a writes each line of the
// script before it runs, -e writes each query before it runs, and -b writes
// the query that failed to standard error, after its error.
func TestEchoCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "echo.sql")
	if err := os.WriteFile(script, []byte("select 1 as a;\n\\echo done\nselect nope;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	const (
		result = " a \n---\n 1\n(1 row)\n\n"
		failed = "error: sqlite3: 1: no such column: nope\n"
	)
	for _, test := range []struct {
		name           string
		args           []string
		stdout, stderr string
	}{
		{"none", []string{"-f", script}, result + "done\n", failed},
		{"-a", []string{"-a", "-f", script}, "select 1 as a;\n" + result + "\\echo done\ndone\nselect nope;\n", failed},
		{"-e", []string{"-e", "-f", script}, "select 1 as a;\n" + result + "done\nselect nope;\n", failed},
		{"-b", []string{"-b", "-f", script}, result + "done\n", failed + "STATEMENT:  select nope;\n"},
		{"-a with -c", []string{"-a", "-c", `select 1 as a; \echo done`}, "select 1 as a; \\echo done\n" + result + "done\n", ""},
		{"-e with -c", []string{"-e", "-c", "select 1 as a"}, "select 1 as a\n" + result, ""},
		{"\\uset echo", []string{"-c", `\uset echo queries`, "-c", "select 1 as a"}, "echo is queries\nselect 1 as a\n" + result, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr, _ := runUsql(t, dir, nil, append(append([]string{"-X"}, test.args...), "sq::memory:")...)
			if stdout != test.stdout {
				t.Errorf("stdout = %q, want %q", stdout, test.stdout)
			}
			if stderr != test.stderr {
				t.Errorf("stderr = %q, want %q", stderr, test.stderr)
			}
		})
	}
}

// TestPromptFileCLI runs \prompt in a file of -f, and in a file that the file
// of -f includes with \i. The answer comes from the standard input, as psql
// reads it with -f, and not from the next line of the file.
func TestPromptFileCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	inner := filepath.Join(dir, "inner.sql")
	outer := filepath.Join(dir, "outer.sql")
	for name, content := range map[string]string{
		inner: "\\prompt b 'B: '\n\\echo b is :b\n",
		outer: "\\prompt a 'A: '\n\\echo a is :a\n\\i " + inner + "\n",
	} {
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(usqlPath, "-X", "-f", outer, "sq::memory:")
	cmd.Env = []string{"HOME=" + dir, "PATH=" + os.Getenv("PATH"), "XDG_CONFIG_HOME=" + filepath.Join(dir, "xdg")}
	cmd.Dir, cmd.Stdin = dir, strings.NewReader("one\ntwo\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if want := "a is one\nb is two\n"; string(out) != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

// TestPasswordAtEndOfInputCLI fails -W when the input ends before a
// password, and does not exit with the status 0.
func TestPasswordAtEndOfInputCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	_, stderr, err := runUsql(t, t.TempDir(), nil, "-X", "-W", "-c", "select 1", "pg://app@localhost:1/app")
	if code := exitCode(t, err); code != 1 {
		t.Errorf("exit status %d, want 1\n%s", code, stderr)
	}
	if want := "error: no password entered\n"; stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}

// TestStdinFileCLI reads the script of -f - from standard input, as psql
// does. It reads every line, not only the first. A second -f - finds
// standard input at its end and runs nothing. The -c around it run in order.
func TestStdinFileCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	for _, test := range []struct {
		name  string
		input string
		args  []string
		want  string
		code  int
	}{
		{
			name:  "every line",
			input: "select 1 as a;\nselect 2 as b;\n",
			args:  []string{"-f", "-"},
			want:  "1\n2\n",
		},
		{
			name:  "a second -f - runs nothing",
			input: "select 1 as a;\n",
			args:  []string{"-c", "select 0 as z", "-f", "-", "-f", "-", "-c", "select 3 as c"},
			want:  "0\n1\n3\n",
		},
		{
			name:  "on_error_stop stops it",
			input: "select 1 as a;\nselect nope;\nselect 2 as b;\n",
			args:  []string{"--uset=on_error_stop=on", "-f", "-"},
			want:  "1\n",
			code:  3, // the status of psql when on_error_stop stops the input
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			args := append(append([]string{"-X", "-A", "-t"}, test.args...), "sq::memory:")
			stdout, stderr, err := runUsqlInput(t, dir, nil, test.input, args...)
			if code := exitCode(t, err); code != test.code {
				t.Errorf("exit status %d, want %d\n%s", code, test.code, stderr)
			}
			if stdout != test.want {
				t.Errorf("stdout = %q, want %q", stdout, test.want)
			}
		})
	}
}

// TestStdinFileNameCLI names standard input <stdin> in an error about the
// script of -f -.
func TestStdinFileNameCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	_, stderr, _ := runUsqlInput(t, t.TempDir(), nil, "select 1 as a\xff;\n", "-X", "-f", "-", "sq::memory:")
	if want := "error: <stdin>: line 1: "; !strings.HasPrefix(stderr, want) {
		t.Errorf("stderr = %q, want it to start with %q", stderr, want)
	}
}
