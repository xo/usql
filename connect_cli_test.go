package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestConnectNamed opens databases by a driver and its parameters, and copies
// between named connections of \cset and of config.yaml, in each of their
// forms.
func TestConnectNamed(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	config := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(config, []byte("connections:\n  listed: [sqlite3, src.db]\n  dest: sq:dest.db\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	environ := []string{"USQL_CONFIG=" + config}
	for _, test := range []struct {
		name string
		args []string
		want string
	}{
		{"driver params", []string{"-X", "-c", `\c sqlite3 src.db`, "-c", "create table t (a int)", "-c", "insert into t values (1), (2)"}, "INSERT 2"},
		{"alias params", []string{"-X", "-c", `\c sq src.db`, "-c", "select count(*) as n from t"}, "2"},
		{"cset driver params", []string{"-X", "-c", `\cset s sqlite3 src.db`, "-c", `\c s`, "-c", "select count(*) as n from t"}, "2"},
		{"config list", []string{"-X", "listed", "-c", "select count(*) as n from t"}, "2"},
		{"copy cset", []string{"-X", "-c", `\cset s sq:src.db`, "-c", `\cset d sqlite3 dest.db`, "-c", `\c d`, "-c", "create table t (a int)", "-c", `\copy s d 'select a from t' t`}, "COPY 2"},
		{"copy config", []string{"-X", "-c", `\copy listed dest 'select a from t' t`}, "COPY 2"},
		{"copy url", []string{"-X", "-c", `\copy sq:src.db dest 'select a from t' t`}, "COPY 2"},
		{"copied", []string{"-X", "dest", "-c", "select count(*) as n from t"}, "6"},
	} {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr, err := runUsql(t, dir, environ, test.args...)
			if err != nil {
				t.Fatalf("%v\n%s", err, stderr)
			}
			lines := strings.Split(strings.TrimSpace(stdout), "\n")
			if n := len(lines); n > 2 && strings.HasPrefix(lines[n-1], "(") {
				lines = lines[:n-1]
			}
			if got := strings.TrimSpace(lines[len(lines)-1]); got != test.want {
				t.Errorf("stdout = %q, want it to end with %q", stdout, test.want)
			}
		})
	}
}

// TestConnectMissingFile refuses a path to a database file that does not
// exist and names no driver, and creates the file when the URL names one.
func TestConnectMissingFile(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	_, stderr, err := runUsql(t, dir, nil, "-X", "missing.db", "-c", "select 1")
	if err == nil || !strings.Contains(stderr, "missing.db does not exist: to create it, name its driver, as in sq:missing.db") {
		t.Errorf("usql missing.db: %v, stderr %q, want the error that the file does not exist", err, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "missing.db")); err == nil {
		t.Errorf("usql missing.db created the file")
	}
	if _, stderr, err := runUsql(t, dir, nil, "-X", "sq:missing.db", "-c", "select 1"); err != nil {
		t.Fatalf("usql sq:missing.db: %v\n%s", err, stderr)
	}
	if _, stderr, err := runUsql(t, dir, nil, "-X", "missing.db", "-c", "select 1"); err != nil {
		t.Errorf("usql missing.db after sq: created it: %v\n%s", err, stderr)
	}
}

// TestGsetSettingFails exits with an error when \gset names a setting of usql,
// as a script that fails in SQL does.
func TestGsetSettingFails(t *testing.T) {
	if usqlPath == "" {
		t.Skip("TestMain builds usql on Linux and macOS only")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "gset.sql")
	if err := os.WriteFile(script, []byte("select 'more' as pager \\gset\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, stderr, err := runUsql(t, dir, nil, "-X", "sq:g.db", "-f", script)
	if err == nil || !strings.Contains(stderr, `use \uset pager`) {
		t.Errorf("usql -f gset.sql: %v, stderr %q, want the error of \\set", err, stderr)
	}
}
