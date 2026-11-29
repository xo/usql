package handler

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo/usql/env"
)

// TestIncludeKeepsTiming runs \timing on in an included file, as init.sql and
// \i do. The setting holds after the file ends.
func TestIncludeKeepsTiming(t *testing.T) {
	h, _, _ := newConfigHandler(t)
	if err := h.IncludeReader(strings.NewReader("\\timing on\n"), "t.sql"); err != nil {
		t.Fatal(err)
	}
	if !h.GetTiming() {
		t.Error("timing is off after the file, want on")
	}
	if err := h.IncludeReader(strings.NewReader("\\timing off\n"), "t.sql"); err != nil {
		t.Fatal(err)
	}
	if h.GetTiming() {
		t.Error("timing is on after the file, want off")
	}
}

// TestIncludeStatementError runs \i on a file whose last statement fails. The
// file writes the error once, and \i does not fail, as in psql, so that the
// next command runs.
func TestIncludeStatementError(t *testing.T) {
	h, _, stderr := newConfigHandler(t)
	dir := t.TempDir()
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(dir, "i.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	name := filepath.Join(dir, "i.sql")
	if err := os.WriteFile(name, []byte("select 1;\nselect nope;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// a backslash of a Windows path would start a meta command, and Windows
	// opens a path with forward slashes too
	if err := h.RunCommand(`\i ` + filepath.ToSlash(name)); err != nil {
		t.Errorf("\\i = %v, want no error", err)
	}
	if got := strings.Count(stderr.String(), "no such column: nope"); got != 1 {
		t.Errorf("stderr has the error %d times, want 1:\n%s", got, stderr)
	}
}

// TestIncludeKeepsOutput runs \o in an included file, as \i does. The output
// stays redirected after the file ends, as in psql. A file that \i runs
// writes to the output that \o set before it.
func TestIncludeKeepsOutput(t *testing.T) {
	h, stdout, _ := newConfigHandler(t)
	dir := t.TempDir()
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(dir, "o.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	// a backslash of a Windows path would start a meta command, and Windows
	// opens a path with forward slashes too
	name := func(base string) string {
		return filepath.ToSlash(filepath.Join(dir, base))
	}
	run := func(cmds ...string) {
		t.Helper()
		for _, cmd := range cmds {
			if err := h.RunCommand(cmd); err != nil {
				t.Fatalf("%s: %v", cmd, err)
			}
		}
	}
	include := func(script string) {
		t.Helper()
		if err := h.IncludeReader(strings.NewReader(script), "i.sql"); err != nil {
			t.Fatal(err)
		}
	}
	check := func(base string, want ...string) {
		t.Helper()
		buf, err := os.ReadFile(name(base))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range want {
			if !strings.Contains(string(buf), s) {
				t.Errorf("%s has no %s:\n%s", base, s, buf)
			}
		}
	}
	// \o in the file stays after the file
	include(`\o ` + name("inside.txt") + "\nselect 1 as in_file;\n")
	run("select 2 as after_file", `\o`)
	check("inside.txt", "in_file", "after_file")
	// \o before the file applies in the file
	run(`\o ` + name("before.txt"))
	include("select 3 as nested;\n")
	run(`\o`)
	check("before.txt", "nested")
	// \q ends only the file, and leaves the output open
	include(`\o ` + name("quit.txt") + "\n\\q\n")
	run("select 4 as after_quit", `\o`)
	check("quit.txt", "after_quit")
	if got := stdout.String(); got != "" {
		t.Errorf("stdout = %q, want nothing", got)
	}
}

// TestIncludeStatus runs files whose statements and meta commands fail. A
// file does not fail, as in psql, unless on_error_stop stops it at the
// entry that failed.
func TestIncludeStatus(t *testing.T) {
	for _, test := range []struct {
		name   string
		script string
		stop   bool
		// want is whether the file prints done
		want bool
	}{
		{"last statement fails", "select nope;\n", false, false},
		{"meta command after a failed statement", "select nope;\n\\echo done\n", false, true},
		{"failed meta command", "\\nosuch\n\\echo done\n", false, true},
		{"stop at a statement", "select nope;\n\\echo done\n", true, false},
		{"stop at a meta command", "\\nosuch\n\\echo done\n", true, false},
		{"stop at a file of \\i", "\\i nosuch.sql\n\\echo done\n", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			h, stdout, _ := newConfigHandler(t)
			if err := h.Open(context.Background(), sqliteScheme+"::memory:"); err != nil {
				t.Fatal(err)
			}
			defer h.Close()
			if test.stop {
				if err := env.Vars().SetSetting("on_error_stop", "on"); err != nil {
					t.Fatal(err)
				}
				defer func() { _ = env.Vars().SetSetting("on_error_stop", "off") }()
			}
			err := h.IncludeReader(strings.NewReader(test.script), "s.sql")
			if (err != nil) != test.stop {
				t.Errorf("error %v, want error %t", err, test.stop)
			}
			if got := strings.Contains(stdout.String(), "done"); got != test.want {
				t.Errorf("stdout = %q, want done %t", stdout, test.want)
			}
		})
	}
}

// TestRunCommandStatus runs the text of -c whose statement fails before a
// meta command that does not. The text fails, as one -c of psql does.
func TestRunCommandStatus(t *testing.T) {
	h, stdout, _ := newConfigHandler(t)
	if err := h.Open(context.Background(), sqliteScheme+"::memory:"); err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if err := h.RunCommand(`select nope; \echo done`); err == nil {
		t.Error("no error, want the error of the statement")
	}
	if got := stdout.String(); got != "done\n" {
		t.Errorf("stdout = %q, want %q", got, "done\n")
	}
	if err := h.RunCommand(`\echo again`); err != nil {
		t.Errorf("the next -c = %v, want no error", err)
	}
}
