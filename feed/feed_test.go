package feed

import (
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"testing"

	"github.com/xo/dbmeta"
)

// postgres is the lexical forms of PostgreSQL.
var postgres = dbmeta.Syntax{DollarQuotes: true, BlockComments: true, DashComments: true}

// parse parses src in the postgres family.
func parse(t *testing.T, src string) []Item {
	t.Helper()
	p, err := NewParser(Language(postgres, false))
	if err != nil {
		t.Fatal(err)
	}
	items, err := p.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

// summary writes each item as S:text; or C:name[args], so a test can compare
// a whole parse in one string.
func summary(items []Item) string {
	var v []string
	for _, it := range items {
		switch it.Kind {
		case Statement:
			s := "S:" + strings.TrimSpace(it.Text)
			if !it.Terminated {
				s += "(open)"
			}
			v = append(v, s)
		case Command:
			var args []string
			for _, a := range it.Args {
				var parts []string
				for _, p := range a.Parts {
					parts = append(parts, it.Text[p.Start:p.End])
				}
				args = append(args, strings.Join(parts, "+"))
			}
			v = append(v, "C:"+it.Name+"["+strings.Join(args, " ")+"]")
		}
	}
	return strings.Join(v, " | ")
}

func TestParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		src, exp string
	}{
		{``, ``},
		{`select 1;`, `S:select 1;`},
		{`select 1; select 2;`, `S:select 1; | S:select 2;`},
		{`select 1`, `S:select 1(open)`},
		{"select 1\n\\g", `S:select 1(open) | C:g[]`},
		{`select 1 \g out.txt`, `S:select 1(open) | C:g[out.txt]`},
		{`select 1\g`, `S:select 1(open) | C:g[]`},
		{`\dtS+ public.*`, `C:dtS+[public.*]`},
		{`\echo foo:v 'a b'x "q r"`, `C:echo[foo+:v 'a b'+x "q r"]`},
		{"\\set n 42\nselect :n;", `C:set[n 42] | S:select :n;`},
		{`select 'a;b', "c;d", $$e;f$$;`, `S:select 'a;b', "c;d", $$e;f$$;`},
		{"select 1 -- a; comment\n;", "S:select 1 -- a; comment\n;"},
		{`select (1; 2);`, `S:select (1; 2);`},
		{`select 'open`, `S:select 'open(open)`},
		{"select 1 \\g \\x", `S:select 1(open) | C:g[] | C:x[]`},
		{"\\! ls -l", `C:![ls -l]`},
		{"\\\\ select 1;", `C:\[] | S:select 1;`},
		{`\x \\ select 1;`, `C:x[] | C:\[] | S:select 1;`},
		{`\echo a \\ \echo b`, `C:echo[a] | C:\[] | C:echo[b]`},
		{`\set x 1 \\ select :x;`, `C:set[x 1] | C:\[] | S:select :x;`},
	}
	for _, test := range tests {
		if got := summary(parse(t, test.src)); got != test.exp {
			t.Errorf("%q:\n got: %s\nwant: %s", test.src, got, test.exp)
		}
	}
}

func TestFinished(t *testing.T) {
	t.Parallel()
	tests := []struct {
		src string
		exp bool
	}{
		{``, true},
		{`-- just a comment`, true},
		{`select 1;`, true},
		{`select 1`, false},
		{`select 1 \g`, true},
		{`\dt`, true},
		{`select 'open;`, false},
		{`select (1;`, false},
		{`select /* open;`, false},
		{`select $$open;`, false},
		{"select 1;\nselect 2", false},
	}
	for _, test := range tests {
		if got := Finished(parse(t, test.src)); got != test.exp {
			t.Errorf("%q: expected %t, got %t", test.src, test.exp, got)
		}
	}
}

