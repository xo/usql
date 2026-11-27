package env

import (
	"errors"
	"slices"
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
