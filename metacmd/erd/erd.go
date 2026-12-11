// Package erd writes an entity relationship diagram of the tables of a schema
// as the source of a diagram, in the syntax of Mermaid or of Graphviz DOT.
//
// The package reads no database. The describe package fills a Schema from
// dbmeta, and the chart renderer draws the source that this package writes.
package erd

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Syntax is the language of the source of a diagram.
type Syntax string

// The syntaxes that a diagram can be written in.
const (
	// Mermaid is the erDiagram of Mermaid.
	Mermaid Syntax = "mermaid"
	// DOT is the DOT language of Graphviz.
	DOT Syntax = "dot"
)

// DefaultSyntax is the syntax of \erd when no syntax option is given.
const DefaultSyntax = Mermaid

// Syntaxes are the syntaxes that a diagram can be written in.
var Syntaxes = []Syntax{Mermaid, DOT}

// Schema is the tables of a diagram and the foreign keys between them.
type Schema struct {
	// Title is the title of the diagram, or empty for none.
	Title       string
	Tables      []Table
	ForeignKeys []ForeignKey
}

// Table is a table and its columns, in their order in the table.
type Table struct {
	Name    string
	Columns []Column
}

// Column is a column of a table.
type Column struct {
	Name       string
	Type       string
	Nullable   bool
	PrimaryKey bool
}

// ForeignKey is a foreign key, which is a relationship between two tables.
// Columns of Table refer to RefColumns of RefTable, in the same order.
type ForeignKey struct {
	Name       string
	Table      string
	Columns    []string
	RefTable   string
	RefColumns []string
}

// Write returns the source of the diagram of s in the syntax.
func Write(syntax Syntax, s Schema) (string, error) {
	switch syntax {
	case Mermaid:
		return WriteMermaid(s), nil
	case DOT:
		return WriteDOT(s), nil
	}
	return "", fmt.Errorf("unknown syntax %q", syntax)
}

// WriteMermaid returns the diagram of s as an erDiagram of Mermaid.
//
// Each table is an entity with an attribute for each column, which has the
// type, the name and the keys of the column. Mermaid takes no space and no
// comma in the type or the name of an attribute, so each character that it
// does not take is an underscore. When that changes the name of a column, the
// comment of the attribute holds the name.
func WriteMermaid(s Schema) string {
	var b strings.Builder
	if s.Title != "" {
		fmt.Fprintf(&b, "---\ntitle: %s\n---\n", yamlString(s.Title))
	}
	b.WriteString("erDiagram\n")
	ids := entityIDs(s.Tables)
	fks := foreignColumns(s.ForeignKeys)
	for _, t := range s.Tables {
		fmt.Fprintf(&b, "    %s", ids[t.Name])
		if ids[t.Name] != t.Name {
			fmt.Fprintf(&b, "[%s]", mermaidString(t.Name))
		}
		// an entity with no attributes is its name alone
		if len(t.Columns) == 0 {
			b.WriteString("\n")
			continue
		}
		b.WriteString(" {\n")
		for _, c := range t.Columns {
			name := mermaidWord(c.Name)
			fmt.Fprintf(&b, "        %s %s", mermaidWord(cmp.Or(c.Type, "any")), name)
			if keys := keyNames(c.PrimaryKey, fks[t.Name][c.Name]); keys != "" {
				b.WriteString(" " + keys)
			}
			if name != c.Name {
				b.WriteString(" " + mermaidString(c.Name))
			}
			b.WriteString("\n")
		}
		b.WriteString("    }\n")
	}
	for _, fk := range s.ForeignKeys {
		if _, ok := ids[fk.RefTable]; !ok {
			continue
		}
		// The table of the key has zero or more rows for each row that it
		// refers to. A key that can be NULL refers to zero or one row, and a
		// key that cannot refers to exactly one.
		parent := "||"
		if nullable(s.Tables, fk) {
			parent = "o|"
		}
		fmt.Fprintf(&b, "    %s }o--%s %s : %s\n", ids[fk.Table], parent, ids[fk.RefTable], mermaidString(strings.Join(fk.Columns, ", ")))
	}
	return b.String()
}

