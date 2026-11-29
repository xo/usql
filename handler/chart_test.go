package handler

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo/usql/env"
	_ "github.com/xo/usql/metacmd/charts/zuzu"
)

// TestChartFile checks that \chart file=NAME writes the chart as SVG when
// the terminal cannot draw images, and that the message about the file comes
// only after the file is written.
func TestChartFile(t *testing.T) {
	h, stdout, stderr := newChartHandler(t)
	// a meta command reads a backslash as the start of another command, so
	// the path of the file is written with forward slashes, which Windows
	// also takes
	file := filepath.ToSlash(filepath.Join(t.TempDir(), "out.svg"))
	if err := h.RunCommand(`select 'x' as a, 2 as b \chart type=bar file=` + file); err != nil {
		t.Fatalf("\\chart file= without terminal graphics: %v (stderr %q)", err, stderr.String())
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte("<svg")) {
		t.Errorf("%s holds no SVG document: %.80q", file, b)
	}
	if got, want := stdout.String(), `Wrote chart to file "`+file+`".`+"\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

// TestChartErrors checks that an error of \chart itself, or of \gset itself,
// has no name of the driver before it, as in psql, and that an error of the
// database keeps the name of the driver. A file that cannot be written gets
// no message that usql wrote it.
func TestChartErrors(t *testing.T) {
	missing := filepath.ToSlash(filepath.Join(t.TempDir(), "missing", "out.svg"))
	tests := []struct {
		cmd    string
		prefix string
	}{
		{`select 'x' as a, 2 as b \chart type=bar`, `\chart: graphics not supported in terminal`},
		{`select 'x' as a, 2 as b \chart size=big file=` + missing, `\chart: invalid argument for "size"`},
		{`select 'x' as a \chart file=` + missing, `\chart: no numeric columns found`},
		{`select 'x' as a, 2 as b \chart file=` + missing, `\chart: open ` + missing + `: `},
		{`select 1 as a where 1 = 0 \gset`, `no rows returned for \gset`},
		{`select nope \chart file=` + missing, `moderncsqlite: `},
	}
	for _, test := range tests {
		t.Run(test.cmd, func(t *testing.T) {
			h, stdout, stderr := newChartHandler(t)
			err := h.RunCommand(test.cmd)
			if err == nil || !strings.HasPrefix(err.Error(), test.prefix) {
				t.Fatalf("RunCommand = %v, want an error that starts with %q", err, test.prefix)
			}
			if got, want := stderr.String(), "error: "+err.Error()+"\n"; got != want {
				t.Errorf("stderr = %q, want %q", got, want)
			}
			if got := stdout.String(); got != "" {
				t.Errorf("stdout = %q, want nothing", got)
			}
		})
	}
	if _, err := os.Stat(missing); err == nil {
		t.Errorf("%s exists, want no file", missing)
	}
}

// newChartHandler returns a handler that is connected to a SQLite database,
// and whose terminal cannot draw images, with its standard output and
// standard error.
func newChartHandler(t *testing.T) (*Handler, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	prev, _ := env.Vars().Setting("term_graphics")
	if err := env.Vars().SetSetting("term_graphics", "none"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = env.Vars().SetSetting("term_graphics", prev) })
	h, stdout, stderr := newConfigHandler(t)
	if err := h.Open(context.Background(), "moderncsqlite:"+filepath.Join(t.TempDir(), "c.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	t.Cleanup(func() { h.Close() })
	return h, stdout, stderr
}
