package handler

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if err := h.Open(context.Background(), "moderncsqlite:"+filepath.Join(dir, "i.db")); err != nil {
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
