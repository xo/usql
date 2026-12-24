package handler

import (
	"context"
	"testing"

	"github.com/xo/dburl"
	"github.com/xo/usql/metacmd/complete"
	"github.com/xo/usql/metacmd/describe"
)

// TestCompletionInMemory checks that completion finds the tables of a SQLite
// database in memory, which only the connection of the session sees, also in
// an open transaction (W97).
func TestCompletionInMemory(t *testing.T) {
	ctx := context.Background()
	h, _, _ := newConfigHandler(t)
	if err := h.Open(ctx, sqliteScheme+"::memory:"); err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	m, err := h.metadata(ctx)
	if err != nil {
		t.Fatal(err)
	}
	src := describe.Source(m, h.completionDB())
	for _, test := range []struct {
		command string
		table   string
	}{
		{"create table authors (id int);", "authors"},
		{`\begin \\ create table books (id int);`, "books"},
	} {
		if err := h.RunCommand(test.command); err != nil {
			t.Fatalf("%s: %v", test.command, err)
		}
		objs, err := src.Objects(complete.Tables, complete.Filter{Name: test.table + "%"})
		if err != nil {
			t.Fatalf("after %s: %v", test.command, err)
		}
		if len(objs) != 1 || objs[0].Name != test.table {
			t.Errorf("after %s: got %v, want the table %s", test.command, objs, test.table)
		}
	}
}

// TestInMemory checks which URLs open a SQLite database in memory.
func TestInMemory(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		url string
		exp bool
	}{
		{"sqlite3::memory:", true},
		{"sqlite3://:memory:", true},
		{"sqlite3::memory:?_fk=1", true},
		{"moderncsqlite::memory:", true},
		{"sqlite3:file::memory:?cache=shared", true},
		{"sqlite3:file:a.db?mode=memory", true},
		{"sqlite3:a.db", false},
		{"sqlite3:/tmp/memory.db", false},
		{"duckdb:", false},
	} {
		u, err := dburl.Parse(test.url)
		if err != nil {
			t.Fatalf("%s: %v", test.url, err)
		}
		if got := inMemory(u); got != test.exp {
			t.Errorf("inMemory(%s) = %t, want %t (DSN %q)", test.url, got, test.exp, u.DSN)
		}
	}
}
