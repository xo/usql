package env

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/xo/rline/config"
)

// TestLoadConfigLine reads the sections history and editor from a
// configuration file: a list as a sequence or as one value, the map of
// editor.styles, and Boolean values.
func TestLoadConfigLine(t *testing.T) {
	v := NewVars()
	name := writeConfig(t, `history:
  file: ~/hist
  size: 100
  file_size: -1
  control: [ignoreboth, erasedups]
  ignore: '\\q'
  extglob: on
editor:
  vi: true
  color: off
  style: dracula
  styles:
    keyword: 'bold #ff79c6'
    string:
  bindings:
    - 'set completion-ignore-case on'
`)
	if errs := v.LoadConfig(name, nil); len(errs) != 0 {
		t.Fatalf("LoadConfig: %v", errs)
	}
	c := v.Line()
	h, e := c.History, c.Editor
	switch {
	case h.File != "~/hist", h.Size != "100", h.FileSize != "-1", !h.ExtGlob:
		t.Errorf("history = %+v", h)
	case !slices.Equal(h.Control, []string{"ignoreboth", "erasedups"}):
		t.Errorf("history.control = %q", h.Control)
	case !slices.Equal(h.Ignore, []string{`\\q`}):
		t.Errorf("history.ignore = %q", h.Ignore)
	case !e.Vi, e.Color, e.Style != "dracula":
		t.Errorf("editor = %+v", e)
	case len(e.Styles) != 2 || e.Styles["keyword"] != "bold #ff79c6" || e.Styles["string"] != "":
		t.Errorf("editor.styles = %q", e.Styles)
	case !slices.Equal(e.Bindings, []string{"set completion-ignore-case on"}):
		t.Errorf("editor.bindings = %q", e.Bindings)
	}
	if s, _ := v.Config(SectionEditor, "styles.keyword", false); s != `"bold #ff79c6"` {
		t.Errorf(`\config editor.styles.keyword shows %s`, s)
	}
	if s, _ := v.Config(SectionHistory, "control", false); s != `["ignoreboth", "erasedups"]` {
		t.Errorf(`\config history.control shows %s`, s)
	}
}

// TestSetLineErrors checks that a bad value of history or editor fails, with
// the error of rline/config, and leaves the key as it was.
func TestSetLineErrors(t *testing.T) {
	tests := []struct {
		name string
		vals []string
		want string
	}{
		{"history.size", []string{"many"}, "not a whole number"},
		{"history.control", []string{"ignorenothing"}, "ignorenothing"},
		{"history.size", []string{"1", "2"}, "takes one value"},
		{"history.extglob", []string{"maybe"}, "Boolean"},
		{"editor.style", []string{"no-such-style"}, "unknown style"},
		{"editor.styles", []string{"x"}, "editor.styles.NAME"},
		{"editor.nothing", []string{"x"}, "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := NewVars()
			section, key, _ := strings.Cut(tt.name, ".")
			err := v.SetLine(section, key, tt.vals...)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("SetLine(%s, %q) = %v, want an error with %q", tt.name, tt.vals, err, tt.want)
			}
			if c := v.Line(); c.History.Size != "" || c.History.Control != nil || c.Editor.Style != "" {
				t.Errorf("a bad value changed the sections: %+v", c)
			}
		})
	}
}

// TestSetOptionLine sets keys of history and editor as -O does: a Boolean
// with no value turns on, and editor.styles.NAME sets one entry.
func TestSetOptionLine(t *testing.T) {
	v := NewVars()
	for _, opt := range []string{"editor.vi", "editor.styles.keyword=bold", "history.control=ignoredups:erasedups", "editor.color=false"} {
		if err := v.SetOption(opt); err != nil {
			t.Fatalf("SetOption(%q): %v", opt, err)
		}
	}
	c := v.Line()
	if !c.Editor.Vi || c.Editor.Color || c.Editor.Styles["keyword"] != "bold" {
		t.Errorf("editor = %+v", c.Editor)
	}
	if !slices.Equal(c.History.Control, []string{"ignoredups:erasedups"}) {
		t.Errorf("history.control = %q", c.History.Control)
	}
	if err := v.SetOption("style=x"); err == nil || !strings.Contains(err.Error(), "editor.style") {
		t.Errorf("a name with no section gives %v, want the error that names editor.style", err)
	}
}

// TestLineHook checks that a change goes to the hook with the sections after
// the change, and that an error of the hook leaves the key as it was.
func TestLineHook(t *testing.T) {
	v := NewVars()
	errRefused := errors.New("refused")
	var got []string
	v.SetLineHook(func(name string, c config.Config) error {
		got = append(got, name+"="+c.Editor.Style)
		if name == "history.size" {
			return errRefused
		}
		return nil
	})
	if err := v.SetConfig("editor.style", "dracula"); err != nil {
		t.Fatal(err)
	}
	if err := v.SetConfig("history.size", "10"); !errors.Is(err, errRefused) {
		t.Fatalf("SetConfig(history.size) = %v, want the error of the hook", err)
	}
	if want := []string{"editor.style=dracula", "history.size=dracula"}; !slices.Equal(got, want) {
		t.Errorf("the hook got %q, want %q", got, want)
	}
	if s := v.Line().History.Size; s != "" {
		t.Errorf("history.size = %q after the hook refused it", s)
	}
}
