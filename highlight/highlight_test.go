package highlight

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/xo/rline/ansi"
	"github.com/xo/rline/config"
	"github.com/xo/transit/grammars/usql"
	"github.com/xo/transit/styles"
	"github.com/xo/usql/env"
)

// newTest returns a highlighter with no line editor, which is all that capture
// needs.
func newTest(t *testing.T, dialect string) *Highlighter {
	t.Helper()
	h := &Highlighter{
		defined: make(map[string]string),
	}
	h.parser, h.cursor = newParser()
	if err := h.SetDialect(dialect, usql.Language()); err != nil {
		t.Fatalf("SetDialect(%q): %v", dialect, err)
	}
	return h
}

// names returns the text of src that each capture name covers, joined by the
// name.
func names(t *testing.T, h *Highlighter, src string) map[string]string {
	t.Helper()
	got, err := h.capture(context.Background(), []byte(src))
	if err != nil {
		t.Fatalf("capture(%q): %v", src, err)
	}
	out := make(map[string]string)
	for i := 0; i < len(src); {
		j := i + 1
		for j < len(src) && got[j] == got[i] {
			j++
		}
		if got[i].name != "" {
			out[got[i].name] += src[i:j] + "|"
		}
		i = j
	}
	return out
}

func TestCapture(t *testing.T) {
	const sql = "select 1 as n, 'two' as s from t where a = :v; \\echo hi\n"
	tests := []struct {
		dialect string
		src     string
		keyword string
	}{
		{"", sql, "select"},
		{"postgres", sql, "select"},
		{"mysql", sql, "select"},
		{"sqlserver", sql, "select"},
		{"oracle", sql, "select"},
		{"cassandra", sql, "select"},
		{"sqlite3", sql, "select"},
		{"duckdb", sql, "select"},
		{"clickhouse", sql, "select"},
		{"trino", sql, "select"},
		{"surrealdb", sql, "select"},
		{"ydb", sql, "select"},
		// Neo4j speaks Cypher
		{"neo4j", "match (n) where n.a = :v return n; \\echo hi\n", "match"},
	}
	for _, test := range tests {
		t.Run("dialect "+test.dialect, func(t *testing.T) {
			h := newTest(t, test.dialect)
			got := names(t, h, test.src)
			var all strings.Builder
			for name, text := range got {
				all.WriteString(name + "=" + text + " ")
			}
			if len(got) == 0 {
				t.Fatalf("nothing is highlighted")
			}
			t.Log(all.String())
			var found bool
			for name, text := range got {
				if strings.HasPrefix(name, "keyword") && strings.Contains(strings.ToLower(text), test.keyword) {
					found = true
				}
			}
			if !found {
				t.Errorf("%s is not a keyword in %v", test.keyword, got)
			}
		})
	}
}

