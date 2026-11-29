package cmdline

import (
	"slices"
	"testing"

	"github.com/xo/usql/dump"
)

// TestOptions checks that Options lists every option that Flags defines,
// except -h, in the same order, and that the facts of a few options are
// right.
func TestOptions(t *testing.T) {
	options := Options()
	byName := make(map[string]Option)
	var names []string
	for _, o := range options {
		if _, ok := byName[o.Name]; ok {
			t.Errorf("--%s is listed twice", o.Name)
		}
		byName[o.Name] = o
		names = append(names, o.Name)
		if o.Usage == "" {
			t.Errorf("--%s has no usage", o.Name)
		}
		if !o.Hidden && !slices.Contains(Sections(), o.Section) {
			t.Errorf("--%s has the section %q, which is not a section of the help", o.Name, o.Section)
		}
		if o.Type != "bool" && o.Type != "string" {
			t.Errorf("--%s has the type %q, want bool or string", o.Name, o.Type)
		}
		if o.Type == "string" && o.Value == "" {
			t.Errorf("--%s takes a value, and names none", o.Name)
		}
	}
	var want []string
	for _, g := range Flags(nopActions()).Flags {
		if g.Name != "bad-help" {
			want = append(want, g.Name)
		}
	}
	if !slices.Equal(names, want) {
		t.Errorf("Options() lists\n%v\nwant\n%v", names, want)
	}
	for _, f := range dump.Flags {
		if o, ok := byName[f.Name]; !ok || !o.Hidden {
			t.Errorf("the option of a dump --%s is not listed as hidden", f.Name)
		}
	}
	for _, test := range []struct {
		name, short, typ, value string
	}{
		{"command", "c", "string", "COMMAND"},
		{"no-align", "A", "bool", ""},
		{"echo-all", "a", "bool", ""},
		{"echo-errors", "b", "bool", ""},
		{"echo-queries", "e", "bool", ""},
		{"field-separator", "F", "string", "STRING"},
		{"dump", "D", "bool", ""},
		{"config", "", "string", "FILE"},
		{"help", "?", "string", "options"},
	} {
		o := byName[test.name]
		if o.Short != test.short || o.Type != test.typ || o.Value != test.value {
			t.Errorf("--%s is -%s %s %q, want -%s %s %q", test.name, o.Short, o.Type, o.Value, test.short, test.typ, test.value)
		}
	}
	if o := byName["set"]; !slices.Equal(o.Aliases, []string{"variable"}) {
		t.Errorf("--set has the aliases %v, want only variable, which the help shows", o.Aliases)
	}
	help := byName["help"]
	if !help.Optional {
		t.Error("the value of --help is not optional")
	}
	var valid []string
	for _, v := range help.Valid {
		valid = append(valid, v.Name)
		if v.Name != "options" && v.Usage == "" {
			t.Errorf("--help=%s has no usage", v.Name)
		}
	}
	if !slices.Equal(valid, []string{"options", "commands", "variables"}) {
		t.Errorf("--help takes %v, want options, commands and variables", valid)
	}
}

// TestFlagsSetSettings checks that an option of the output format gives its
// print settings to the action, with the value of the option where an entry
// takes it.
func TestFlagsSetSettings(t *testing.T) {
	a := nopActions()
	var got []string
	a.Setting = func(section, value string) error {
		got = append(got, section+"."+value)
		return nil
	}
	hooks := make(map[string]func(string) error)
	for _, g := range Flags(a).Flags {
		if f, ok := g.Def.(func(string) error); ok {
			hooks[g.Name] = f
		}
	}
	for _, test := range []struct {
		name, value string
		want        []string
	}{
		{"field-separator", ";", []string{`print.fieldsep=";"`, `print.csv_fieldsep=";"`}},
		{"csv", "", []string{"print.format=csv"}},
		{"pset", "border=2", []string{"print.border=2"}},
		{"quiet", "", []string{"usql.quiet=on"}},
		{"echo-all", "", []string{"usql.echo=all"}},
		{"echo-errors", "", []string{"usql.echo=errors"}},
		{"echo-queries", "", []string{"usql.echo=queries"}},
		{"set", "A=1", []string{"vars.A=1"}},
		{"option", "charts.path=x", []string{".charts.path=x"}},
	} {
		got = nil
		if err := hooks[test.name](test.value); err != nil {
			t.Fatalf("--%s: %v", test.name, err)
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("--%s %s set %q, want %q", test.name, test.value, got, test.want)
		}
	}
}
