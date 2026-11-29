package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xo/dbmeta"
	"github.com/xo/dburl"
	"github.com/xo/usql/dump"
	"github.com/xo/usql/internal"
)

// TestDocNumbers holds W19. Each number below is one that a document states
// and that gen.go cannot write, so the test counts the real thing and
// compares. A pattern holds the unit of the number, so that a sentence that
// changes what it counts no longer matches, and the test fails.
func TestDocNumbers(t *testing.T) {
	t.Parallel()
	t.Run("drivers in one process", func(t *testing.T) {
		n := docNumber(t, "CONTRIBUTING.md", `usql links more than (\d+) drivers into one process`)
		count := len(linkedByDefault())
		// "more than N" holds a round number. It must stay below the count,
		// and within 10 of it, so that it does not drift far.
		if n >= count || count-n > 10 {
			t.Errorf("CONTRIBUTING.md says usql links more than %d drivers. The build with"+
				" no tags links %d. Write the largest multiple of 10 below %d.", n, count, count)
		}
	})
	t.Run("variables of the dbrun tests", func(t *testing.T) {
		const sentence = `They read (\d+) variables:`
		n := docNumber(t, "CONTRIBUTING.md", sentence)
		vars := dbrunVariables(t)
		if n != len(vars) {
			t.Errorf("CONTRIBUTING.md says the dbrun tests read %d variables. They read %d: %v", n, len(vars), vars)
		}
		if got := docList(t, "CONTRIBUTING.md", sentence); !slices.Equal(got, vars) {
			t.Errorf("CONTRIBUTING.md lists the variables %v. The tests read %v", got, vars)
		}
	})
	t.Run("dbrun tests", func(t *testing.T) {
		const sentence = "There are (\\d+) tests that connect to the database of `USQL_TEST_URL`:"
		n := docNumber(t, "CONTRIBUTING.md", sentence)
		tests := dbrunTests(t)
		if n != len(tests) {
			t.Errorf("CONTRIBUTING.md says %d tests connect to the database. %d do: %v", n, len(tests), tests)
		}
		if got := docList(t, "CONTRIBUTING.md", sentence); !slices.Equal(got, tests) {
			t.Errorf("CONTRIBUTING.md lists the tests %v. The tests that call openServer are %v", got, tests)
		}
	})
	t.Run("agent skills", func(t *testing.T) {
		n := docNumber(t, "CONTRIBUTING.md", `The repository carries (\d+) agent skills\.`)
		var lock struct {
			Skills map[string]json.RawMessage `json:"skills"`
		}
		if err := json.Unmarshal([]byte(readFile(t, "skills-lock.json")), &lock); err != nil {
			t.Fatalf("reading skills-lock.json: %v", err)
		}
		if n != len(lock.Skills) {
			t.Errorf("CONTRIBUTING.md says the repository carries %d agent skills. skills-lock.json names %d",
				n, len(lock.Skills))
		}
	})
	t.Run("pre-flight questions", func(t *testing.T) {
		n := docNumber(t, filepath.Join("docs", "DRIVER.md"), `Answer (\d+) questions before you add the driver\.`)
		step := docSection(t, filepath.Join("docs", "DRIVER.md"), "## Step 1.")
		count := len(regexp.MustCompile(`(?m)^### .+\?$`).FindAllString(step, -1))
		if n != count {
			t.Errorf("docs/DRIVER.md says to answer %d questions. Step 1 asks %d", n, count)
		}
	})
	t.Run("arguments of RegisterFileType", func(t *testing.T) {
		n := docNumber(t, filepath.Join("docs", "DRIVER.md"),
			`RegisterFileType\("duckdb", isDuckdbHeader, .*\n\nThe (\d+) arguments are the driver name,`)
		if count := reflect.TypeOf(dburl.RegisterFileType).NumIn(); n != count {
			t.Errorf("docs/DRIVER.md says RegisterFileType takes %d arguments. It takes %d", n, count)
		}
	})
	t.Run("drivers of W28", func(t *testing.T) {
		n := docNumber(t, filepath.Join("docs", "DRIVER.md"),
			`W28 holds the (\d+) drivers whose statement handling waits for dbmeta\.`)
		m := regexp.MustCompile(`(?m)^## W28\. Statement handling for (.+)$`).
			FindStringSubmatch(readFile(t, filepath.Join("docs", "BACKLOG.md")))
		if m == nil {
			t.Fatal("docs/BACKLOG.md has no heading for W28 that names its drivers")
		}
		if names := splitList(m[1]); n != len(names) {
			t.Errorf("docs/DRIVER.md says W28 holds %d drivers. Its heading names %d: %v", n, len(names), names)
		}
	})
	t.Run("lines of the package comment", func(t *testing.T) {
		n := docNumber(t, filepath.Join("docs", "DRIVER.md"), "`gen.go` reads (\\d+) other lines of the package comment\\.")
		// the See: line is the one that the other lines are other than
		var lines []string
		for _, m := range regexp.MustCompile("regexp\\.MustCompile\\(`\\(\\?m\\)\\^([A-Z][a-z]+):").
			FindAllStringSubmatch(readFile(t, "gen.go"), -1) {
			if m[1] != "See" {
				lines = append(lines, m[1])
			}
		}
		if n != len(lines) {
			t.Errorf("docs/DRIVER.md says gen.go reads %d other lines of the package comment. It reads %d: %v",
				n, len(lines), lines)
		}
	})
	t.Run("tries of a dump", func(t *testing.T) {
		const sentence = `starts again in a new transaction, at most (\d+) times`
		for _, name := range []string{"README.md", filepath.Join("docs", "RELEASE.md")} {
			if n := docNumber(t, name, sentence); n != len(dump.Waits) {
				t.Errorf("%s says a dump starts again at most %d times. dump.Waits holds %d pauses",
					name, n, len(dump.Waits))
			}
		}
	})
	t.Run("short form of a driver", func(t *testing.T) {
		n := docNumber(t, "README.md", `All database drivers have a short form of (\d+) characters`)
		for _, name := range slices.Sorted(maps.Keys(linkedByDefault())) {
			if alias := dburl.ShortAlias(name); len(alias) != n {
				t.Errorf("README.md says every driver has a short form of %d characters."+
					" The short form of %s is %q", n, name, alias)
			}
		}
	})
	t.Run("aliases inside each other", func(t *testing.T) {
		n := docNumber(t, filepath.Join("docs", "RELEASE.md"), `cannot run more than (\d+) aliases inside each other`)
		if depth := intConst(t, filepath.Join("handler", "handler.go"), "maxAliasDepth"); n != depth {
			t.Errorf("docs/RELEASE.md says at most %d aliases run inside each other."+
				" handler.maxAliasDepth is %d", n, depth)
		}
	})
	t.Run("time of a password command", func(t *testing.T) {
		n := docNumber(t, "README.md", `When the command runs for more than (\d+) seconds,`)
		if seconds := intConst(t, filepath.Join("handler", "handler.go"), "passwordSeconds"); n != seconds {
			t.Errorf("README.md says a password command runs for at most %d seconds."+
				" handler.passwordSeconds is %d", n, seconds)
		}
	})
	t.Run("dialects with types", func(t *testing.T) {
		name := filepath.Join("docs", "RELEASE.md")
		n := docNumber(t, name, `dbmeta records the types of (\d+) dialects\.`)
		var with, without []string
		for _, d := range dbmeta.Dialects() {
			if info, ok := d.Info(); ok && info.ColumnAlign != nil {
				with = append(with, string(d))
			} else {
				without = append(without, string(d))
			}
		}
		slices.Sort(without)
		if n != len(with) {
			t.Errorf("%s says dbmeta records the types of %d dialects. It records them for %d", name, n, len(with))
		}
		m := regexp.MustCompile(`as before\. ([^.]+) record no types yet\.`).FindStringSubmatch(flatten(readFile(t, name)))
		if m == nil {
			t.Fatalf("%s does not name the dialects that record no types", name)
		}
		var got []string
		for _, s := range splitList(m[1]) {
			got = append(got, strings.ToLower(s))
		}
		slices.Sort(got)
		if !slices.Equal(got, without) {
			t.Errorf("%s says %v record no types. dbmeta records none for %v", name, got, without)
		}
	})
}