// TestEmbedded checks that the code in a string of SQL has the colors of its
// own grammar, and that the quotes keep the color of the string (transit's
// D153). A body in a language whose grammar usql does not link stays a
// string.
func TestEmbedded(t *testing.T) {
	tests := []struct {
		name    string
		dialect string
		src     string
		// the text that the capture string covers, joined as names joins it
		str string
		// a word of the code, and the capture and the grammar that it has
		word     string
		capture  string
		language string
	}{
		{
			"plpgsql in dollar quotes", "postgres",
			"create function f() returns int language plpgsql as $$ begin return 1; end $$;\n",
			"$$|$$|", "return", "keyword", "plpgsql",
		},
		{
			"plpgsql in single quotes", "postgres",
			"create function f() returns int language plpgsql as 'begin return 1; end';\n",
			"'|'|", "return", "keyword", "plpgsql",
		},
		{
			"sql in plpgsql", "postgres",
			"do $$ begin insert into t values (1); end $$;\n",
			"$$|$$|", "insert", "keyword.statement", "postgres",
		},
		{
			"sql body", "postgres",
			"create function f() returns int language sql as $$ select 1 $$;\n",
			"$$|$$|", "select", "keyword.statement", "postgres",
		},
		{
			"python body", "postgres",
			"create function f() returns int language plpython3u as $$ return 1 $$;\n",
			"$$ return 1 $$|", "return", "string", "postgres",
		},
		{
			"execute immediate", "oracle",
			"begin execute immediate 'select 1 from dual'; end;\n",
			"'|'|", "select", "keyword.statement", "oracle",
		},
		{
			"exec", "sqlserver",
			"exec('select 1');\n",
			"'|'|", "select", "keyword.statement", "sqlserver",
		},
		{
			"prepare", "mysql",
			"prepare s from 'select 1';\n",
			"'|'|", "select", "keyword.statement", "mysql",
		},
		{
			"generic execute immediate", "snowflake",
			"execute immediate 'select 1';\n",
			"'|'|", "select", "keyword.statement", "sql",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newTest(t, test.dialect)
			if got := names(t, h, test.src)["string"]; got != test.str {
				t.Errorf("string: got %q, want %q", got, test.str)
			}
			all, err := h.capture(context.Background(), []byte(test.src))
			if err != nil {
				t.Fatalf("capture(%q): %v", test.src, err)
			}
			exp := capture{test.capture, test.language}
			// the word with a space after it, so that return does not find
			// returns
			if got := all[strings.Index(test.src, test.word+" ")]; got != exp {
				t.Errorf("%s: got %v, want %v", test.word, got, exp)
			}
		})
	}
}

// TestEdit types a statement a key at a time, with the old tree, and checks
// that the result is the same as one parse of the whole text.
func TestEdit(t *testing.T) {
	const src = "select a, 'b' from t;\n\\set x 1\nselect :x;"
	typed := newTest(t, "postgres")
	var last []capture
	for i := 1; i <= len(src); i++ {
		var err error
		if last, err = typed.capture(context.Background(), []byte(src[:i])); err != nil {
			t.Fatalf("key %d: %v", i, err)
		}
	}
	whole, err := newTest(t, "postgres").capture(context.Background(), []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(last, whole) {
		t.Errorf("typing and one parse disagree\ntyped: %v\nwhole: %v", last, whole)
	}
	// a change in the middle and a deletion also parse as a whole does
	edited := "select a, 'bb' from t;\n\\set x 1\nselect :x;"
	got, err := typed.capture(context.Background(), []byte(edited))
	if err != nil {
		t.Fatal(err)
	}
	want, err := newTest(t, "postgres").capture(context.Background(), []byte(edited))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("an edit in the middle disagrees with one parse\ngot:  %v\nwant: %v", got, want)
	}
}

// testColors returns the colors of the style name, with the entries of
// editor.styles in overrides.
func testColors(t *testing.T, name string, overrides map[string]string) *colors {
	t.Helper()
	c := newColors(config.Editor{Color: true, Style: name, Styles: overrides}, config.Program{Lookup: styles.Get})
	if c.styles == nil || c.styles.Style == nil {
		t.Fatalf("no style %s", name)
	}
	return c
}

func TestSpec(t *testing.T) {
	c := testColors(t, "monokai", map[string]string{
		"string":   "bold #ff0000",
		"constant": "bold ansi-fuchsia",
	})
	tests := []struct {
		name    string
		capture string
		want    string
	}{
		{"keyword", "keyword", "color=#66d9ef"},
		{"plain text keeps the terminal", "", ""},
		{"a style of transit in editor.styles", "string", "bold color=#ff0000"},
		{"editor.styles covers a longer name", "string.special", "bold color=#ff0000"},
		{"a style of rline in editor.styles", "constant", "bold ansi-fuchsia"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.spec(capture{name: tt.capture}); got != tt.want {
				t.Errorf("spec(%q) = %q, want %q", tt.capture, got, tt.want)
			}
		})
	}
}

