package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/xo/ox"
)

// TestHelpTopic checks that --help takes psql's topics: the options with no
// topic, the meta commands, and the variables and settings. A topic that is
// not one of them is a usage error, as in psql.
func TestHelpTopic(t *testing.T) {
	for arg, want := range map[string]string{
		"-?":               "General options:",
		"--help":           "General options:",
		"--help=options":   "General options:",
		"--help=commands":  `\q`,
		"--help=variables": "List of specially treated variables",
	} {
		buf, err := parseHelp(t, arg)
		if !errors.Is(err, ox.ErrExit) {
			t.Errorf("%s returned %v, want the exit of help", arg, err)
		}
		if !strings.Contains(buf, want) {
			t.Errorf("%s wrote %q, want %q in it", arg, buf, want)
		}
	}
	buf, err := parseHelp(t, "--help=bogus")
	if !errors.Is(err, ox.ErrInvalidValue) || !IsUsageError(err) {
		t.Errorf("--help=bogus returned %v, want a usage error of an invalid value", err)
	}
	if buf != "" {
		t.Errorf("--help=bogus wrote %q, want nothing", buf)
	}
}

// parseHelp parses the command line arg, and returns what it wrote and the
// error of the parse.
func parseHelp(t *testing.T, arg string) (string, error) {
	t.Helper()
	oc, err := ox.NewContext(append(options(&Args{}), ox.Args(arg))...)
	if err != nil {
		t.Fatalf("making the context: %v", err)
	}
	var buf bytes.Buffer
	oc.Stdout = &buf
	err = oc.Parse()
	return buf.String(), err
}

// TestHelpListsTopics checks that the help writes the topics of --help as
// psql writes them, each on a line of its own.
func TestHelpListsTopics(t *testing.T) {
	help := usage()
	for _, want := range []string{
		"-?, --help[=options]",
		"    --help=commands ",
		"    --help=variables ",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("the help has no %q:\n%s", want, help)
		}
	}
}
