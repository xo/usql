package cli

import (
	"bytes"
	"context"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/xo/ox"
	"github.com/xo/usql/cmdline"
	"github.com/xo/usql/env"
	"github.com/xo/usql/metacmd/help"
	"github.com/xo/usql/text"
)

// TestManPage checks that usql __docs man writes the man page usql(1), which
// build.sh packs in each release archive (W34). The page starts with a .TH
// line that names usql and takes its date from SOURCE_DATE_EPOCH. It lists
// each option of the command line that the help shows, and leaves out each
// hidden option.
func TestManPage(t *testing.T) {
	// 1764374400 is 2025-11-29 in UTC
	t.Setenv("SOURCE_DATE_EPOCH", "1764374400")
	page := manPage(t)
	first, _, _ := strings.Cut(page, "\n")
	if want := `.TH "USQL" "1" "2025-11-29" `; !strings.HasPrefix(first, want) {
		t.Fatalf("the page starts with %q, want a line that starts with %q", first, want)
	}
	for _, want := range []string{
		`.SH "NAME"`,
		`.SH "SYNOPSIS"`,
		`.SH "OPTIONS"`,
	} {
		if !strings.Contains(page, "\n"+want+"\n") {
			t.Errorf("the page has no section %s", want)
		}
	}
	if want := "\nusql \\- " + roffEscape(text.Banner) + "\n"; !strings.Contains(page, want) {
		t.Errorf("the page has no line %q", want)
	}
	// the description is its own text, and not the line of the help
	_, desc, _ := strings.Cut(page, `.SH "DESCRIPTION"`)
	desc, _, _ = strings.Cut(desc, ".SH ")
	if n := strings.Count(desc, ".PP"); n != len(manDescription) {
		t.Errorf("the description has %d paragraphs, want %d:\n%s", n, len(manDescription), desc)
	}
	for _, want := range []string{"USQL_DSN", `\econnect`, `usql\-commands(1)`, "usqlrc(5)"} {
		if !strings.Contains(desc, want) {
			t.Errorf("the description does not name %s", want)
		}
	}
	if strings.Contains(desc, "%!") {
		t.Errorf("the description has a fault of its format:\n%s", desc)
	}
	options := cmdline.Options()
	if len(options) == 0 {
		t.Fatal("cmdline.Options returned no option")
	}
	for _, o := range options {
		long := manBold("--" + o.Name)
		switch {
		case o.Hidden && strings.Contains(page, long):
			t.Errorf("the page shows the hidden option --%s", o.Name)
		case o.Hidden:
		case !strings.Contains(page, long):
			t.Errorf("the page does not show --%s", o.Name)
		case o.Short != "" && !strings.Contains(page, manBold("-"+o.Short)):
			t.Errorf("the page does not show -%s, the short name of --%s", o.Short, o.Name)
		}
	}
	if strings.Contains(page, "__docs") {
		t.Error("the page shows the hidden command __docs")
	}
}

// TestManPageKeepsTheDSN checks that the hidden command __docs does not
// change how usql reads a DSN, or a word that is near __docs, as the one
// argument of the command line.
func TestManPageKeepsTheDSN(t *testing.T) {
	for _, arg := range []string{"pg", "postgres://localhost/", "__doc", "docs", "man", "usqlrc", "usql-commands"} {
		oc, err := ox.NewContext(append(options(&arguments{}), ox.Args(arg))...)
		if err != nil {
			t.Fatalf("making the context: %v", err)
		}
		if err := oc.Parse(); err != nil {
			t.Fatalf("%s: parsing: %v", arg, err)
		}
		if oc.Exec != oc.Root || !slices.Equal(oc.Args, []string{arg}) {
			t.Errorf("%s: runs %v with %q, want usql with %q", arg, oc.Exec.Tree(), oc.Args, arg)
		}
	}
}

// TestCommandsPage checks that usql __docs usql-commands writes the man page
// usql-commands(1), which build.sh packs beside usql(1) (W34). The page
// starts with a .TH line that names the page and the version. It has a
// subsection for each section of \?, names each meta command that is not an
// alias, and escapes each backslash.
func TestCommandsPage(t *testing.T) {
	// 1764374400 is 2025-11-29 in UTC
	t.Setenv("SOURCE_DATE_EPOCH", "1764374400")
	page := docsOutput(t, "usql-commands")
	first, _, _ := strings.Cut(page, "\n")
	if want := `.TH "USQL-COMMANDS" "1" "2025-11-29" "usql ` + text.CommandVersion + `"`; first != want {
		t.Fatalf("the page starts with %q, want %q", first, want)
	}
	for _, want := range []string{
		`.SH "NAME"`,
		`.SH "META COMMANDS"`,
		`.SH "VARIABLES"`,
		`.SH "ENVIRONMENT"`,
	} {
		if !strings.Contains(page, "\n"+want+"\n") {
			t.Errorf("the page has no section %s", want)
		}
	}
	sections := help.Sections()
	if len(sections) == 0 {
		t.Fatal("help.Sections returned no section")
	}
	n := 0
	for _, s := range sections {
		if !strings.Contains(page, "\n.SS "+manArg(s.Name)+"\n") {
			t.Errorf("the page has no subsection %s", s.Name)
		}
		for _, c := range s.Commands {
			if c.Hidden {
				continue
			}
			n++
			if want := `\fB\e` + strings.ReplaceAll(c.Name, "-", `\-`) + `\fR`; !strings.Contains(page, "\n.TP\n"+want) {
				t.Errorf("the page does not name the meta command \\%s as %s", c.Name, want)
			}
		}
	}
	if n == 0 {
		t.Fatal("help.Sections has no meta command that is not an alias")
	}
	for _, s := range env.HelpSections() {
		for _, e := range s.Entries {
			if !strings.Contains(page, "\n.TP\n"+manBold(e.Name)+"\n") {
				t.Errorf("the page does not name %s of the section %s", e.Name, s.Name)
			}
		}
	}
	checkEscapes(t, page)
}