// docNumber returns the number in the one sentence of a document that pattern
// matches. A space in pattern matches any run of white space, because a
// document wraps its sentences. It fails when the pattern matches no sentence
// or more than one, because a pattern that matches nothing guards nothing.
func docNumber(t *testing.T, name, pattern string) int {
	t.Helper()
	all := docPattern(pattern).FindAllStringSubmatch(readFile(t, name), -1)
	if len(all) != 1 {
		t.Fatalf("%s: expected 1 sentence that matches %q, found %d", name, pattern, len(all))
	}
	n, err := strconv.Atoi(all[0][1])
	if err != nil {
		t.Fatalf("%s: %q holds %q, which is not a number", name, pattern, all[0][1])
	}
	return n
}

// docList returns the name in backticks at the start of each item of the list
// that follows the sentence that pattern matches, in sorted order.
func docList(t *testing.T, name, pattern string) []string {
	t.Helper()
	text := readFile(t, name)
	loc := docPattern(pattern).FindStringIndex(text)
	if loc == nil {
		t.Fatalf("%s: no sentence matches %q", name, pattern)
	}
	item := regexp.MustCompile("^- `([^`]+)`")
	var names []string
	for line := range strings.Lines(strings.TrimLeft(text[loc[1]:], "\n")) {
		switch m := item.FindStringSubmatch(line); {
		case m != nil:
			names = append(names, m[1])
		case strings.HasPrefix(line, "  "):
			// the continuation of an item
		default:
			slices.Sort(names)
			return names
		}
	}
	slices.Sort(names)
	return names
}

