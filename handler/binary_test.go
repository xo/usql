package handler

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo/usql/env"
)

// TestBinarySQLite prints a SQLite BLOB as psql prints a bytea: \x and lower
// case hex, and \x alone for an empty value. dbmeta says which columns of
// SQLite are binary, from the type name BLOB.
func TestBinarySQLite(t *testing.T) {
	h, stdout, stderr := newConfigHandler(t)
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "b.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	t.Cleanup(func() { _ = env.Vars().SetOption("print.format=aligned") })
	for _, cmd := range []string{
		`create table b (id integer, v blob);`,
		`insert into b values (1, x'00ff41'), (2, x''), (3, null);`,
		`\pset format csv`,
	} {
		if err := h.RunCommand(cmd); err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, stderr)
		}
	}
	stdout.Reset()
	if err := h.RunCommand(`select id, v from b order by id;`); err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	want := "id,v\n1,\\x00ff41\n2,\\x\n3,\n"
	if got := strings.ReplaceAll(stdout.String(), "\r\n", "\n"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
