package main

import (
	"os"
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
			fail:   true,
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
// would begin a transaction that writes.
func TestBeginReadOnlyCLI(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	db := "sq:" + filepath.Join(dir, "r.db")
	stdout, stderr, err := runUsql(t, dir, nil, "-X", "-c", "create table t (a int)", "-c", `\begin -read-only`, "-c", "insert into t values (1)", db)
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
