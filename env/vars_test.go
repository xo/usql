package env

import (
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xo/usql/text"
)

// TestSetConnAllowsHyphen verifies that config-friendly connection names preserve existing profiles.
func TestSetConnAllowsHyphen(t *testing.T) {
	// variables is an isolated connection registry for the compatibility check.
	variables := NewVars()
	// A hyphenated profile name must be accepted without changing ordinary variable rules.
	if err := variables.SetConn("team-service-dev", "dm://example"); err != nil {
		t.Fatalf("SetConn() unexpected error: %v", err)
	}
	// The original profile name must remain available for command-line lookup.
	if _, ok := variables.GetConn("team-service-dev"); !ok {
		t.Fatal("GetConn() = false, want true")
	}
}

// TestSetRefusesSetting checks that \set and \unset refuse a setting of usql,
// by its own name and by the upper case name that psql gives its variable,
// and point to \uset. A name in mixed case is a variable.
func TestSetRefusesSetting(t *testing.T) {
	v := NewDefaultVars()
	for _, test := range []struct {
		name string
		want string
	}{
		{"pager", `pager is a setting of usql, so it is not a variable: use \uset pager`},
		{"ON_ERROR_STOP", `ON_ERROR_STOP is a setting of usql, so it is not a variable: use \uset on_error_stop`},
		{"QUIET", `QUIET is a setting of usql, so it is not a variable: use \uset quiet`},
		{"PROMPT1", `PROMPT1 is a setting of usql, so it is not a variable: use \uset prompt1`},
	} {
		if err := v.Set(test.name, "on"); err == nil || err.Error() != test.want {
			t.Errorf("Set(%q) = %v, want %q", test.name, err, test.want)
		}
		if err := v.Unset(test.name); err == nil || err.Error() != test.want {
			t.Errorf("Unset(%q) = %v, want %q", test.name, err, test.want)
		}
		if _, ok := v.Get(test.name); ok {
			t.Errorf("Get(%q) found a variable", test.name)
		}
	}
	for _, name := range []string{"On_Error_Stop", "MY_VAR"} {
		if err := v.Set(name, "on"); err != nil {
			t.Errorf("Set(%q) = %v, want no error", name, err)
		}
	}
}

// TestFormats checks that \pset format takes each format, and that the error
// for a format that does not exist names each of them.
func TestFormats(t *testing.T) {
	v := NewDefaultVars()
	msg := text.ErrInvalidFormatType.Error()
	for _, format := range formats {
		if _, err := v.SetPrint("format", format); err != nil {
			t.Errorf("SetPrint(format, %q) = %v", format, err)
		}
		if !slices.Contains(strings.Split(strings.TrimPrefix(msg, `\pset: allowed formats are `), ", "), format) {
			t.Errorf("%q does not name the format %s", msg, format)
		}
	}
	if _, err := v.SetPrint("format", "bogus"); !errors.Is(err, text.ErrInvalidFormatType) {
		t.Errorf("SetPrint(format, bogus) = %v, want %v", err, text.ErrInvalidFormatType)
	}
}

// TestEchoSetting checks that the setting echo takes the values of psql's
// ECHO in any case, and refuses any other value. psql's ECHO is the setting,
// not a variable.
func TestEchoSetting(t *testing.T) {
	v := NewDefaultVars()
	if got, _ := v.Setting("echo"); got != "none" {
		t.Errorf("echo = %q, want none", got)
	}
	for _, value := range []string{"all", "ERRORS", "Queries", "none"} {
		if err := v.SetSetting("echo", value); err != nil {
			t.Errorf("SetSetting(echo, %q) = %v", value, err)
		}
		if got, _ := v.Setting("echo"); got != strings.ToLower(value) {
			t.Errorf("SetSetting(echo, %q) set %q", value, got)
		}
	}
	for _, value := range []string{"", "on", "hidden"} {
		if err := v.SetSetting("echo", value); err == nil {
			t.Errorf("SetSetting(echo, %q) = nil, want an error", value)
		}
	}
	if err := v.Set("ECHO", "all"); err == nil {
		t.Error("Set(ECHO) = nil, want the error that ECHO is a setting")
	}
}

// TestStartVars checks the variables that usql sets when it starts, as psql
// sets them: its version, and the last error, which is none yet.
func TestStartVars(t *testing.T) {
	v := NewDefaultVars()
	for name, want := range map[string]string{
		"VERSION_NAME":        text.CommandVersion,
		"VERSION_NUM":         strconv.Itoa(versionNum(text.CommandVersion)),
		"LAST_ERROR_MESSAGE":  "",
		"LAST_ERROR_SQLSTATE": "00000",
	} {
		if got, ok := v.Get(name); !ok || got != want {
			t.Errorf("%s = %q (set %t), want %q", name, got, ok, want)
		}
	}
	if got, _ := v.Get("VERSION"); !strings.HasPrefix(got, text.CommandName+" "+text.CommandVersion+" on ") {
		t.Errorf("VERSION = %q, want the name and the version of usql first", got)
	}
	for _, test := range []struct {
		version string
		want    int
	}{
		{"0.21.3", 2103},
		{"v1.2.3", 10203},
		{"0.0.0-dev", 0},
		{"0.22.0-rc.1", 2200},
		// the pseudo-version that go build writes from git
		{"0.20.1-0.20261206010203-0123456789ab+dirty", 2001},
		{"18.1", 180100},
		{"2", 20000},
	} {
		if got := versionNum(test.version); got != test.want {
			t.Errorf("versionNum(%q) = %d, want %d", test.version, got, test.want)
		}
	}
}

// TestDocDefaults checks that DocDefaults gives a default for each setting
// that the help lists in the sections usql, print, charts, history and
// editor, and for no other name. It also checks that each field of machine reaches the setting
// that machine.settings names it for, so that usqlrc(5) says where the right
// default comes from.
func TestDocDefaults(t *testing.T) {
	defaults := DocDefaults()
	listed := make(map[string]bool)
	for _, s := range HelpSections() {
		switch s.Name {
		case SectionUsql, SectionPrint, SectionCharts, SectionHistory, SectionEditor:
		default:
			continue
		}
		for _, e := range s.Entries {
			full := s.Name + "." + e.Name
			listed[full] = true
			if _, ok := defaults[full]; !ok {
				t.Errorf("DocDefaults has no default for %s", full)
			}
		}
	}
	for full := range defaults {
		if !listed[full] {
			t.Errorf("DocDefaults has %s, which the help does not list", full)
		}
	}
	// each field gets a value of its own
	m := machine{
		pager:        "m-pager",
		editor:       "m-editor",
		sslmode:      "m-sslmode",
		termGraphics: "m-term-graphics",
		locale:       "m-locale",
		printPager:   "m-print-pager",
	}
	settings := m.settings()
	if n := reflect.TypeFor[machine]().NumField(); len(settings) != n {
		t.Errorf("machine.settings names %d settings, want one for each of the %d fields of machine", len(settings), n)
	}
	v := newDefaultVars(m)
	for full, want := range settings {
		section, name, _ := strings.Cut(full, ".")
		var got string
		switch section {
		case SectionUsql:
			got = v.uset[name]
		case SectionPrint:
			got = v.prnt[name]
		}
		if got != want {
			t.Errorf("%s = %q, want %q", full, got, want)
		}
	}
}
