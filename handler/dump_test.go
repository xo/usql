package handler

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	dbdump "github.com/xo/dbmeta/dump"
	"github.com/xo/usql/dump"
)

// TestDumpFormat writes the schema of a SQLite database as dbmeta's snapshot,
// in JSON and in YAML. dbmeta reads the JSON back, the YAML holds the same
// snapshot, and neither holds a row. A format that is not known, and an
// option that the snapshot cannot use, fail before anything is written.
func TestDumpFormat(t *testing.T) {
	h, _, _ := newConfigHandler(t)
	ctx := context.Background()
	if err := h.Open(ctx, sqliteScheme+":"+filepath.Join(t.TempDir(), "d.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	for _, stmt := range []string{
		`create table authors (id integer primary key, name text not null default '1');`,
		`create table books (id integer primary key, author_id integer references authors (id), title text);`,
		`create index books_title on books (title);`,
		"create view titles as\nselect title\n  from books;",
		`insert into authors values (1, 'Ursula Le Guin');`,
		`insert into books values (1, 1, 'The Dispossessed');`,
	} {
		if err := h.RunCommand(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	write := func(t *testing.T, opts dump.Options) []byte {
		t.Helper()
		var buf bytes.Buffer
		if err := h.Dump(ctx, &buf, opts); err != nil {
			t.Fatalf("dump %+v: %v", opts, err)
		}
		for _, row := range []string{"Ursula", "Dispossessed"} {
			if bytes.Contains(buf.Bytes(), []byte(row)) {
				t.Errorf("the %s dump holds the row value %q", opts.Format, row)
			}
		}
		return buf.Bytes()
	}

	b := write(t, dump.Options{Format: dump.FormatJSON})
	snap, err := dbdump.ParseSnapshot(b)
	if err != nil {
		t.Fatalf("dbmeta cannot read the json dump: %v\n%s", err, b)
	}
	var tables, views []string
	for _, s := range snap.Schemas {
		for _, tbl := range s.Tables {
			tables = append(tables, tbl.Name)
		}
		for _, v := range s.Views {
			views = append(views, v.Name)
		}
	}
	if !slices.Equal(tables, []string{"authors", "books"}) || !slices.Equal(views, []string{"titles"}) {
		t.Errorf("the json dump has the tables %v and the views %v, want [authors books] and [titles]", tables, views)
	}
	if again := write(t, dump.Options{Format: dump.FormatJSON}); !bytes.Equal(again, b) {
		t.Errorf("two json dumps of the same database differ:\n%s\n%s", b, again)
	}

	y := write(t, dump.Options{Format: dump.FormatYAML, SchemaOnly: true, Tables: []string{"%"}})
	if !bytes.HasPrefix(y, []byte("version: ")) {
		t.Errorf("the yaml dump does not start with the version, as the json does:\n%s", y)
	}
	j, err := yaml.YAMLToJSON(y)
	if err != nil {
		t.Fatalf("the yaml dump does not parse: %v\n%s", err, y)
	}
	ysnap, err := dbdump.ParseSnapshot(j)
	if err != nil {
		t.Fatalf("dbmeta cannot read the yaml dump as json: %v\n%s", err, j)
	}
	if !reflect.DeepEqual(ysnap, snap) {
		t.Errorf("the yaml dump holds another snapshot than the json dump:\n%s\n%s", y, b)
	}

	for _, test := range []struct {
		opts dump.Options
		want error
	}{
		{dump.Options{Format: "bogus"}, dump.ErrUnknownFormat},
		{dump.Options{Format: dump.FormatJSON, DataOnly: true}, dump.ErrNotForSnapshot},
		{dump.Options{Format: dump.FormatYAML, Target: "duckdb"}, dump.ErrNotForSnapshot},
	} {
		var buf bytes.Buffer
		if err := h.Dump(ctx, &buf, test.opts); !errors.Is(err, test.want) || buf.Len() != 0 {
			t.Errorf("dump %+v returned %v and wrote %d bytes, want %v and nothing", test.opts, err, buf.Len(), test.want)
		}
	}
	// the sql script is still the default
	var buf bytes.Buffer
	if err := h.Dump(ctx, &buf, dump.Options{RestrictKey: "k"}); err != nil || !strings.Contains(buf.String(), "Ursula") {
		t.Errorf("the default dump returned %v, and has no rows:\n%s", err, buf.String())
	}
}
