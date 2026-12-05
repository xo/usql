package env

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/goccy/go-yaml/parser"
)

// TestCreateConfigDir makes a configuration directory, and checks that a
// second call, and a directory that exists, write nothing.
func TestCreateConfigDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "xdg", "usql")
	made, err := createConfigDir(dir)
	if err != nil || !made {
		t.Fatalf("createConfigDir = %t, %v, want true, nil", made, err)
	}
	// Windows has no modes of Unix
	unix := runtime.GOOS != "windows"
	if fi, err := os.Stat(dir); err != nil || unix && fi.Mode().Perm() != 0o700 {
		t.Errorf("the directory: %v, %v, want mode 0700", fi, err)
	}
	for name, want := range map[string][]byte{"config.yaml": defaultConfig, "init.sql": defaultInit} {
		file := filepath.Join(dir, name)
		got, err := os.ReadFile(file)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s: %v, and the text differs from the template", name, err)
		}
		if fi, err := os.Stat(file); err != nil || unix && fi.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v, %v, want mode 0600", name, fi, err)
		}
	}
	// the user changes config.yaml, and removes init.sql
	config := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(config, []byte("print:\n  border: 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "init.sql")); err != nil {
		t.Fatal(err)
	}
	if made, err := createConfigDir(dir); err != nil || made {
		t.Fatalf("createConfigDir again = %t, %v, want false, nil", made, err)
	}
	if got, _ := os.ReadFile(config); string(got) != "print:\n  border: 2\n" {
		t.Errorf("config.yaml changed: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "init.sql")); !os.IsNotExist(err) {
		t.Errorf("init.sql was written again: %v", err)
	}
	// an empty directory stays empty
	empty := filepath.Join(t.TempDir(), "usql")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	if made, err := createConfigDir(empty); err != nil || made {
		t.Fatalf("createConfigDir of an empty directory = %t, %v, want false, nil", made, err)
	}
	if entries, _ := os.ReadDir(empty); len(entries) != 0 {
		t.Errorf("the empty directory holds %d files", len(entries))
	}
}

// testMachine is a machine whose defaults are the values that the template
// config.yaml shows for the defaults that come from the environment.
var testMachine = machine{
	pager:        "less",
	editor:       "",
	sslmode:      "retry",
	termGraphics: "",
	locale:       "en-US",
	printPager:   "on",
}

// TestDefaultConfigSetsNothing reads the template config.yaml as usql writes
// it. Every key is commented out, so no setting changes.
func TestDefaultConfigSetsNothing(t *testing.T) {
	v := newDefaultVars(testMachine)
	before := dumpAll(t, v)
	if errs := v.LoadConfig(writeConfig(t, string(defaultConfig)), func(string) bool { return false }); len(errs) != 0 {
		t.Fatalf("LoadConfig: %v", errs)
	}
	if after := dumpAll(t, v); after != before {
		t.Errorf("the template changed the settings:\n%s\nwant:\n%s", after, before)
	}
}

// TestDefaultConfigShowsDefaults removes the # in front of each key of the
// template config.yaml, and checks that it holds every key of the sections
// usql, print, charts, history and editor, and that each value is the
// default that the man page shows.
func TestDefaultConfigShowsDefaults(t *testing.T) {
	src := uncomment(string(defaultConfig))
	v := newDefaultVars(testMachine)
	before := dump(t, v, SectionUsql, SectionPrint, SectionCharts)
	if errs := v.LoadConfig(writeConfig(t, src), func(string) bool { return false }); len(errs) != 0 {
		t.Fatalf("LoadConfig of the template without its #: %v", errs)
	}
	if after := dump(t, v, SectionUsql, SectionPrint, SectionCharts); after != before {
		t.Errorf("a value of the template is not its default:\n%s\nwant:\n%s", after, before)
	}
	keys := keysOf(t, src)
	for _, section := range Sections {
		if _, ok := keys[section]; !ok {
			t.Errorf("the template has no section %s", section)
		}
	}
	for full, want := range DocDefaults() {
		section, key, _ := strings.Cut(full, ".")
		if !keys[section][key] {
			t.Errorf("the template has no key %s", full)
			continue
		}
		if section != SectionHistory && section != SectionEditor {
			continue
		}
		// a default that says where it comes from has no value to compare
		if s, err := strconv.Unquote(want); err == nil {
			want = strconv.Quote(s)
		} else if strings.Contains(want, " ") {
			continue
		}
		if got, _ := v.lineText(section, key); got != want {
			t.Errorf("%s: the template gives %s, want %s", full, got, want)
		}
	}
}

// uncomment removes the # in front of each line of a key in the template
// config.yaml. A line of a key starts with # and a name, or with # and two
// spaces. A comment starts with # and one space, or is only #.
func uncomment(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		rest, ok := strings.CutPrefix(line, "#")
		if ok && rest != "" && (!strings.HasPrefix(rest, " ") || strings.HasPrefix(rest, "  ")) {
			lines[i] = rest
		}
	}
	return strings.Join(lines, "\n")
}

// keysOf returns the keys of each section of the configuration file src,
// read as LoadConfig reads them, so that the key null is the name null.
func keysOf(t *testing.T, src string) map[string]map[string]bool {
	t.Helper()
	f, err := parser.ParseBytes([]byte(src), 0)
	if err != nil {
		t.Fatalf("the template without its #: %v", err)
	}
	keys := make(map[string]map[string]bool)
	sections, _ := mapping(f.Docs[0].Body)
	for _, section := range sections {
		name := keyText(section.Key)
		keys[name] = make(map[string]bool)
		values, _ := mapping(section.Value)
		for _, value := range values {
			keys[name][keyText(value.Key)] = true
		}
	}
	return keys
}

// dumpAll returns the settings of every section, as \config shows them.
func dumpAll(t *testing.T, v *Variables) string {
	t.Helper()
	return dump(t, v, Sections...)
}

// dump returns the settings of the sections, as \config shows them.
func dump(t *testing.T, v *Variables, sections ...string) string {
	t.Helper()
	var b bytes.Buffer
	if err := v.DumpConfig(&b, true, sections...); err != nil {
		t.Fatal(err)
	}
	return b.String()
}