func TestExpand(t *testing.T) {
	t.Parallel()
	vars := map[string]string{
		"x":    "hello",
		"q":    "it's",
		"id":   `a"b`,
		"int":  "WRONG",
		"semi": "1; drop table t",
	}
	lookup := func(name string) (string, bool) {
		v, ok := vars[name]
		return v, ok
	}
	tests := []struct {
		src, exp string
	}{
		{`select :x;`, `select hello;`},
		{`select :'x';`, `select 'hello';`},
		{`select :'q';`, `select 'it''s';`},
		{`select :"id";`, `select "a""b";`},
		{`select :{?x}, :{?nope};`, `select TRUE, FALSE;`},
		{`select :nope;`, `select :nope;`},
		// a cast is not a variable, even when a variable has its name
		{`select y::int;`, `select y::int;`},
		// a value is not read again, so its ; ends nothing
		{`select :semi;`, `select 1; drop table t;`},
		// variables inside strings and names stay as they are
		{`select ':x', ":x";`, `select ':x', ":x";`},
		{`select 1\; select 2;`, `select 1; select 2;`},
	}
	for _, test := range tests {
		items := parse(t, test.src)
		if len(items) != 1 {
			t.Fatalf("%q: expected one item, got %d", test.src, len(items))
		}
		if got := expand(t, items[0], lookup); got != test.exp {
			t.Errorf("%q: expected %q, got %q", test.src, test.exp, got)
		}
	}
}

// expand returns the text of it with its variables replaced, quoted as usql
// quotes them when it is not connected.
func expand(t *testing.T, it Item, lookup Lookup) string {
	t.Helper()
	s, err := it.Expand(lookup, Double)
	if err != nil {
		t.Fatalf("expanding %q: %v", it.Text, err)
	}
	return s
}

// TestExpandQuoteError checks that a variable whose value cannot be quoted
// stays as it is written, and that the error names it, as psql reports the
// error and sends the statement.
func TestExpandQuoteError(t *testing.T) {
	t.Parallel()
	errBad := errors.New("bad value")
	lookup := func(name string) (string, bool) { return "v", true }
	quote := func(v string, ident bool) (string, error) {
		if ident {
			return "", errBad
		}
		return "<" + v + ">", nil
	}
	items := parse(t, `select :'a', :"b", :c;`)
	got, err := items[0].Expand(lookup, quote)
	if want := `select <v>, :"b", v;`; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
	if !errors.Is(err, errBad) || !strings.Contains(err.Error(), `variable :"b"`) {
		t.Errorf("expected the error of :\"b\", got %v", err)
	}
}

// entries is a LineReader that returns whole entries, as the line editor does
// at a terminal.
type entries []string

func (e *entries) ReadLine(string) (string, error) {
	if len(*e) == 0 {
		return "", io.EOF
	}
	s := (*e)[0]
	*e = (*e)[1:]
	return s, nil
}

// feedAll returns the summary of every item that s feeds.
func feedAll(t *testing.T, s *Source) string {
	t.Helper()
	var items []Item
	for {
		it, err := s.Next()
		if errors.Is(err, io.EOF) {
			return summary(items)
		}
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, it)
	}
}

