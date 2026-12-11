package describe

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/xo/dbmeta"
	"github.com/xo/usql/metacmd/erd"
	"github.com/xo/usql/text"
)

// Diagram reads the tables of a schema, their columns and the foreign keys
// between them from dbmeta, for \erd. An empty schema is the schema that a
// name with no schema resolves in, which dbmeta's CurrentSchema gives. A
// database that has no CurrentSchema gives the tables of every schema that
// is not a system schema.
//
// A foreign key that refers to a table outside the tables, such as a table of
// another schema, refers to that table by its schema and its name. A database
// that dbmeta cannot read the foreign keys of gives the tables with no
// foreign keys.
func (f *Formatter) Diagram(ctx context.Context, schema string) (erd.Schema, error) {
	const cmd = `\erd`
	if !f.supports(dbmeta.Tables) || !f.supports(dbmeta.Columns) {
		return erd.Schema{}, f.notSupported(cmd)
	}
	if schema == "" && f.supports(dbmeta.CurrentSchema) {
		res, err := all(ctx, f, dbmeta.CurrentSchema, dbmeta.Args{})
		if err != nil {
			return erd.Schema{}, err
		}
		if len(res) != 0 {
			schema = res[0].Name
		}
	}
	// the schema is a pattern of dbmeta, in which an underscore matches any
	// character, so each answer is compared with the schema again
	in := func(s string) bool {
		return schema == "" || s == "" || s == schema
	}
	args := dbmeta.Args{Schema: schema}
	tables, err := all(ctx, f, dbmeta.Tables, args)
	if err != nil {
		return erd.Schema{}, f.check(cmd, err)
	}
	tables = slices.DeleteFunc(tables, func(t dbmeta.Table) bool {
		return classOf(t.Type) != classTable || !in(t.Schema)
	})
	if len(tables) == 0 {
		return erd.Schema{}, f.noTables(ctx, schema)
	}
	slices.SortStableFunc(tables, func(a, b dbmeta.Table) int {
		return cmp.Or(cmp.Compare(a.Schema, b.Schema), cmp.Compare(a.Name, b.Name))
	})
	// a table has its schema in its name only when the tables are in more
	// than one schema
	qualify := slices.ContainsFunc(tables, func(t dbmeta.Table) bool { return t.Schema != tables[0].Schema })
	names := make(map[string]string, len(tables))
	for _, t := range tables {
		name := t.Name
		if qualify {
			name = t.Schema + "." + t.Name
		}
		names[t.Schema+"."+t.Name] = name
	}
	columns, err := all(ctx, f, dbmeta.Columns, args)
	if err != nil {
		return erd.Schema{}, f.check(cmd, err)
	}
	slices.SortStableFunc(columns, func(a, b dbmeta.Column) int {
		return cmp.Compare(a.Ordinal, b.Ordinal)
	})
	byTable := make(map[string][]erd.Column, len(tables))
	for _, c := range columns {
		key := c.Schema + "." + c.Table
		if _, ok := names[key]; ok {
			byTable[key] = append(byTable[key], erd.Column{Name: c.Name, Type: c.DataType, Nullable: c.Nullable, PrimaryKey: c.PrimaryKey})
		}
	}
	s := erd.Schema{Tables: make([]erd.Table, 0, len(tables))}
	for _, t := range tables {
		key := t.Schema + "." + t.Name
		s.Tables = append(s.Tables, erd.Table{Name: names[key], Columns: byTable[key]})
	}
	s.ForeignKeys, err = f.foreignKeys(ctx, args, names, s.Tables, in)
	if err != nil {
		return erd.Schema{}, f.check(cmd, err)
	}
	return s, nil
}

// foreignKeys returns the foreign keys of the tables in names, which holds the
// name in the diagram of each table by its schema and name, from the columns
// of the constraints that dbmeta gives. A key that refers to the primary key
// of a table without naming its columns refers to the columns of the primary
// key, as SQLite records such a key.
func (f *Formatter) foreignKeys(ctx context.Context, args dbmeta.Args, names map[string]string, tables []erd.Table, in func(string) bool) ([]erd.ForeignKey, error) {
	cols, err := optional(all(ctx, f, dbmeta.ConstraintColumns, args))
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(cols, func(a, b dbmeta.ConstraintColumn) int {
		return cmp.Compare(a.Ordinal, b.Ordinal)
	})
	var order []string
	keys := make(map[string]*erd.ForeignKey)
	for _, c := range cols {
		if !c.ForeignTable.Valid || c.ForeignTable.V == "" || !in(c.Schema) {
			continue
		}
		table, ok := names[c.Schema+"."+c.Table]
		if !ok {
			continue
		}
		// a key to a table of another schema keeps the name of the table
		// with its schema. The diagram marks its columns, and draws no line.
		refSchema := cmp.Or(null(c.ForeignSchema), c.Schema)
		ref, ok := lookupTable(names, refSchema, c.ForeignTable.V)
		if !ok {
			ref = refSchema + "." + c.ForeignTable.V
		}
		key := c.Schema + "." + c.Table + "." + c.Constraint
		fk, ok := keys[key]
		if !ok {
			fk = &erd.ForeignKey{Name: c.Constraint, Table: table, RefTable: ref}
			keys[key] = fk
			order = append(order, key)
		}
		fk.Columns = append(fk.Columns, c.Name)
		if n := null(c.ForeignName); n != "" {
			fk.RefColumns = append(fk.RefColumns, n)
		}
	}
	slices.Sort(order)
	fks := make([]erd.ForeignKey, 0, len(order))
	for _, key := range order {
		fk := keys[key]
		if len(fk.RefColumns) == 0 {
			fk.RefColumns = primaryKey(tables, fk.RefTable)
		}
		fks = append(fks, *fk)
	}
	return fks, nil
}

// noTables returns the error of \erd for a schema that has no tables. When
// dbmeta lists the schemas, a schema that is not among them has no schema
// error, so that a schema with a wrong name does not draw an empty
// diagram.
func (f *Formatter) noTables(ctx context.Context, schema string) error {
	if schema == "" {
		return errors.New(text.ERDNoTablesInDatabase)
	}
	if f.supports(dbmeta.Schemas) {
		// the name is a pattern of dbmeta, so each answer is compared again
		schemas, err := all(ctx, f, dbmeta.Schemas, dbmeta.Args{Name: schema, WithSystem: true})
		if err != nil {
			return f.check(`\erd`, err)
		}
		if !slices.ContainsFunc(schemas, func(s dbmeta.Schema) bool { return s.Name == schema }) {
			return fmt.Errorf(text.ERDNoSchema, schema)
		}
	}
	return fmt.Errorf(text.ERDNoTables, schema)
}

// lookupTable returns the name in the diagram of the table name in schema.
// A database that folds the case of a name, such as SQLite, can record a
// foreign key with another case than the table, so a name that does not
// match is matched without its case.
func lookupTable(names map[string]string, schema, name string) (string, bool) {
	if n, ok := names[schema+"."+name]; ok {
		return n, true
	}
	for key, n := range names {
		if strings.EqualFold(key, schema+"."+name) {
			return n, true
		}
	}
	return "", false
}

// primaryKey returns the columns of the primary key of a table.
func primaryKey(tables []erd.Table, name string) []string {
	var cols []string
	for _, t := range tables {
		if t.Name != name {
			continue
		}
		for _, c := range t.Columns {
			if c.PrimaryKey {
				cols = append(cols, c.Name)
			}
		}
	}
	return cols
}
