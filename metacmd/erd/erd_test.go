package erd

import (
	"slices"
	"strings"
	"testing"
)

// TestWriteMermaid checks the erDiagram of Mermaid of a schema.
func TestWriteMermaid(t *testing.T) {
	want := `---
title: "Shop \"main\""
---
erDiagram
    customers {
        integer id PK
        character_varying(40) name
        integer referred_by FK
    }
    order_lines["order lines"] {
        integer order_id PK, FK
        integer line PK
        numeric(10_2) price
        any _2nd_note "2nd note"
    }
    orders {
        integer id PK
        integer customer_id FK
        char(8) coupon FK
    }
    empty
    customers }o--o| customers : "referred_by"
    order_lines }o--|| orders : "order_id"
    orders }o--|| customers : "customer_id"
`
	if got := WriteMermaid(testSchema()); got != want {
		t.Errorf("WriteMermaid =\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteDOT checks the graph of DOT of a schema.
func TestWriteDOT(t *testing.T) {
	want := `digraph erd {
    graph [rankdir=LR, label="Shop \"main\"", labelloc=t];
    node [shape=plain];
    edge [dir=both, arrowtail=crowodot];
    "customers" [label=<
        <table border="0" cellborder="1" cellspacing="0" cellpadding="4">
            <tr><td colspan="3" bgcolor="lightgray"><b>customers</b></td></tr>
            <tr><td port="c1w" align="left">id</td><td align="left">integer</td><td port="c1e">PK</td></tr>
            <tr><td port="c2w" align="left">name</td><td align="left">character varying(40)</td><td port="c2e"></td></tr>
            <tr><td port="c3w" align="left">referred_by</td><td align="left">integer</td><td port="c3e">FK</td></tr>
        </table>
    >];
    "order lines" [label=<
        <table border="0" cellborder="1" cellspacing="0" cellpadding="4">
            <tr><td colspan="3" bgcolor="lightgray"><b>order lines</b></td></tr>
            <tr><td port="c1w" align="left">order_id</td><td align="left">integer</td><td port="c1e">PK, FK</td></tr>
            <tr><td port="c2w" align="left">line</td><td align="left">integer</td><td port="c2e">PK</td></tr>
            <tr><td port="c3w" align="left">price</td><td align="left">numeric(10, 2)</td><td port="c3e"></td></tr>
            <tr><td port="c4w" align="left">2nd note</td><td align="left"></td><td port="c4e"></td></tr>
        </table>
    >];
    "orders" [label=<
        <table border="0" cellborder="1" cellspacing="0" cellpadding="4">
            <tr><td colspan="3" bgcolor="lightgray"><b>orders</b></td></tr>
            <tr><td port="c1w" align="left">id</td><td align="left">integer</td><td port="c1e">PK</td></tr>
            <tr><td port="c2w" align="left">customer_id</td><td align="left">integer</td><td port="c2e">FK</td></tr>
            <tr><td port="c3w" align="left">coupon</td><td align="left">char (8)</td><td port="c3e">FK</td></tr>
        </table>
    >];
    "empty" [label=<
        <table border="0" cellborder="1" cellspacing="0" cellpadding="4">
            <tr><td colspan="3" bgcolor="lightgray"><b>empty</b></td></tr>
        </table>
    >];
    "customers":c3e:e -> "customers":c1w:w [arrowhead=teeodot, tooltip="customers_referred_by_fkey"];
    "order lines":c1e:e -> "orders":c1w:w [arrowhead=teetee, tooltip="lines_order_fkey"];
    "orders":c2e:e -> "customers":c1w:w [arrowhead=teetee, tooltip="orders_customer_fkey"];
}
`
	if got := WriteDOT(testSchema()); got != want {
		t.Errorf("WriteDOT =\n%s\nwant:\n%s", got, want)
	}
}

// TestWrite checks that Write writes each syntax, and refuses a syntax that
// it does not know.
func TestWrite(t *testing.T) {
	for _, syntax := range Syntaxes {
		src, err := Write(syntax, testSchema())
		if err != nil {
			t.Fatalf("Write(%s): %v", syntax, err)
		}
		start := map[Syntax]string{Mermaid: "---\n", DOT: "digraph "}[syntax]
		if !strings.HasPrefix(src, start) {
			t.Errorf("Write(%s) starts with %.20q, want %q", syntax, src, start)
		}
	}
	if !slices.Contains(Syntaxes, DefaultSyntax) {
		t.Errorf("the default syntax %q is not one of %v", DefaultSyntax, Syntaxes)
	}
	if _, err := Write("plantuml", testSchema()); err == nil {
		t.Error("Write(plantuml) = nil error, want an error")
	}
}

// TestMermaidWord checks the words that Mermaid takes as a name or a type.
func TestMermaidWord(t *testing.T) {
	tests := []struct {
		s, want string
	}{
		{"id", "id"},
		{"character varying(40)", "character_varying(40)"},
		{"char (10)", "char(10)"},
		{"numeric(14, 2)", "numeric(14_2)"},
		{"int[]", "int[]"},
		{"2nd", "_2nd"},
		{"-x", "_-x"},
		{"größe", "gr__e"},
		{"", "_"},
	}
	for _, test := range tests {
		if got := mermaidWord(test.s); got != test.want {
			t.Errorf("mermaidWord(%q) = %q, want %q", test.s, got, test.want)
		}
	}
}

// TestEntityIDs checks that two tables whose names give the same word have
// two ids.
func TestEntityIDs(t *testing.T) {
	ids := entityIDs([]Table{{Name: "a b"}, {Name: "a_b"}, {Name: "a-b"}})
	want := map[string]string{"a b": "a_b", "a_b": "a_b_2", "a-b": "a-b"}
	for name, id := range want {
		if ids[name] != id {
			t.Errorf("the id of %q is %q, want %q", name, ids[name], id)
		}
	}
}

// testSchema returns a schema with the cases that the writers handle: a
// composite key, a key that can be NULL, a key of a table to itself, a key to
// a table that is not in the schema, a table with no columns, and names and
// types that Mermaid does not take as they are.
func testSchema() Schema {
	return Schema{
		Title: `Shop "main"`,
		Tables: []Table{
			{Name: "customers", Columns: []Column{
				{Name: "id", Type: "integer", PrimaryKey: true},
				{Name: "name", Type: "character varying(40)"},
				{Name: "referred_by", Type: "integer", Nullable: true},
			}},
			{Name: "order lines", Columns: []Column{
				{Name: "order_id", Type: "integer", PrimaryKey: true},
				{Name: "line", Type: "integer", PrimaryKey: true},
				{Name: "price", Type: "numeric(10, 2)"},
				{Name: "2nd note", Type: "", Nullable: true},
			}},
			{Name: "orders", Columns: []Column{
				{Name: "id", Type: "integer", PrimaryKey: true},
				{Name: "customer_id", Type: "integer"},
				{Name: "coupon", Type: "char (8)", Nullable: true},
			}},
			{Name: "empty"},
		},
		ForeignKeys: []ForeignKey{
			{Name: "customers_referred_by_fkey", Table: "customers", Columns: []string{"referred_by"}, RefTable: "customers", RefColumns: []string{"id"}},
			{Name: "lines_order_fkey", Table: "order lines", Columns: []string{"order_id"}, RefTable: "orders", RefColumns: []string{"id"}},
			{Name: "orders_customer_fkey", Table: "orders", Columns: []string{"customer_id"}, RefTable: "customers", RefColumns: []string{"id"}},
			{Name: "orders_coupon_fkey", Table: "orders", Columns: []string{"coupon"}, RefTable: "coupons", RefColumns: []string{"code"}},
		},
	}
}
