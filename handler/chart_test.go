package handler

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-git/go-billy/v5/util"
	"github.com/xo/usql/env"
	_ "github.com/xo/usql/metacmd/charts/zuzu"
	"github.com/xo/usql/text"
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

// TestChartSpec checks that \chart spec=NAME draws the Vega-Lite spec of the
// name in the directory of charts.path, with the rows of the query as its
// data, and that a spec that cannot be read is an error that names it and
// writes no file.
func TestChartSpec(t *testing.T) {
	h, stdout, stderr := newChartHandler(t)
	spec := `{
  "mark": "bar",
  "encoding": {
    "x": {"field": "fruit", "type": "nominal"},
    "y": {"field": "sold", "type": "quantitative"}
  }
}`
	if err := util.WriteFile(h.charts, "bars.vl.json", []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := util.WriteFile(h.charts, "broken.json", []byte(`{"mark":`), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	file := filepath.ToSlash(filepath.Join(dir, "out.svg"))
	query := `select 'Quinces' as fruit, 42 as sold union all select 'Medlars', 17`
	if err := h.RunCommand(query + ` \chart spec=bars file=` + file); err != nil {
		t.Fatalf("\\chart spec=bars: %v (stderr %q)", err, stderr.String())
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<svg", "Quinces", "Medlars"} {
		if !bytes.Contains(b, []byte(want)) {
			t.Errorf("%s holds no %q: %.80q", file, want, b)
		}
	}
	if got, want := stdout.String(), `Wrote chart to file "`+file+`".`+"\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	missing := filepath.ToSlash(filepath.Join(dir, "missing.svg"))
	tests := []struct {
		args string
		want string
	}{
		{`spec=nope`, `\chart: no spec "nope" in charts.path: tried nope, nope.json, nope.vl.json`},
		{`spec=../bars`, `\chart: spec "../bars" is not a file name in charts.path`},
		{`spec=broken`, `\chart: spec broken.json is not a Vega-Lite spec: `},
		{`spec=bars type=line`, `\chart: "type" cannot be used with "spec"`},
	}
	for _, test := range tests {
		err := h.RunCommand(query + ` \chart ` + test.args + ` file=` + missing)
		if err == nil || !strings.HasPrefix(err.Error(), test.want) {
			t.Errorf("\\chart %s = %v, want an error that starts with %q", test.args, err, test.want)
		}
	}
	if _, err := os.Stat(missing); err == nil {
		t.Errorf("%s exists, want no file", missing)
	}
}

// TestChartSource checks that \chart source writes the Vega-Lite spec of the
// chart with no graphics, and that the spec draws the same chart as a file of
// charts.path.
func TestChartSource(t *testing.T) {
	h, stdout, stderr := newChartHandler(t)
	dir := t.TempDir()
	query := `select 'Quinces' as fruit, 42 as sold union all select 'Medlars', 17`
	if err := h.RunCommand(query + ` \chart type=bar orient=horizontal source`); err != nil {
		t.Fatalf("\\chart source: %v (stderr %q)", err, stderr.String())
	}
	spec := stdout.String()
	if strings.Contains(spec, "Quinces") || !strings.Contains(spec, `"field": "fruit"`) {
		t.Errorf("stdout = %s, want a spec with the columns and without the rows", spec)
	}
	if err := util.WriteFile(h.charts, "mine.json", []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	var drawn [2]string
	for i, args := range []string{`type=bar orient=horizontal`, `spec=mine`} {
		file := filepath.ToSlash(filepath.Join(dir, "out.svg"))
		if err := h.RunCommand(query + ` \chart ` + args + ` file=` + file); err != nil {
			t.Fatalf("\\chart %s: %v", args, err)
		}
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		drawn[i] = string(b)
	}
	if drawn[0] != drawn[1] {
		t.Error("the spec of source draws another chart")
	}
	file := filepath.Join(dir, "mine.json")
	if err := h.RunCommand(query + ` \chart type=bar orient=horizontal source file=` + filepath.ToSlash(file)); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(file); err != nil || string(b) != spec {
		t.Errorf("the file holds %q, %v, want the spec", b, err)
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
		{`select nope \chart file=` + missing, sqliteScheme + ": "},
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

// TestChartMissingValue checks that an option of \chart with no value names
// the option and \chart help.
func TestChartMissingValue(t *testing.T) {
	h, _, _ := newChartHandler(t)
	err := h.RunCommand(`select 'x' as a, 2 as b \chart file`)
	if want := `\chart: option "file" has no value: \chart help lists the options`; err == nil || err.Error() != want {
		t.Fatalf("RunCommand = %v, want %q", err, want)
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
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "c.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	t.Cleanup(func() { h.Close() })
	return h, stdout, stderr
}

// TestChartHelp checks that \chart help prints its help when the query
// buffer is empty, as \erd help does, and writes no error.
func TestChartHelp(t *testing.T) {
	h, stdout, stderr := newChartHandler(t)
	if err := h.RunCommand(`\chart help`); err != nil {
		t.Fatalf("RunCommand = %v, want no error", err)
	}
	first, _, _ := strings.Cut(text.ChartUsage, "\n")
	if got := stdout.String(); !strings.HasPrefix(got, first) {
		t.Errorf("stdout = %q, want the help of \\chart", got)
	}
	if got := stderr.String(); got != "" {
		t.Errorf("stderr = %q, want nothing", got)
	}
}
