package pgshared

import (
	"context"
	"strings"

	"github.com/xo/transit"
	"github.com/xo/transit/grammars/postgres/postgres"
	"github.com/xo/usql/drivers"
)

// CopyFromStdin reports whether sqlstr holds a COPY ... FROM STDIN, which
// reads its rows from the client. The postgres grammar of transit reads the
// statement, so a STDIN in a string, a quoted name or a comment does not
// count. When sqlstr holds other statements too, it returns true and
// drivers.ErrCopyFromStdinNotAlone, because the driver can send the rows only
// to a statement that is sent alone.
func CopyFromStdin(sqlstr string) (bool, error) {
	// most statements are not a copy, and need no parse
	if !strings.Contains(strings.ToLower(sqlstr), "stdin") {
		return false, nil
	}
	p := transit.NewParser()
	if err := p.SetLanguage(postgres.Language()); err != nil {
		return false, err
	}
	src := []byte(sqlstr)
	tree, err := p.Parse(context.Background(), src, nil)
	if err != nil {
		return false, err
	}
	defer tree.Close()
	root := tree.RootNode()
	var found bool
	var count int
	for i := range root.NamedChildCount() {
		n, _ := root.NamedChild(i)
		if n.Kind() == "comment" {
			continue
		}
		count++
		if n.Kind() == "copy_statement" && fromStdin(n) {
			found = true
		}
	}
	switch {
	case !found:
		return false, nil
	case count != 1:
		return true, drivers.ErrCopyFromStdinNotAlone
	}
	return true, nil
}

// fromStdin reports whether the node of a COPY statement has the keywords
// FROM STDIN.
func fromStdin(n transit.Node) bool {
	var from bool
	for i := range n.ChildCount() {
		c, _ := n.Child(i)
		if c.IsNamed() {
			continue
		}
		switch c.Kind() {
		case "FROM":
			from = true
		case "STDIN":
			return from
		}
	}
	return false
}