// WriteDOT returns the diagram of s as a directed graph of Graphviz DOT.
//
// Each table is a node with a label of HTML: a table with the name of the
// table in its first row, and a row for each column with its name, its type
// and its keys. Each foreign key is an edge from the row of its first column
// to the row of the column that it refers to, with the arrowheads of crow's
// foot notation. The graph runs from left to right, so an edge leaves the
// right side of its row and comes into the left side of the other row. The
// first cell of a row has the port cNw and the last cell the port cNe, where
// N is the position of the column.
func WriteDOT(s Schema) string {
	var b strings.Builder
	b.WriteString("digraph erd {\n")
	b.WriteString("    graph [rankdir=LR")
	if s.Title != "" {
		fmt.Fprintf(&b, ", label=%s, labelloc=t", dotString(s.Title))
	}
	b.WriteString("];\n")
	b.WriteString("    node [shape=plain];\n")
	b.WriteString("    edge [dir=both, arrowtail=crowodot];\n")
	fks := foreignColumns(s.ForeignKeys)
	// ports holds the port of each column of each table.
	ports := make(map[string]map[string]string, len(s.Tables))
	for _, t := range s.Tables {
		ports[t.Name] = make(map[string]string, len(t.Columns))
		fmt.Fprintf(&b, "    %s [label=<\n", dotString(t.Name))
		b.WriteString(`        <table border="0" cellborder="1" cellspacing="0" cellpadding="4">` + "\n")
		fmt.Fprintf(&b, `            <tr><td colspan="3" bgcolor="lightgray"><b>%s</b></td></tr>`+"\n", htmlString(t.Name))
		for i, c := range t.Columns {
			port := fmt.Sprintf("c%d", i+1)
			ports[t.Name][c.Name] = port
			fmt.Fprintf(&b, `            <tr><td port="%sw" align="left">%s</td><td align="left">%s</td><td port="%se">%s</td></tr>`+"\n",
				port, htmlString(c.Name), htmlString(c.Type), port, keyNames(c.PrimaryKey, fks[t.Name][c.Name]))
		}
		b.WriteString("        </table>\n    >];\n")
	}
	for _, fk := range s.ForeignKeys {
		if _, ok := ports[fk.RefTable]; !ok {
			continue
		}
		head := "teetee"
		if nullable(s.Tables, fk) {
			head = "teeodot"
		}
		fmt.Fprintf(&b, "    %s -> %s [arrowhead=%s, tooltip=%s];\n",
			dotEnd(fk.Table, ports[fk.Table], fk.Columns, "e"), dotEnd(fk.RefTable, ports[fk.RefTable], fk.RefColumns, "w"),
			head, dotString(fk.Name))
	}
	b.WriteString("}\n")
	return b.String()
}

// dotEnd returns the end of an edge on a side, e or w, of the row of the
// first of the columns of a table, or the table when it has no such row.
func dotEnd(table string, ports map[string]string, columns []string, side string) string {
	if len(columns) != 0 {
		if port, ok := ports[columns[0]]; ok {
			return dotString(table) + ":" + port + side + ":" + side
		}
	}
	return dotString(table)
}

// keyNames returns the keys of a column, as Mermaid names them: PK, FK or
// both.
func keyNames(primary, foreign bool) string {
	var keys []string
	if primary {
		keys = append(keys, "PK")
	}
	if foreign {
		keys = append(keys, "FK")
	}
	return strings.Join(keys, ", ")
}

// foreignColumns returns, for each table, the columns that are part of a
// foreign key.
func foreignColumns(fks []ForeignKey) map[string]map[string]bool {
	m := make(map[string]map[string]bool)
	for _, fk := range fks {
		if m[fk.Table] == nil {
			m[fk.Table] = make(map[string]bool)
		}
		for _, c := range fk.Columns {
			m[fk.Table][c] = true
		}
	}
	return m
}

// nullable reports whether a column of the foreign key can be NULL, so that a
// row refers to zero or one row of the other table.
func nullable(tables []Table, fk ForeignKey) bool {
	i := slices.IndexFunc(tables, func(t Table) bool { return t.Name == fk.Table })
	if i == -1 {
		return false
	}
	return slices.ContainsFunc(tables[i].Columns, func(c Column) bool {
		return c.Nullable && slices.Contains(fk.Columns, c.Name)
	})
}

// entityIDs returns the id of the entity of each table in Mermaid. The id is
// the name, with an underscore for each character that Mermaid does not take
// in a name. A second table with the same id gets a number after it.
func entityIDs(tables []Table) map[string]string {
	ids := make(map[string]string, len(tables))
	used := make(map[string]bool, len(tables))
	for _, t := range tables {
		id := mermaidWord(t.Name)
		for n := 2; used[id]; n++ {
			id = fmt.Sprintf("%s_%d", mermaidWord(t.Name), n)
		}
		ids[t.Name], used[id] = id, true
	}
	return ids
}

// mermaidWord returns s as a word that Mermaid takes as the name of an
// entity, or as the type or the name of an attribute. Such a word starts with
// a letter or an underscore, and holds letters, digits, hyphens, underscores,
// parentheses and brackets. A space before a parenthesis or after a comma is
// left out, as in char (10) and numeric(14, 2). Each other character that
// Mermaid does not take is an underscore, so numeric(14, 2) is
// numeric(14_2).
func mermaidWord(s string) string {
	s = strings.TrimSpace(strings.NewReplacer(" (", "(", ", ", ",").Replace(s))
	var b strings.Builder
	for i, r := range s {
		switch {
		case r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case i == 0:
			b.WriteRune('_')
			if isWordRune(r) {
				b.WriteRune(r)
			}
		case isWordRune(r):
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	if b.Len() == 0 {
		return "_"
	}
	return b.String()
}

// isWordRune reports whether Mermaid takes r after the first character of a
// word.
func isWordRune(r rune) bool {
	return r >= '0' && r <= '9' || strings.ContainsRune("-_()[]", r) || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

// mermaidString returns s in double quotes, for Mermaid. Mermaid has no
// escape for a double quote in a string, so it is a single quote.
func mermaidString(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `'`) + `"`
}

// yamlString returns s in double quotes, for the front matter of Mermaid.
func yamlString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(s) + `"`
}

// dotString returns s as a string of DOT in double quotes.
func dotString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(s) + `"`
}

// htmlString returns s as text in a label of HTML of DOT.
func htmlString(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