// TestLanguage checks that a capture of a statement has the name of the SQL
// grammar of the dialect, and that the color comes from the entry of the style
// for that grammar. onedark colors the keywords of SQL apart from the
// keywords of other languages (transit v0.8.0).
func TestLanguage(t *testing.T) {
	c := testColors(t, "onedark", nil)
	h := newTest(t, "postgres")
	src := "select a from t;"
	got, err := h.capture(context.Background(), []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	cp := got[strings.Index(src, "from")]
	if cp.language != "postgres" || !strings.HasPrefix(cp.name, "keyword") {
		t.Fatalf("from has the capture %+v, want a keyword of postgres", cp)
	}
	e := c.styles.Style.LookupLanguage(cp.name, "postgres")
	if want := fmt.Sprintf("color=#%06x", e.Fg.Value); !strings.Contains(c.spec(cp), want) {
		t.Errorf("spec(%+v) = %q, want %s", cp, c.spec(cp), want)
	}
	if c.spec(cp) == c.spec(capture{name: cp.name}) {
		t.Errorf("onedark gives %s of postgres the color of %s, so this checks nothing", cp.name, cp.name)
	}
}

func TestSGR(t *testing.T) {
	c := testColors(t, "monokai", map[string]string{
		"string":   "bold #ff0000",
		"constant": "bold ansi-fuchsia",
	})
	tests := []struct {
		name    string
		capture string
		p       ansi.Palette
		want    string
	}{
		{"keyword rgb", "keyword", ansi.PaletteTrueColor, "\x1b[38;2;102;217;239m"},
		{"keyword 256", "keyword", ansi.PaletteANSI256, "\x1b[38;5;81m"},
		{"keyword with no color", "keyword", ansi.PaletteMono, ""},
		{"plain text keeps the terminal", "", ansi.PaletteTrueColor, ""},
		{"a style of transit in editor.styles", "string", ansi.PaletteTrueColor, "\x1b[38;2;255;0;0m\x1b[1m"},
		{"a style of rline in editor.styles", "constant", ansi.PaletteTrueColor, "\x1b[95m\x1b[1m"},
		{"bold with no color", "string", ansi.PaletteMono, "\x1b[1m"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.sgr(capture{name: tt.capture}, tt.p); got != tt.want {
				t.Errorf("sgr(%q) = %q, want %q", tt.capture, got, tt.want)
			}
		})
	}
}

// TestText checks that Text colors a statement for the terminal, that no color
// runs past the end of a line, and that the text stays the same.
func TestText(t *testing.T) {
	const src = "select 1 as n, 'two' as s\nfrom t where a = :v;\n\\echo hi"
	if err := env.Vars().SetLine(env.SectionEditor, "style", "monokai"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = env.Vars().SetLine(env.SectionEditor, "style", "")
		_ = env.Vars().SetLine(env.SectionEditor, "color", "on")
	})
	h := newTest(t, "postgres")
	got := h.Text(src, ansi.PaletteTrueColor)
	if !strings.Contains(got, "\x1b[38;2;102;217;239mselect\x1b[0m") {
		t.Errorf("select is not drawn as a keyword: %q", got)
	}
	if plain := sgrRE.ReplaceAllString(got, ""); plain != src {
		t.Errorf("the text changed:\n got: %q\nwant: %q", plain, src)
	}
	for i, line := range strings.Split(got, "\n") {
		if seqs := sgrRE.FindAllString(line, -1); len(seqs) != 0 && seqs[len(seqs)-1] != "\x1b[0m" {
			t.Errorf("line %d leaves a color on: %q", i+1, line)
		}
	}
	// the tree of the line editor stays as it was
	if h.tree != nil {
		t.Errorf("Text kept its tree")
	}
	if err := env.Vars().SetLine(env.SectionEditor, "color", "off"); err != nil {
		t.Fatal(err)
	}
	if got := h.Text(src, ansi.PaletteTrueColor); got != src {
		t.Errorf("highlighting is off, and the text changed: %q", got)
	}
}

// sgrRE matches an escape sequence that sets the style of the text.
var sgrRE = regexp.MustCompile("\x1b\\[[0-9;]*m")
