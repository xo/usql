package drivers

import (
	"errors"
	"slices"
	"testing"

	"github.com/xo/dbmeta"
	"github.com/xo/dburl"
)

func TestSplitCopyTarget(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		dialect dbmeta.Dialect
		spec    string
		table   string
		cols    []string
	}{
		{dbmeta.PostgreSQL, "t", "t", nil},
		{dbmeta.PostgreSQL, " s.t ", "s.t", nil},
		{dbmeta.PostgreSQL, `"Mixed Case"`, `"Mixed Case"`, nil},
		{dbmeta.PostgreSQL, `s."Odd.Table"`, `s."Odd.Table"`, nil},
		{dbmeta.PostgreSQL, "t(a, b)", "t", []string{"a", "b"}},
		{dbmeta.PostgreSQL, "s.t (a,b)", "s.t", []string{"a", "b"}},
		{dbmeta.PostgreSQL, `"t(x)"(a)`, `"t(x)"`, []string{"a"}},
		{dbmeta.PostgreSQL, `t("a, b", c)`, "t", []string{`"a, b"`, "c"}},
		{dbmeta.MySQL, "t(`a,b`, c)", "t", []string{"`a,b`", "c"}},
		{dbmeta.PostgreSQL, `t("a""b", c)`, "t", []string{`"a""b"`, "c"}},
		{dbmeta.PostgreSQL, `t("a"",b", c)`, "t", []string{`"a"",b"`, "c"}},
		{dbmeta.SQLServer, "[dbo].[t(x)]([a, b], c)", "[dbo].[t(x)]", []string{"[a, b]", "c"}},
		{dbmeta.SQLServer, "t([a]],b], c)", "t", []string{"[a]],b]", "c"}},
		{dbmeta.SQLite3, "[t]([a,b])", "[t]", []string{"[a,b]"}},
	} {
		table, cols, err := splitCopyTarget(tt.dialect, tt.spec)
		if err != nil || table != tt.table || !slices.Equal(cols, tt.cols) {
			t.Errorf("splitCopyTarget(%s, %q) = %q, %q, %v, want %q, %q", tt.dialect, tt.spec, table, cols, err, tt.table, tt.cols)
		}
	}
	for _, spec := range []string{"t(a", "(a)", "t(a,)", "t()", "t(a) x"} {
		if _, _, err := splitCopyTarget(dbmeta.PostgreSQL, spec); !errors.Is(err, ErrBadCopyTarget) {
			t.Errorf("splitCopyTarget(%q) = %v, want ErrBadCopyTarget", spec, err)
		}
	}
}

// TestCopyTableName splits the table of the target of \copy as the database
// reads it, with dbmeta's Dialect.SplitIdentifier. A SQL Server or SQLite name
// in brackets is a name. It asks no server.
func TestCopyTableName(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		dialect dbmeta.Dialect
		table   string
		schema  string
		name    string
	}{
		{dbmeta.PostgreSQL, "t", "", "t"},
		{dbmeta.PostgreSQL, "S.T", "s", "t"},
		{dbmeta.PostgreSQL, `"Mixed Case"`, "", "Mixed Case"},
		{dbmeta.PostgreSQL, `s."Odd.Table"`, "s", "Odd.Table"},
		{dbmeta.PostgreSQL, `"a""b".c`, `a"b`, "c"},
		{dbmeta.MySQL, "`a.b`.c", "a.b", "c"},
		{dbmeta.Oracle, "app.books", "APP", "BOOKS"},
		{dbmeta.SQLServer, "[dbo].[t]", "dbo", "t"},
		{dbmeta.SQLServer, "dbo.[my table]", "dbo", "my table"},
		{dbmeta.SQLServer, "[a]]b]", "", "a]b"},
		{dbmeta.SQLite3, "[main].[t]", "main", "t"},
	} {
		schema, name, err := copyTableName(tt.dialect, tt.table)
		if err != nil || schema != tt.schema || name != tt.name {
			t.Errorf("copyTableName(%s, %q) = %q, %q, %v, want %q, %q", tt.dialect, tt.table, schema, name, err, tt.schema, tt.name)
		}
	}
	for _, tt := range []struct {
		dialect dbmeta.Dialect
		table   string
	}{
		{dbmeta.PostgreSQL, "a.b.c"},
		{dbmeta.PostgreSQL, ".t"},
		{dbmeta.PostgreSQL, "s."},
		{dbmeta.PostgreSQL, `"t`},
		{dbmeta.PostgreSQL, `"a"b`},
		{dbmeta.SQLServer, "db..t"},
		{dbmeta.SQLServer, "[t"},
	} {
		if _, _, err := copyTableName(tt.dialect, tt.table); !errors.Is(err, ErrBadCopyTarget) {
			t.Errorf("copyTableName(%s, %q) = %v, want ErrBadCopyTarget", tt.dialect, tt.table, err)
		}
	}
}

// TestCopyModeled refuses a target that dbmeta has no model of, or whose
// model cannot read a table or bind a value, and names the database. It asks
// no server.
func TestCopyModeled(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		url     string
		refused bool
	}{
		{"csvq:.", true},
		{"redshift://localhost/db", true},
		{"sq:x.db", false},
		{"duckdb:x.db", false},
		{"postgres://localhost/db", false},
		{"mysql://localhost/db", false},
		{"sqlserver://localhost/db", false},
		{"trino://localhost/c", false},
	} {
		u, err := dburl.Parse(test.url)
		if err != nil {
			t.Fatal(err)
		}
		err = copyModeled(u)
		var e *ErrCopyNotModeled
		switch {
		case !test.refused && err != nil:
			t.Errorf("copyModeled(%s) = %v, want nil", test.url, err)
		case test.refused && !errors.As(err, &e):
			t.Errorf("copyModeled(%s) = %v, want an *ErrCopyNotModeled", test.url, err)
		case test.refused && e.Database != u.SchemeName:
			t.Errorf("copyModeled(%s) names %q, want %q", test.url, e.Database, u.SchemeName)
		}
	}
}
