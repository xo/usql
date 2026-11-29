package feed

import (
	"testing"

	"github.com/xo/dbmeta"
)

// TestState checks the state that %R shows in prompt2 at the end of a text,
// as psql shows it: ' in a string, " in a quoted name, $ in a dollar quote, *
// in a block comment, ( in open parentheses and - otherwise.
func TestState(t *testing.T) {
	t.Parallel()
	mysql := dbmeta.Syntax{BlockComments: true, DashComments: true, HashComments: true, Backticks: true}
	sqlserver := dbmeta.Syntax{BlockComments: true, DashComments: true, Brackets: true, BeginEndBlocks: true}
	tests := []struct {
		s    dbmeta.Syntax
		src  string
		want byte
	}{
		{postgres, "", '-'},
		{postgres, "select 1\n", '-'},
		{postgres, "select 1;\n", '-'},
		{postgres, "select 'a\n", '\''},
		{postgres, "select 'a\nb\n", '\''},
		{postgres, "select 'a'\n", '-'},
		// a doubled quote is a quote in the string
		{postgres, "select 'a''\n", '\''},
		{postgres, "select 'a'''\n", '-'},
		// a backslash escapes a quote only in an E string
		{postgres, "select e'a\\'\n", '\''},
		{postgres, "select 'a\\'\n", '-'},
		{postgres, "select \"a\n", '"'},
		{postgres, "select \"a\"\n", '-'},
		{postgres, "select $$a\n", '$'},
		{postgres, "select $f$a$$\n", '$'},
		{postgres, "select $f$a$f$\n", '-'},
		{postgres, "select 1 /* x\n", '*'},
		{postgres, "select 1 /* x */\n", '-'},
		{postgres, "/* x\n", '*'},
		// a block comment does not nest in the grammar, where it does in
		// psql
		{postgres, "select /* /* */ 1\n", '-'},
		{postgres, "select 1 -- x\n", '-'},
		{postgres, "select (1,\n", '('},
		{postgres, "select ((1)\n", '('},
		{postgres, "select (1)\n", '-'},
		{postgres, "select 1)\n", '-'},
		{postgres, "select 1) + (2\n", '('},
		// a parenthesis in a string, a quoted name or a comment does not
		// count
		{postgres, "select '(' \n", '-'},
		{postgres, "select \"(\"\n", '-'},
		{postgres, "select ( /* ) */ 1,\n", '('},
		{postgres, "select (\n-- )\n1,\n", '('},
		{postgres, "select (1 -- x\n", '('},
		// a string or a comment wins over the parentheses around it
		{postgres, "select ('a\n", '\''},
		{postgres, "select (1 /* x\n", '*'},
		// only the open statement counts
		{postgres, "select (1);\nselect (\n", '('},
		{postgres, "select (1;\n", '('},
		{postgres, "select (1));\nselect 2\n", '-'},
		{postgres, "select 'a';\nselect 1\n", '-'},
		{postgres, "select (\n\\echo x\n", '-'},
		// a meta command ends at the line end, and a string in it too
		{postgres, "\\echo 'a\n", '-'},
		// with no line end at the end, State reads one there
		{postgres, "select 'a", '\''},
		{postgres, "select 'a'", '-'},
		{postgres, "select 1 -- x", '-'},
		{postgres, "select (", '('},
		// the forms of the dialect decide
		{mysql, "select `a\n", '"'},
		{mysql, "select $$a\n", '-'},
		{mysql, "select (1 # )\n", '('},
		{sqlserver, "select [a\n", '"'},
		{sqlserver, "select [a]]\n", '"'},
		{sqlserver, "select [a]\n", '-'},
	}
	for _, test := range tests {
		p, err := NewParser(Language(test.s, false))
		if err != nil {
			t.Fatal(err)
		}
		if got := State(p, test.src); got != test.want {
			t.Errorf("State(%q) = %q, want %q", test.src, got, test.want)
		}
	}
}
