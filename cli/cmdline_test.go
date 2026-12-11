package cli

import (
	"bytes"
	"errors"
	"slices"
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
	if !errors.Is(err, ox.ErrInvalidValue) || !isUsageError(err) {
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
	oc, err := ox.NewContext(append(options(&arguments{}), ox.Args(arg))...)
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

// TestOptionsFillArgs checks that the options of the command line fill arguments:
// the commands and files in order, the settings as SECTION.NAME=VALUE in
// order, the options of a dump, and the variables that an option binds.
func TestOptionsFillArgs(t *testing.T) {
	args := &arguments{}
	oc, err := ox.NewContext(append(options(args), ox.Args(
		"-c", "select 1", "-f", "a.sql", "-l",
		"-A", "-F", ";", "-P", "border=2", "-q", "-E",
		"-v", "A=1", "-U", "pager=less", "-N", "pg=postgres://", "-O", "charts.path=x",
		"-X", "-1", "-w", "-o", "out.txt", "--config", "c.yaml", "-d", "pg",
		"--dump", "--schema-only", "--table", "t%",
	))...)
	if err != nil {
		t.Fatalf("making the context: %v", err)
	}
	if err := oc.Parse(); err != nil {
		t.Fatalf("parsing: %v", err)
	}
	wantCmds := []commandOrFile{{true, "select 1"}, {false, "a.sql"}, {true, `\l`}}
	if !slices.Equal(args.CommandOrFiles, wantCmds) {
		t.Errorf("CommandOrFiles = %v, want %v", args.CommandOrFiles, wantCmds)
	}
	wantOpts := []string{
		"print.format=unaligned", `print.fieldsep=";"`, `print.csv_fieldsep=";"`, "print.border=2",
		"usql.quiet=on", "usql.echo_hidden=on", "vars.A=1", "usql.pager=less",
		"connections.pg=postgres://", "charts.path=x",
	}
	if !slices.Equal(args.Options, wantOpts) {
		t.Errorf("Options = %q, want %q", args.Options, wantOpts)
	}
	if !args.NoInit || !args.SingleTransaction || !args.NoPassword || args.ForcePassword ||
		args.Out != "out.txt" || args.ConfigFile != "c.yaml" || args.DSN != "pg" {
		t.Errorf("the bound variables are wrong: %+v", args)
	}
	if !args.Dump || !args.DumpOptionSet || !args.DumpOptions.SchemaOnly || !slices.Equal(args.DumpOptions.Tables, []string{"t%"}) {
		t.Errorf("the options of the dump are wrong: %v %v %+v", args.Dump, args.DumpOptionSet, args.DumpOptions)
	}
}
