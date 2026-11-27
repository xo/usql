package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/xo/ox"
)

// TestHelpTopic checks that --help takes psql's topics: the options with no
// topic, the meta commands, and the variables and settings.
func TestHelpTopic(t *testing.T) {
	for topic, want := range map[string]string{
		"":          "General options:",
		"options":   "General options:",
		"commands":  `\q`,
		"variables": "List of specially treated variables",
	} {
		oc, err := ox.NewContext(options(&Args{})...)
		if err != nil {
			t.Fatalf("making the context: %v", err)
		}
		var buf bytes.Buffer
		oc.Stdout = &buf
		if err := helpTopic(oc, topic); !errors.Is(err, ox.ErrExit) {
			t.Errorf("--help=%s returned %v, want the exit of help", topic, err)
		}
		if !strings.Contains(buf.String(), want) {
			t.Errorf("--help=%s wrote %q, want %q in it", topic, buf.String(), want)
		}
	}
	oc, err := ox.NewContext(options(&Args{})...)
	if err != nil {
		t.Fatalf("making the context: %v", err)
	}
	err = helpTopic(oc, "bogus")
	if !errors.Is(err, ox.ErrInvalidValue) || !IsUsageError(err) {
		t.Errorf("--help=bogus returned %v, want a usage error of an invalid value", err)
	}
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
