package main

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/xo/ox"
	"github.com/xo/usql/cmdline"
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
	for _, arg := range []string{"pg", "postgres://localhost/", "__doc", "docs"} {
		oc, err := ox.NewContext(append(options(&Args{}), ox.Args(arg))...)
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

// manPage returns what usql __docs man writes.
func manPage(t *testing.T) string {
	t.Helper()
	oc, err := ox.NewContext(append(options(&Args{}), ox.Args("__docs", "man"))...)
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
		t.Fatal("usql __docs man wrote nothing")
	}
	return buf.String()
}

// manBold returns a name of an option as the man page writes it, in bold and
// with each hyphen escaped.
func manBold(name string) string {
	return `\fB` + strings.ReplaceAll(name, "-", `\-`) + `\fR`
}