// TestRCPage checks that usql __docs usqlrc writes the man page usqlrc(5),
// which build.sh packs beside usql(1) (W34). The page starts with a .TH line
// that names the page and the version. It has a subsection for each section
// of config.yaml, gives the default of each setting that has one, and escapes
// each backslash.
func TestRCPage(t *testing.T) {
	// 1764374400 is 2025-11-29 in UTC
	t.Setenv("SOURCE_DATE_EPOCH", "1764374400")
	page := docsOutput(t, "usqlrc")
	first, _, _ := strings.Cut(page, "\n")
	if want := `.TH "USQLRC" "5" "2025-11-29" "usql ` + text.CommandVersion + `"`; first != want {
		t.Fatalf("the page starts with %q, want %q", first, want)
	}
	for _, want := range []string{
		`.SH "NAME"`,
		`.SH "CONFIG.YAML"`,
		`.SH "SECTIONS"`,
		`.SH "INIT.SQL"`,
		`.SH ".USQLPASS"`,
		`.SH "FILES"`,
	} {
		if !strings.Contains(page, "\n"+want+"\n") {
			t.Errorf("the page has no section %s", want)
		}
	}
	for _, s := range env.Sections {
		if !strings.Contains(page, "\n.SS "+manArg(s)+"\n") {
			t.Errorf("the page has no subsection for the section %s of config.yaml", s)
		}
	}
	defaults := env.DocDefaults()
	if len(defaults) == 0 {
		t.Fatal("env.DocDefaults returned no default")
	}
	for full, def := range defaults {
		_, name, _ := strings.Cut(full, ".")
		want := manBold(name) + "\n"
		if !strings.Contains(page, want) {
			t.Errorf("the page does not name %s", full)
		}
		want = "\nDefault: " + manText(def) + "\n"
		if !strings.Contains(page, want) {
			t.Errorf("the page does not give the default of %s as %q", full, want)
		}
	}
	checkEscapes(t, page)
}

// TestRoffEscape checks that a meta command, such as \dt, prints as it is
// written. Unescaped, \d is a roff request that moves the text down.
func TestRoffEscape(t *testing.T) {
	for _, test := range []struct {
		s, want string
	}{
		{`\dt`, `\edt`},
		{`\dt+ --all`, `\edt+ \-\-all`},
		{".x\n'y", "\\&.x\n\\&'y"},
	} {
		if got := roffEscape(test.s); got != test.want {
			t.Errorf("roffEscape(%q) = %q, want %q", test.s, got, test.want)
		}
	}
}

// escapeRE matches a backslash of roff that the pages do not write: each
// backslash of the text is \e, and the pages write only the escapes \e, \f,
// \-, \& and \(.
var escapeRE = regexp.MustCompile(`\\[^ef\-&(]`)

// checkEscapes checks that each backslash of page starts an escape that the
// pages write, so that no backslash of the text reaches roff as it is.
func checkEscapes(t *testing.T, page string) {
	t.Helper()
	for line := range strings.SplitSeq(page, "\n") {
		if m := escapeRE.FindString(line); m != "" {
			t.Errorf("the page has the escape %q, which the pages do not write, in the line %q", m, line)
		}
	}
}

// docsOutput returns what usql __docs writes with the sub command sub.
func docsOutput(t *testing.T, sub string) string {
	t.Helper()
	oc, err := ox.NewContext(append(options(&arguments{}), ox.Args("__docs", sub))...)
	if err != nil {
		t.Fatalf("making the context: %v", err)
	}
	var buf bytes.Buffer
	oc.Stdout = &buf
	if err := oc.Parse(); err != nil {
		t.Fatalf("parsing: %v", err)
	}
	if err := oc.Run(context.Background()); err != nil {
		t.Fatalf("running: %v", err)
	}
	if buf.Len() == 0 {
		t.Fatalf("usql __docs %s wrote nothing", sub)
	}
	return buf.String()
}

// manPage returns what usql __docs man writes.
func manPage(t *testing.T) string {
	t.Helper()
	return docsOutput(t, "man")
}

// manText returns the text as the pages write it, with each backslash as \e
// and each hyphen as \-.
func manText(s string) string {
	return strings.NewReplacer(`\`, `\e`, `-`, `\-`).Replace(s)
}

// manArg returns the text as the pages write the argument of a request, in
// double quotes.
func manArg(s string) string {
	return `"` + strings.ReplaceAll(s, `\`, `\e`) + `"`
}

// manBold returns a name of an option as the man page writes it, in bold and
// with each hyphen escaped.
func manBold(name string) string {
	return `\fB` + strings.ReplaceAll(name, "-", `\-`) + `\fR`
}
