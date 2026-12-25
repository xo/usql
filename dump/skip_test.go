package dump

import (
	"testing"

	dbdump "github.com/xo/dbmeta/dump"
)

// TestSkip checks which statements a schema-only and a data-only dump keep.
// The settings at the start of the script are kept by both, as pg_dump keeps
// them. A schema-only dump of PostgreSQL needs SET check_function_bodies =
// false, or the body of a SQL function is checked before its tables exist.
func TestSkip(t *testing.T) {
	tests := []struct {
		name                 string
		st                   dbdump.Statement
		schemaOnly, dataOnly bool
	}{
		{"preamble", dbdump.Statement{Stage: dbdump.Pre, Kind: "setting"}, true, true},
		{"setting of a schema", dbdump.Statement{Stage: dbdump.Pre, Kind: "setting", Name: "core"}, true, false},
		{"table", dbdump.Statement{Stage: dbdump.Pre, Kind: "table", Name: "core.people"}, true, false},
		{"setting before the rows", dbdump.Statement{Stage: dbdump.Data, Kind: "setting"}, false, true},
		{"setting after the rows", dbdump.Statement{Stage: dbdump.Post, Kind: "setting"}, false, true},
		{"setting of a routine", dbdump.Statement{Stage: dbdump.Post, Kind: "setting", Name: "core.f"}, true, false},
		{"check of the rows", dbdump.Statement{Stage: dbdump.Post, Kind: "check"}, false, true},
		{"sequence value", dbdump.Statement{Stage: dbdump.Post, Kind: "sequence value", Name: "core.s"}, false, true},
		{"index", dbdump.Statement{Stage: dbdump.Post, Kind: "index", Name: "core.i"}, true, false},
	}
	for _, test := range tests {
		for _, o := range []struct {
			opts Options
			keep bool
		}{
			{Options{SchemaOnly: true}, test.schemaOnly},
			{Options{DataOnly: true}, test.dataOnly},
			{Options{}, true},
		} {
			d := &Dumper{opts: o.opts}
			if keep := !d.skip(test.st); keep != o.keep {
				t.Errorf("%s with schema-only %t, data-only %t: kept %t, want %t", test.name, o.opts.SchemaOnly, o.opts.DataOnly, keep, o.keep)
			}
		}
	}
}

// TestSkipSchema checks that a dump of the tables that a pattern names makes
// no schema, and that any other dump does.
func TestSkipSchema(t *testing.T) {
	schema := dbdump.Statement{Stage: dbdump.Pre, Kind: "schema", Name: "core"}
	table := dbdump.Statement{Stage: dbdump.Pre, Kind: "table", Name: "core.people"}
	tests := []struct {
		opts Options
		skip bool
	}{
		{Options{}, false},
		{Options{Schemas: []string{"core"}}, false},
		{Options{ExcludeTables: []string{"people"}}, false},
		{Options{Tables: []string{"people"}}, true},
		{Options{Tables: []string{"core.%"}, SchemaOnly: true}, true},
	}
	for _, test := range tests {
		d := &Dumper{opts: test.opts}
		if skip := d.skip(schema); skip != test.skip {
			t.Errorf("schema with %+v: skipped %t, want %t", test.opts, skip, test.skip)
		}
		if d.skip(table) {
			t.Errorf("table with %+v: skipped", test.opts)
		}
	}
}
