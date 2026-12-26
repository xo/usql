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

// TestShowFunctionDuckDB checks that \sf prints the statement of a macro of
// DuckDB, which keeps the body and the parameters apart, and that the
// statement creates the macro again (W116).
func TestShowFunctionDuckDB(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "usql")
	build := exec.Command("go", "build", "-tags", "duckdb no_drivers", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Skipf("cannot build usql with duckdb: %v\n%s", err, out)
	}
	run := func(t *testing.T, db string, commands ...string) string {
		t.Helper()
		args := []string{"-X", "-q", "-A", "-t", "dk:" + filepath.Join(dir, db)}
		for _, c := range commands {
			args = append(args, "-c", c)
		}
		out, err := exec.Command(bin, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%q: %v\n%s", commands, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	def := run(t, "one.duckdb", "create macro twice(n) as n * 2", `\sf twice`)
	if !strings.HasPrefix(strings.ToUpper(def), "CREATE") {
		t.Fatalf("\\sf printed %q, want a CREATE statement", def)
	}
	if got := run(t, "two.duckdb", def, "select twice(21)"); got != "42" {
		t.Errorf("the macro of %q returned %q, want 42", def, got)
	}
}
