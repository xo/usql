package metacmd

import (
	"context"
	"strings"
	"testing"

	"github.com/xo/dbmeta"
	"github.com/xo/transit"
	"github.com/xo/transit/grammars/usql"
	"github.com/xo/usql/feed"
)

// TestGrammarCommands checks that transit's usql grammar reads every name of
// every meta command in descs, with each combination of its modifiers, as
// usql does (W35). The grammar has its own table of the commands, from
// metacmd/descs.go, so a command that usql adds without a row there fails
// here.
//
// The grammar gives the base name of a command and its letters after it as
// modifier nodes. The letters of a kind of object, such as the a of \dfa, are
// modifier nodes too. So the base name and the modifier nodes together must
// give the name, and the modifiers of the name, such as the S and + of
// \dfaS+, must end the modifier nodes. The argument after the name must
// stay an argument.
func TestGrammarCommands(t *testing.T) {
	p := transit.NewParser()
	if err := p.SetLanguage(usql.Language()); err != nil {
		t.Fatal(err)
	}
	fp, err := feed.NewParser(feed.Language(dbmeta.Syntax{}, false))
	if err != nil {
		t.Fatal(err)
	}
	for i := range sections {
		for _, d := range descs[i] {
			for _, n := range d.names() {
				src := `\` + n.name + " arg\n"
				base, mods := grammarCommand(t, p, src)
				if got := base + mods; got != n.name {
					t.Errorf("%q: the grammar reads the name %q and the modifiers %q, want the name %q", src, base, mods, n.name)
					continue
				}
				// a later command wins, as in cmds, so \dx is the extensions
				// and not \d with x, and the grammar takes the longest base
				if want := modifiers(n.name); !strings.HasSuffix(mods, want) {
					t.Errorf("%q: the grammar reads the modifiers %q, which do not end with %q", src, mods, want)
				}
				items, err := fp.Parse(src)
				switch {
				case err != nil:
					t.Errorf("%q: %v", src, err)
				case len(items) != 1 || items[0].Kind != feed.Command || items[0].Name != n.name:
					t.Errorf("%q: feed reads %+v, want the command %q", src, items, n.name)
				case len(items[0].Args) != 1:
					t.Errorf("%q: feed reads the arguments %+v, want one", src, items[0].Args)
				}
			}
		}
	}
}

// grammarCommand parses src, which holds one meta command, and returns the
// text of its name without the backslash and the text of its modifier nodes.
func grammarCommand(t *testing.T, p *transit.Parser, src string) (string, string) {
	t.Helper()
	tree, err := p.Parse(context.Background(), []byte(src), nil)
	if err != nil {
		t.Fatalf("%q: %v", src, err)
	}
	root := tree.RootNode()
	if root.ChildCount() == 0 {
		t.Fatalf("%q: the tree %s is empty", src, root)
	}
	cmd, _ := root.Child(0)
	if cmd.Kind() != "meta_command" {
		t.Fatalf("%q: the tree %s holds no meta command", src, root)
	}
	var base, mods strings.Builder
	for i := range cmd.ChildCount() {
		c, _ := cmd.Child(i)
		switch {
		case cmd.FieldNameForChild(i) == "name":
			base.WriteString(strings.TrimPrefix(c.Text([]byte(src)), `\`))
		case c.Kind() == "modifier":
			mods.WriteString(c.Text([]byte(src)))
		}
	}
	return base.String(), mods.String()
}