func TestSourceLines(t *testing.T) {
	t.Parallel()
	src := "select\n  1\n;\n\\set n 42\nselect 'a\nb';\nselect 2 \\g\n-- end\nselect 3"
	s, err := NewSource(NewLines(strings.NewReader(src)), Language(postgres, false), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := feedAll(t, s)
	exp := "S:select\n  1\n; | C:set[n 42] | S:select 'a\nb'; | S:select 2(open) | C:g[] | S:select 3(open)"
	if got != exp {
		t.Errorf("\n got: %q\nwant: %q", got, exp)
	}
}

func TestSourceEntries(t *testing.T) {
	t.Parallel()
	e := &entries{"select 1; select 2;", "\\dt", "select 3 \\gx", "\\set x 1\n\\echo :x"}
	s, err := NewSource(e, Language(postgres, false), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := feedAll(t, s)
	exp := "S:select 1; | S:select 2; | C:dt[] | S:select 3(open) | C:gx[] | C:set[x 1] | C:echo[:x]"
	if got != exp {
		t.Errorf("\n got: %q\nwant: %q", got, exp)
	}
}

// TestSourceAlone checks that a line that SetAlone accepts is fed at once
// when nothing waits to be fed, and joins a statement that is open.
func TestSourceAlone(t *testing.T) {
	t.Parallel()
	alone := func(line string) bool { return strings.TrimSpace(line) == "help" }
	tests := []struct {
		entries entries
		alone   func(string) bool
		exp     string
	}{
		{entries{"help", "select 1;"}, alone, "S:help(open) | S:select 1;"},
		{entries{"select", "help", "1;"}, alone, "S:select\nhelp\n1;"},
		{entries{"select 1;", "help", "help", "select 2;"}, alone, "S:select 1; | S:help(open) | S:help(open) | S:select 2;"},
		{entries{`\x on`, "help"}, alone, `C:x[on] | S:help(open)`},
		{entries{"select 1; select", "help", "2;"}, alone, "S:select 1; | S:select\nhelp\n2;"},
		{entries{"help", "select 1;"}, nil, "S:help\nselect 1;"},
	}
	for _, test := range tests {
		e := test.entries
		s, err := NewSource(&e, Language(postgres, false), nil)
		if err != nil {
			t.Fatal(err)
		}
		s.SetAlone(test.alone)
		if got := feedAll(t, s); got != test.exp {
			t.Errorf("\n got: %q\nwant: %q", got, test.exp)
		}
	}
}

func TestSourcePush(t *testing.T) {
	t.Parallel()
	e := &entries{"select 2;"}
	s, err := NewSource(e, Language(postgres, false), nil)
	if err != nil {
		t.Fatal(err)
	}
	s.Push("select 1;")
	if got, exp := feedAll(t, s), "S:select 1; | S:select 2;"; got != exp {
		t.Errorf("\n got: %q\nwant: %q", got, exp)
	}
}

// TestSourceReset checks that Reset drops the lines of an open statement that
// were read and not yet parsed, as an interrupt does, and that Pending holds
// them before.
func TestSourceReset(t *testing.T) {
	t.Parallel()
	errStop := errors.New("stop")
	r := &stopEntries{entries: entries{"select", "1", "^C", "select 2;"}, err: errStop}
	s, err := NewSource(r, Language(postgres, false), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Next(); !errors.Is(err, errStop) {
		t.Fatalf("expected the error of the reader, got %v", err)
	}
	if got, exp := s.Pending(), "select\n1\n"; got != exp {
		t.Errorf("Pending() = %q, want %q", got, exp)
	}
	s.Reset()
	if got := s.Pending(); got != "" {
		t.Errorf("Pending() after Reset = %q, want nothing", got)
	}
	if got, exp := feedAll(t, s), "S:select 2;"; got != exp {
		t.Errorf("\n got: %q\nwant: %q", got, exp)
	}
}

// stopEntries is a LineReader of entries that returns err for the entry ^C.
type stopEntries struct {
	entries entries
	err     error
}

func (r *stopEntries) ReadLine(prompt string) (string, error) {
	s, err := r.entries.ReadLine(prompt)
	if s == "^C" {
		return "", r.err
	}
	return s, err
}

func TestLanguage(t *testing.T) {
	t.Parallel()
	mysql := dbmeta.Syntax{BlockComments: true, DashComments: true, HashComments: true, Backticks: true}
	if Language(postgres, false) != Language(postgres, false) {
		t.Error("expected the same language for the same forms")
	}
	if Language(postgres, false) == Language(mysql, false) {
		t.Error("expected a different language for different forms")
	}
	// the forms decide what is a comment: # is one for MySQL and not for
	// PostgreSQL
	p, err := NewParser(Language(mysql, false))
	if err != nil {
		t.Fatal(err)
	}
	items, err := p.Parse("select 1 # a; comment\n;")
	if err != nil {
		t.Fatal(err)
	}
	if got, exp := summary(items), "S:select 1 # a; comment\n;"; got != exp {
		t.Errorf("mysql:\n got: %s\nwant: %s", got, exp)
	}
	if got := summary(parse(t, "select 1 # a; b;")); !strings.HasPrefix(got, "S:select 1 # a; |") {
		t.Errorf("postgres: expected # not to be a comment, got %s", got)
	}
}

// TestBacktickNameWithQuote checks that a quote inside a name between
// backticks, as MySQL and SQLite write names, opens no string, so that the
// string after it keeps both of its backslashes (GitHub xo/usql#587, from
// PR xo/usql#593).
func TestBacktickNameWithQuote(t *testing.T) {
	t.Parallel()
	const q = "select 1 as `we'ird`, hex('a\\\\b');"
	mysql := dbmeta.Syntax{BlockComments: true, DashComments: true, HashComments: true, Backticks: true}
	p, err := NewParser(Language(mysql, false))
	if err != nil {
		t.Fatal(err)
	}
	items, err := p.Parse(q)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("expected one statement, got: %s", summary(items))
	}
	if got := expand(t, items[0], func(string) (string, bool) { return "", false }); !strings.Contains(got, `a\\b`) {
		t.Errorf("expected a\\\\b in %q", got)
	}
	var name bool
	for _, part := range items[0].Parts {
		if part.Kind == QuotedIdentifier {
			name = true
			if text := items[0].Text[part.Start:part.End]; text != "`we'ird`" {
				t.Errorf("expected the name `we'ird`, got %q", text)
			}
		}
	}
	if !name {
		t.Errorf("expected a quoted name, got parts %+v", items[0].Parts)
	}
}

// TestBrackets checks that a name between brackets, as SQL Server and SQLite
// write names, holds a quote, a ';' or the start of a comment as text, and
// that the statement after it is a statement of its own (GitHub discussion
// xo/usql#600).
func TestBrackets(t *testing.T) {
	t.Parallel()
	sqlserver := dbmeta.Syntax{BlockComments: true, DashComments: true, Brackets: true, BeginEndBlocks: true}
	p, err := NewParser(Language(sqlserver, false))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		src string
		exp string
	}{
		{"create table t1 ([a'b] int);\nselect 2;", "S:create table t1 ([a'b] int); | S:select 2;"},
		{"select [a;b], [x]]y] from t;\nselect 2;", "S:select [a;b], [x]]y] from t; | S:select 2;"},
		{"select [--a], [/*b], [\\] from t;\nselect 2;", "S:select [--a], [/*b], [\\] from t; | S:select 2;"},
		{"select [a\nb;\nselect 2;", "S:select [a\nb;\nselect 2;(open)"},
	}
	for _, test := range tests {
		items, err := p.Parse(test.src)
		if err != nil {
			t.Fatal(err)
		}
		if got := summary(items); got != test.exp {
			t.Errorf("%q:\n got: %s\nwant: %s", test.src, got, test.exp)
		}
	}
	// PostgreSQL has no names between brackets
	if got := summary(parse(t, "select [a'b];")); !strings.HasSuffix(got, "(open)") {
		t.Errorf("postgres: expected the quote to open a string, got %s", got)
	}
}

// TestByteOrderMark checks that a U+FEFF between items, as a script saved by
// an editor on Windows starts with, is white space, and that it stays text
// inside a string (transit's D141).
func TestByteOrderMark(t *testing.T) {
	t.Parallel()
	tests := []struct {
		src string
		exp string
	}{
		{"\uFEFFselect 1;\n\uFEFFselect 2;\uFEFF", "S:select 1; | S:select 2;"},
		{"select\uFEFF1;", "S:select\uFEFF1;"},
		{"select '\uFEFF';", "S:select '\uFEFF';"},
		{"\\echo a\uFEFF\n\uFEFF\\echo b", "C:echo[a] | C:echo[b]"},
	}
	for _, test := range tests {
		if got := summary(parse(t, test.src)); got != test.exp {
			t.Errorf("%q:\n got: %q\nwant: %q", test.src, got, test.exp)
		}
	}
}

func TestSourceReadLine(t *testing.T) {
	t.Parallel()
	e := &entries{"\\prompt 'Name: ' who\nBob\nselect :who;", "select 2;"}
	s, err := NewSource(e, Language(postgres, false), nil)
	if err != nil {
		t.Fatal(err)
	}
	it, err := s.Next()
	if err != nil || it.Name != "prompt" {
		t.Fatalf("expected \\prompt, got %q, %v", it.Name, err)
	}
	// \prompt takes the next line of the entry as its answer
	line, err := s.ReadLine("")
	if err != nil || line != "Bob" {
		t.Fatalf("expected Bob, got %q, %v", line, err)
	}
	if got, exp := feedAll(t, s), "S:select :who; | S:select 2;"; got != exp {
		t.Errorf("\n got: %q\nwant: %q", got, exp)
	}
}

// TestSourceSeparator checks which \\ ends the meta command before it, as
// psql reads it (issue 165). A \\ that follows a meta command on the same
// line is a Separator. A \\ at the start of a line, after a statement or
// after another \\ is not, and psql reports it as an invalid command.
func TestSourceSeparator(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		e    entries
		exp  string
	}{
		{"after a command", entries{`\echo a \\ \echo b`}, `echo \+ echo`},
		{"two commands", entries{`\echo a \\ \echo b \\ \echo c`}, `echo \+ echo \+ echo`},
		{"second in a row", entries{`\echo a \\ \\ \echo b`}, `echo \+ \- echo`},
		{"start of a line", entries{`\\ select 1;`}, `\- S`},
		{"after a statement", entries{`\x \\ select 1; \\ select * from foo;`}, `x \+ S \- S`},
		{"next line", entries{"\\echo a\n\\\\ \\echo b"}, `echo \- echo`},
		{"next entry", entries{`\echo a`, `\\ \echo b`}, `echo \- echo`},
		{"at the end", entries{`\echo a \\`}, `echo \+`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			e := test.e
			s, err := NewSource(&e, Language(postgres, false), nil)
			if err != nil {
				t.Fatal(err)
			}
			var v []string
			for {
				it, err := s.Next()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				switch {
				case it.Kind == Statement:
					v = append(v, "S")
				case it.Name == `\` && it.Separator:
					v = append(v, `\+`)
				case it.Name == `\`:
					v = append(v, `\-`)
				default:
					v = append(v, it.Name)
				}
			}
			if got := strings.Join(v, " "); got != test.exp {
				t.Errorf("got %s, want %s", got, test.exp)
			}
		})
	}
}

// TestSourceDropLine checks that DropLine drops the rest of the line of the
// last item, as psql drops it after a meta command that fails, and that the
// next line is fed.
func TestSourceDropLine(t *testing.T) {
	t.Parallel()
	for _, e := range []entries{
		{"\\foo \\echo a \\\\ select 1;\n\\echo b"},
		{"\\foo \\echo a \\\\ select 1;", "\\echo b"},
	} {
		s, err := NewSource(&e, Language(postgres, false), nil)
		if err != nil {
			t.Fatal(err)
		}
		it, err := s.Next()
		if err != nil || it.Name != "foo" {
			t.Fatalf("expected \\foo, got %q, %v", it.Name, err)
		}
		s.DropLine()
		if got, exp := feedAll(t, s), "C:echo[b]"; got != exp {
			t.Errorf("\n got: %q\nwant: %q", got, exp)
		}
	}
}

// TestBatches checks that a batch of CQL stays one statement, which is open
// until APPLY BATCH ends it, and that it is only a statement of its own where
// the dialect has batches.
func TestBatches(t *testing.T) {
	t.Parallel()
	const src = "begin batch\ninsert into t (a) values ('x;y');\ninsert into t (a) values (2);\napply batch;\nselect 1;\n"
	for _, tt := range []struct {
		name    string
		batches bool
		want    string
	}{
		{"with", true, "S:begin batch\ninsert into t (a) values ('x;y');\ninsert into t (a) values (2);\napply batch; | S:select 1;"},
		{"without", false, "S:begin batch\ninsert into t (a) values ('x;y'); | S:insert into t (a) values (2); | S:apply batch; | S:select 1;"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, err := NewParser(Language(postgres, tt.batches))
			if err != nil {
				t.Fatal(err)
			}
			items, err := p.Parse(src)
			if err != nil {
				t.Fatal(err)
			}
			if got := summary(items); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
	// an entry typed in the editor is not finished while the batch is open
	p, err := NewParser(Language(postgres, true))
	if err != nil {
		t.Fatal(err)
	}
	items, err := p.Parse("begin batch\ninsert into t (a) values (1);\n")
	if err != nil {
		t.Fatal(err)
	}
	if Finished(items) {
		t.Errorf("an open batch is finished: %q", summary(items))
	}
}

// TestSourceMatchesParse checks that a Source, which reads a line at a time,
// parses only some of them, and parses again only what a line added, feeds
// the items that one parse of the whole text gives.
func TestSourceMatchesParse(t *testing.T) {
	t.Parallel()
	mysql := dbmeta.Syntax{BlockComments: true, DashComments: true, HashComments: true, Backticks: true, BeginEndBlocks: true}
	oracle := dbmeta.Syntax{BlockComments: true, DashComments: true, BeginEndBlocks: true, AnonymousBlocks: true}
	tests := []struct {
		name string
		s    dbmeta.Syntax
		src  string
	}{
		{"statements", postgres, "select\n  1\n;\nselect 'a\nb;';\nselect 2 \\g\nselect 3 -- c;\nfrom t;\n"},
		{"commands", postgres, "\\set n 42\nselect :n\n  ;\n\\echo a;b\nselect 4"},
		{"dollar quotes", postgres, "create function f() returns int as $$\nbegin\n  return 1;\nend\n$$ language plpgsql;\nselect f();\n"},
		{"a body", mysql, "create procedure p() begin\n  select 1;\n  select 2;\nend;\nselect 3;\n# a; comment\nselect 4;\n"},
		{"dates", postgres, "insert into t values\n('7/4/1996',\n '1/2/3');\nselect 1;\n"},
		{"no end", postgres, "select 1;\nselect 2\n  from t"},
		{"oracle slash", oracle, "declare\n  x number;\nbegin\n  x := 1;\nend;\n/\nselect 1 from dual\n/\nselect (1\n/\n2) from dual;\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p, err := NewParser(Language(test.s, false))
			if err != nil {
				t.Fatal(err)
			}
			items, err := p.Parse(test.src)
			if err != nil {
				t.Fatal(err)
			}
			s, err := NewSource(NewLines(strings.NewReader(test.src)), Language(test.s, false), nil)
			if err != nil {
				t.Fatal(err)
			}
			if got, exp := feedAll(t, s), summary(items); got != exp {
				t.Errorf("\n got: %s\nwant: %s", got, exp)
			}
		})
	}
}

// TestOracleEscapedUnits checks that a PL/SQL unit whose inner semicolons are
// written as \; is one statement, and that the server gets each as ;. The
// usql grammar keeps a block that starts at BEGIN or DECLARE whole, but not
// the declarations of a unit before its BEGIN, nor a package, which has none.
// The writer escapes those, as in psql. A variable in a body, such as the :new
// of a trigger, does not end it (transit v0.7.2).
func TestOracleEscapedUnits(t *testing.T) {
	t.Parallel()
	oracle := dbmeta.Syntax{BlockComments: true, DashComments: true, BeginEndBlocks: true, AnonymousBlocks: true}
	tests := []struct {
		name, src, exp string
	}{
		{
			"declarations",
			"create function f return number as\n  n number\\;\nbegin\n  n := 1\\;\n  return n\\;\nend;\n",
			"create function f return number as\n  n number;\nbegin\n  n := 1;\n  return n;\nend;",
		},
		{
			"declarations, body unescaped",
			"create function f return number as\n  n number\\;\nbegin\n  n := 1;\n  return n;\nend;\n",
			"create function f return number as\n  n number;\nbegin\n  n := 1;\n  return n;\nend;",
		},
		{
			"trigger",
			"create trigger t before insert on x for each row\ndeclare\n  k number\\;\nbegin\n  k := 1\\;\nend;\n",
			"create trigger t before insert on x for each row\ndeclare\n  k number;\nbegin\n  k := 1;\nend;",
		},
		{
			"trigger with :new",
			"create or replace trigger t before update on d\n  for each row\nbegin\n  :new.updated_at := systimestamp;\nend;\n",
			"create or replace trigger t before update on d\n  for each row\nbegin\n  :new.updated_at := systimestamp;\nend;",
		},
		{
			"package",
			"create package p as\n  function total return number\\;\n  procedure raise_all\\;\nend p;\n",
			"create package p as\n  function total return number;\n  procedure raise_all;\nend p;",
		},
		{
			"package body",
			"create package body p as\n  function total return number as\n    t number\\;\n  begin\n    return t\\;\n  end\\;\nend p;\n",
			"create package body p as\n  function total return number as\n    t number;\n  begin\n    return t;\n  end;\nend p;",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p, err := NewParser(Language(oracle, false))
			if err != nil {
				t.Fatal(err)
			}
			items, err := p.Parse(test.src + "select 1 from dual;\n")
			if err != nil {
				t.Fatal(err)
			}
			if len(items) != 2 {
				t.Fatalf("expected the unit and the select, got: %s", summary(items))
			}
			// no variable is set, so :new stays as it is
			none := func(string) (string, bool) { return "", false }
			if got := expand(t, items[0], none); got != test.exp {
				t.Errorf("\n got: %q\nwant: %q", got, test.exp)
			}
		})
	}
}

// TestSourceLongLine checks that a line of many statements costs about what
// its size does. A Source once parsed the rest of the line again for each
// statement it fed, so that 4,000 statements on one line took 14 seconds and
// 5 GiB. The fuzz test FuzzSplit found it.
func TestSourceLongLine(t *testing.T) {
	src := strings.Repeat("select 1;", 4000) + "\n"
	s, err := NewSource(NewLines(strings.NewReader(src)), Language(postgres, false), nil)
	if err != nil {
		t.Fatal(err)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if got := strings.Count(feedAll(t, s), "S:select 1;"); got != 4000 {
		t.Fatalf("expected 4000 statements, got %d", got)
	}
	runtime.ReadMemStats(&after)
	// one parse of the 36 KB line takes a few MiB
	if mib := (after.TotalAlloc - before.TotalAlloc) >> 20; mib > 64 {
		t.Errorf("reading %d statements on one line allocated %d MiB", 4000, mib)
	}
}

// TestSourceLargeStatement checks that a statement of many lines costs about
// what its size does. A Source once parsed the whole text again for each line
// it read, so that an INSERT of 830 rows read from a file took gigabytes.
func TestSourceLargeStatement(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("insert into t values\n")
	for i := range 5000 {
		fmt.Fprintf(&sb, "  (%d, 'a row on 7/4/1996', null),\n", i)
	}
	sb.WriteString("  (0, 'the last row', null);\nselect 1;\n")
	s, err := NewSource(NewLines(strings.NewReader(sb.String())), Language(postgres, false), nil)
	if err != nil {
		t.Fatal(err)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if got := feedAll(t, s); !strings.HasSuffix(got, "S:select 1;") {
		t.Fatalf("expected the insert and the select, got: %.80s", got)
	}
	runtime.ReadMemStats(&after)
	// one parse of the 200 KB text takes a few MiB
	if mib := (after.TotalAlloc - before.TotalAlloc) >> 20; mib > 64 {
		t.Errorf("reading a statement of %d bytes allocated %d MiB", sb.Len(), mib)
	}
}

// TestBackslashEscapes checks that a backslash escapes in a string and in a
// name between double quotes only where the dialect says so, as MySQL does,
// and that it is text elsewhere, as psql reads it (transit's D142).
func TestBackslashEscapes(t *testing.T) {
	t.Parallel()
	mysql := dbmeta.Syntax{BlockComments: true, DashComments: true, HashComments: true, Backticks: true, BackslashEscapes: true}
	tests := []struct {
		syntax dbmeta.Syntax
		src    string
		exp    string
	}{
		{postgres, "select 'C:\\data\\';\nselect 2;", "S:select 'C:\\data\\'; | S:select 2;"},
		{postgres, "select E'a\\'b';\nselect 2;", "S:select E'a\\'b'; | S:select 2;"},
		{postgres, "select 1 as \"a\\\";\nselect 2;", "S:select 1 as \"a\\\"; | S:select 2;"},
		{mysql, "select 'a\\'b';\nselect 2;", "S:select 'a\\'b'; | S:select 2;"},
		{mysql, "select 'C:\\data\\';\nselect 2;", "S:select 'C:\\data\\';\nselect 2;(open)"},
		{mysql, "select 1 as \"a\\\"b\";\nselect 2;", "S:select 1 as \"a\\\"b\"; | S:select 2;"},
	}
	for _, test := range tests {
		p, err := NewParser(Language(test.syntax, false))
		if err != nil {
			t.Fatal(err)
		}
		items, err := p.Parse(test.src)
		if err != nil {
			t.Fatal(err)
		}
		if got := summary(items); got != test.exp {
			t.Errorf("%q:\n got: %q\nwant: %q", test.src, got, test.exp)
		}
	}
}

// TestNestedComments checks that a block comment holds another one only where
// the database nests them, so that a ; in it ends no statement, and so that a
// statement after it starts where the server reads it (W96). CrateDB has the
// model of PostgreSQL and does not nest.
func TestNestedComments(t *testing.T) {
	t.Parallel()
	const (
		inner   = "select 4 /* a /* n */ ; */;\nselect 2;"
		leading = "/* a /* n */ b */ select 1;\nselect 2;"
		flat    = "select 1 /* a /* n */ + 1;\nselect 2;"
	)
	for _, dialect := range []dbmeta.Dialect{"postgres", "cockroachdb", "sqlserver", "duckdb", "clickhouse"} {
		for src, exp := range map[string]string{
			inner:   "S:select 4 /* a /* n */ ; */; | S:select 2;",
			leading: "S:select 1; | S:select 2;",
			// the outer comment does not end, so the statement stays open
			flat: "S:select 1(open)",
		} {
			if got := parseDialect(t, dialect, src); got != exp {
				t.Errorf("%s: %q:\n got: %q\nwant: %q", dialect, src, got, exp)
			}
		}
		// the client shows the rows of a statement only when dbmeta finds them
		if tag, rows := dialect.Classify(leading); tag != "SELECT" || !rows {
			t.Errorf("%s: Classify(%q) = %q, %t, want SELECT with rows", dialect, leading, tag, rows)
		}
	}
	for _, dialect := range []dbmeta.Dialect{"mysql", "sqlite3", "oracle", "cratedb"} {
		if got, exp := parseDialect(t, dialect, flat), "S:select 1 /* a /* n */ + 1; | S:select 2;"; got != exp {
			t.Errorf("%s: %q:\n got: %q\nwant: %q", dialect, flat, got, exp)
		}
	}
}

// parseDialect returns the summary of src, read with the grammar of dialect.
func parseDialect(t *testing.T, dialect dbmeta.Dialect, src string) string {
	t.Helper()
	lang, ok := DialectLanguage(dialect)
	if !ok {
		t.Fatalf("no language for %s", dialect)
	}
	p, err := NewParser(lang)
	if err != nil {
		t.Fatal(err)
	}
	items, err := p.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	return summary(items)
}

// TestOneStatement checks that OneStatement escapes each ';' that would end a
// statement early, and only those, so that the statement reads as one and
// runs as written. A dump writes each statement of a schema through it.
func TestOneStatement(t *testing.T) {
	t.Parallel()
	tests := []struct {
		dialect dbmeta.Dialect
		name    string
		src     string
		exp     string
	}{
		{
			"sqlserver", "procedure with no begin",
			"create procedure p @min int = 0 as\n  select 1;\n  select 2;\n  select 3;",
			"create procedure p @min int = 0 as\n  select 1\\;\n  select 2\\;\n  select 3;",
		},
		{
			"sqlserver", "trigger with no begin",
			"create trigger t on x after insert as\n  insert into a values (1);\n  insert into b values (';');",
			"create trigger t on x after insert as\n  insert into a values (1)\\;\n  insert into b values (';');",
		},
		{
			"sqlserver", "procedure with begin",
			"create procedure p as\nbegin\n  select 1;\n  select 2;\nend;",
			"create procedure p as\nbegin\n  select 1;\n  select 2;\nend;",
		},
		{
			"postgres", "dollar quoted body",
			"create function f() returns int language plpgsql as $$\nbegin\n  perform 1;\n  return 2;\nend\n$$;",
			"create function f() returns int language plpgsql as $$\nbegin\n  perform 1;\n  return 2;\nend\n$$;",
		},
		{
			"postgres", "semicolons in a string, a name and a comment",
			"select 'a;b' as \"c;d\" /* e; */;",
			"select 'a;b' as \"c;d\" /* e; */;",
		},
		{
			"oracle", "package body",
			"create package body p as\n  function f return number as\n  begin\n    return 1;\n  end;\nend p;",
			"create package body p as\n  function f return number as\n  begin\n    return 1;\n  end;\nend p;",
		},
		{
			"mysql", "backslash in a string",
			`create procedure p() select 'a\';b';`,
			`create procedure p() select 'a\';b';`,
		},
	}
	for _, test := range tests {
		t.Run(string(test.dialect)+" "+test.name, func(t *testing.T) {
			lang, ok := DialectLanguage(test.dialect)
			if !ok {
				t.Fatalf("no language for %s", test.dialect)
			}
			p, err := NewParser(lang)
			if err != nil {
				t.Fatal(err)
			}
			got, err := OneStatement(p, test.src)
			if err != nil {
				t.Fatalf("OneStatement returned an error: %v", err)
			}
			if got != test.exp {
				t.Fatalf("\n got: %q\nwant: %q", got, test.exp)
			}
			items, err := p.Parse(got + "\nselect 4;\n")
			if err != nil {
				t.Fatal(err)
			}
			if len(items) != 2 {
				t.Fatalf("expected the statement and the select, got: %s", summary(items))
			}
			// the statement that runs is the text as written, with its ';'
			none := func(string) (string, bool) { return "", false }
			if run, want := expand(t, items[0], none), strings.TrimSuffix(test.src, ";"); run != want && run != test.src {
				t.Errorf("runs\n%q\nwant\n%q", run, want)
			}
		})
	}
}

// TestOneStatementMetaCommand checks that a text that holds a meta command is
// refused, because no escape keeps it in one statement.
func TestOneStatementMetaCommand(t *testing.T) {
	t.Parallel()
	lang, _ := DialectLanguage("sqlserver")
	p, err := NewParser(lang)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := OneStatement(p, "select 1;\n\\echo x\nselect 2;"); !errors.Is(err, ErrNotOneStatement) {
		t.Errorf("OneStatement returned %v, want %v", err, ErrNotOneStatement)
	}
}