// docPattern compiles pattern with each space turned into a match for any run
// of white space.
func docPattern(pattern string) *regexp.Regexp {
	return regexp.MustCompile(strings.ReplaceAll(pattern, " ", `\s+`))
}

// docSection returns the section of a document that starts with the heading
// head, up to the next heading of the same level.
func docSection(t *testing.T, name, head string) string {
	t.Helper()
	text := readFile(t, name)
	_, after, ok := strings.Cut(text, "\n"+head)
	if !ok {
		t.Fatalf("%s has no heading %q", name, head)
	}
	level, _, _ := strings.Cut(head, " ")
	section, _, _ := strings.Cut(after, "\n"+level+" ")
	return section
}

// flatten turns each run of white space in s into one space.
func flatten(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// splitList splits a list in prose, such as "a, b and c", into its items.
func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ", ") {
		out = append(out, strings.Split(part, " and ")...)
	}
	return out
}

// linkedByDefault returns the scheme name of each driver that the build with
// no tags links. That is every known driver except the tag-only and the
// opt-in drivers, which only their own tag links.
func linkedByDefault() map[string]bool {
	names := make(map[string]bool)
	tagOnly, optIn := internal.TagOnlyDrivers(), internal.OptInDrivers()
	for tag, name := range internal.KnownBuildTags() {
		_, isTagOnly := tagOnly[tag]
		_, isOptIn := optIn[tag]
		if !isTagOnly && !isOptIn {
			names[name] = true
		}
	}
	return names
}

// dbrunTests returns the name of each test in drivers that calls openServer,
// which connects to the database of USQL_TEST_URL, in sorted order. A test
// that calls a function that calls openServer, such as openExamples, counts.
func dbrunTests(t *testing.T) []string {
	t.Helper()
	// calls holds the functions that each function of the package calls
	calls := make(map[string]map[string]bool)
	for _, f := range parseTestFiles(t, "drivers") {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil {
				continue
			}
			called := make(map[string]bool)
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if id, ok := call.Fun.(*ast.Ident); ok {
						called[id.Name] = true
					}
				}
				return true
			})
			calls[fn.Name.Name] = called
		}
	}
	reaches := map[string]bool{"openServer": true}
	for grew := true; grew; {
		grew = false
		for name, called := range calls {
			if reaches[name] {
				continue
			}
			for callee := range called {
				if reaches[callee] {
					reaches[name], grew = true, true
					break
				}
			}
		}
	}
	var names []string
	for name := range reaches {
		if strings.HasPrefix(name, "Test") {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		t.Fatal("no test in drivers calls openServer")
	}
	slices.Sort(names)
	return names
}

// dbrunVariables returns each USQL_TEST_ variable that the tests in drivers
// name, in sorted order.
func dbrunVariables(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("drivers", "*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`"(USQL_TEST_[A-Z_]+)"`)
	vars := make(map[string]bool)
	for _, file := range files {
		for _, m := range re.FindAllStringSubmatch(readFile(t, file), -1) {
			vars[m[1]] = true
		}
	}
	if len(vars) == 0 {
		t.Fatal("no test in drivers names a USQL_TEST_ variable")
	}
	return slices.Sorted(maps.Keys(vars))
}

// parseTestFiles parses the test files of the directory dir.
func parseTestFiles(t *testing.T, dir string) []*ast.File {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var out []*ast.File
	for _, file := range files {
		f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parsing %s: %v", file, err)
		}
		out = append(out, f)
	}
	return out
}

// intConst returns the value of the integer constant name in a Go file. The
// constant can be unexported, which is why the test reads the source.
func intConst(t *testing.T, file, name string) int {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parsing %s: %v", file, err)
	}
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			vs := spec.(*ast.ValueSpec)
			for i, id := range vs.Names {
				if id.Name != name || i >= len(vs.Values) {
					continue
				}
				lit, ok := vs.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.INT {
					t.Fatalf("%s: %s is not an integer literal", file, name)
				}
				n, err := strconv.Atoi(lit.Value)
				if err != nil {
					t.Fatalf("%s: %s: %v", file, name, err)
				}
				return n
			}
		}
	}
	t.Fatalf("%s has no constant %s", file, name)
	return 0
}
