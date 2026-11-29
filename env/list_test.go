package env

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/xo/usql/text"
)

// TestHelpSections checks that the help lists each section of the
// configuration once, and that each section that has fixed names lists the
// names that usql takes, no more and no less.
func TestHelpSections(t *testing.T) {
	v := NewDefaultVars()
	sections := HelpSections()
	var got []string
	for _, s := range sections {
		got = append(got, s.Name)
		if s.Title == "" || len(s.Usage) == 0 {
			t.Errorf("section %s has no title or no usage", s.Name)
		}
		for _, e := range s.Entries {
			if e.Name == "" || e.Desc == "" {
				t.Errorf("section %s has an entry with no name or no description: %+v", s.Name, e)
			}
		}
	}
	if !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(Sections))) {
		t.Errorf("HelpSections() has the sections %v, want %v", got, Sections)
	}
	for _, test := range []struct {
		section string
		names   map[string]string
	}{
		{SectionUsql, v.uset},
		{SectionPrint, v.prnt},
		{SectionCharts, v.charts},
	} {
		want := slices.Sorted(maps.Keys(test.names))
		i := slices.IndexFunc(sections, func(s Section) bool { return s.Name == test.section })
		var names []string
		for _, e := range sections[i].Entries {
			names = append(names, e.Name)
		}
		if got := slices.Sorted(slices.Values(names)); !slices.Equal(got, want) {
			t.Errorf("the help of section %s lists\n%v\nwant\n%v", test.section, got, want)
		}
	}
}

// TestHelpEnviron checks that the help lists each variable of the
// environment whose name starts with the name of usql, which the code of
// usql reads.
func TestHelpEnviron(t *testing.T) {
	listed := make(map[string]bool)
	for _, e := range HelpEnviron() {
		for name := range strings.SplitSeq(e.Name, ", ") {
			listed[name] = true
		}
	}
	prefix := text.CommandUpper()
	// text.CommandUpper() + "_NAME", or the table of ApplyEnviron
	readRE := regexp.MustCompile(`CommandUpper\(\)\s*\+\s*"(_?[A-Z_]*)"|\{"([A-Z_]+)", "[a-z_]+"\}`)
	var files []string
	for _, pattern := range []string{"../*.go", "*.go"} {
		m, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	found := 0
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") || filepath.Base(file) == "list.go" || filepath.Base(file) == "gen.go" {
			continue
		}
		buf, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range readRE.FindAllStringSubmatch(string(buf), -1) {
			name := prefix + m[1]
			if m[2] != "" {
				name = prefix + "_" + m[2]
			}
			// the error of a variable of ApplyEnviron names it as "_"
			if name == prefix+"_" {
				continue
			}
			found++
			if !listed[name] {
				t.Errorf("%s reads %s, which the help does not list", file, name)
			}
		}
	}
	if found == 0 {
		t.Fatal("found no variable of the environment that usql reads")
	}
}

// TestListingUsesHelp checks that the help of the variables writes each
// section and each entry that HelpSections and HelpEnviron return.
func TestListingUsesHelp(t *testing.T) {
	var b strings.Builder
	if err := Listing(&b); err != nil {
		t.Fatal(err)
	}
	listing := b.String()
	for _, s := range HelpSections() {
		if !strings.Contains(listing, s.Title+" (section "+s.Name+"):") {
			t.Errorf("the listing has no section %s", s.Name)
		}
		for _, e := range s.Entries {
			if !strings.Contains(listing, "  "+e.Name+"\n    "+e.Desc+"\n") {
				t.Errorf("the listing has no entry %s of section %s", e.Name, s.Name)
			}
		}
	}
	for _, e := range HelpEnviron()[1:] {
		if !strings.Contains(listing, "  "+e.Name+"\n    "+e.Desc) {
			t.Errorf("the listing has no variable %s", e.Name)
		}
	}
}
