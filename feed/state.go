package feed

import (
	"context"
	"strings"

	"github.com/xo/transit"
)

// State returns what psql's %R shows in prompt2 for a row that starts after
// src. That is the state of the text at the end of src:
//
//	'  inside a string between single quotes
//	"  inside a quoted name
//	$  inside a dollar quote
//	*  inside a block comment
//	(  inside parentheses that are not closed
//	-  otherwise
//
// A string, a quoted name, a dollar quote or a comment wins over the
// parentheses around it, as in psql. Only the open statement at the end of
// src counts, so a statement that a ';' or a meta command ended before it
// adds no parentheses.
//
// The grammar of p decides each state, so what is a string or a quoted name
// follows the dialect. A name between backticks, where the dialect quotes
// names with them, and a name between [ and ], where the dialect has
// Brackets, are quoted names, so they show ". A row starts after a line end,
// so State reads src as if a line end follows it.
func State(p *Parser, src string) byte {
	b := []byte(src)
	if !strings.HasSuffix(src, "\n") {
		b = append(b, '\n')
	}
	tree, err := p.p.Parse(context.Background(), b, nil)
	if err != nil {
		return '-'
	}
	defer tree.Close()
	root := tree.RootNode()
	// The grammar has no node for a string, a name, a dollar quote or a
	// comment that is not closed. With no end, each runs to the end of the
	// input, so it holds the last line end. One that is closed ends with its
	// closing quote or */, and a comment of one line ends before the line
	// end.
	if n, ok := root.NamedDescendantForByteRange(len(b)-1, len(b)); ok && n.EndByte() == len(b) {
		switch n.Kind() {
		case "string":
			return '\''
		case "quoted_identifier":
			return '"'
		case "dollar_string":
			return '$'
		case "comment":
			return '*'
		}
	}
	// the statement at the end, which a comment can follow
	for i := root.ChildCount() - 1; i >= 0; i-- {
		n, _ := root.Child(i)
		if n.Kind() == "comment" {
			continue
		}
		if n.Kind() == "statement" && !terminated(n) && depth(n, b) > 0 {
			return '('
		}
		break
	}
	return '-'
}

// depth returns how many parentheses are open at the end of the statement
// n. The grammar has no node for a parenthesis: its scanner counts them in
// the SQL text of a statement. So depth counts them in the text that is in
// no child of n, which leaves out the strings, the quoted names, the dollar
// quotes, the comments and the variables. A ')' with no '(' before it
// counts for nothing, as in the scanner.
func depth(n transit.Node, src []byte) int {
	d, at := 0, n.StartByte()
	count := func(text []byte) {
		for _, c := range text {
			switch {
			case c == '(':
				d++
			case c == ')' && d > 0:
				d--
			}
		}
	}
	for c := range n.Children() {
		count(src[at:c.StartByte()])
		at = c.EndByte()
	}
	count(src[at:n.EndByte()])
	return d
}
