package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestListSchemasDuckDB checks that \dnS lists main once on DuckDB, which
// reports a schema main for each attached catalog: the database, system and
// temp.
func TestListSchemasDuckDB(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "usql")
	build := exec.Command("go", "build", "-tags", "duckdb no_drivers", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Skipf("cannot build usql with duckdb: %v\n%s", err, out)
	}
	db := "dk:" + filepath.Join(dir, "shop.duckdb")
	if out, err := exec.Command(bin, "-X", db, "-c", "create table t (a int)").CombinedOutput(); err != nil {
		t.Fatalf("creating the database: %v\n%s", err, out)
	}
	out, err := exec.Command(bin, "-X", db, "-c", `\pset format unaligned`, "-c", `\pset footer off`, "-c", `\dnS`).CombinedOutput()
	if err != nil {
		t.Fatalf("\\dnS: %v\n%s", err, out)
	}
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if name, _, ok := strings.Cut(line, "|"); ok && name != "Name" {
			names = append(names, name)
		}
	}
	if got, want := strings.Join(names, " "), "information_schema main pg_catalog"; got != want {
		t.Errorf("\\dnS lists %q, want %q\n%s", got, want, out)
	}
}
