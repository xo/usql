//go:build ignore

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/mattn/go-runewidth"
	"github.com/xo/dburl"
	"github.com/xo/usql/internal/readme"
)

func main() {
	licenseStart := flag.Int("license-start", 2015, "license start year")
	licenseAuthor := flag.String("license-author", "Kenneth Shaw", "license author")
	examples := flag.Bool("examples", false, "also run the examples of the README, which needs a server of dbrun")
	examplesDB := flag.String("examples-db", "sqlserver-2025", "the dbrun selector of the database for the examples")
	examplesDbmeta := flag.String("examples-dbmeta", "../dbmeta", "a checkout of dbmeta, whose test directory runs dbrun")
	examplesOut := flag.String("examples-out", "", "write each example to NAME.txt in this directory, and leave the README as it is")
	flag.Parse()
	if err := run(*licenseStart, *licenseAuthor); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if *examples {
		wd, err := os.Getwd()
		if err == nil {
			err = readme.Generate(context.Background(), readme.Options{
				Dir:    wd,
				DB:     *examplesDB,
				Dbmeta: *examplesDbmeta,
				Out:    *examplesOut,
			})
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	}
}

func run(licenseStart int, licenseAuthor string) error {
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := loadDrivers(filepath.Join(wd, "drivers")); err != nil {
		return err
	}
	if err := loadPlainDrivers(); err != nil {
		return err
	}
	if err := markOptInDrivers(); err != nil {
		return err
	}
	if err := loadModels(); err != nil {
		return err
	}
	if err := loadCommands(filepath.Join(wd, "metacmd", "cmds.go")); err != nil {
		return err
	}
	if err := writeInternal(filepath.Join(wd, "internal")); err != nil {
		return err
	}
	if err := writeGrammarsTest(filepath.Join(wd, "highlight", "grammars_test.go")); err != nil {
		return err
	}
	if err := writeReadme(wd, true); err != nil {
		return err
	}
	if err := writeLicenseFiles(licenseStart, licenseAuthor); err != nil {
		return err
	}
	if err := writeCommands(filepath.Join(wd, "metacmd", "descs.go")); err != nil {
		return err
	}
	if err := writeHelp(filepath.Join(wd, "metacmd", "help", "commands.go")); err != nil {
		return err
	}
	return nil
}

// loadDrivers loads the description of each driver that has a package under
// drivers.
func loadDrivers(wd string) error {
	skipDirs := []string{"completer", "metadata"}
	err := fs.WalkDir(os.DirFS(wd), ".", func(n string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir():
			return nil
		}
		m := dirRE.FindAllStringSubmatch(n, -1)
		if m == nil || m[0][1] != m[0][2] || slices.Contains(skipDirs, m[0][1]) {
			return nil
		}
		tag := m[0][1]
		// dburl has no scheme for a driver that exists only under its tag
		if _, ok := tagOnlyDrivers[tag]; ok {
			tagOnlyFound = append(tagOnlyFound, tag)
			return nil
		}
		driver, err := parseDriverInfo(tag, filepath.Join(wd, n))
		if err != nil {
			return err
		}
		allDrivers[tag] = driver
		return nil
	})
	return err
}

// loadPlainDrivers loads the description of each driver in plainDrivers.
func loadPlainDrivers() error {
	for _, p := range plainDrivers {
		if _, ok := allDrivers[p.Tag]; ok {
			return fmt.Errorf("driver %s has a package under drivers and an entry in plainDrivers", p.Tag)
		}
		scheme, ok := schemeFor(p.Tag)
		switch {
		case !ok:
			return fmt.Errorf("plain driver %q has no dburl scheme", p.Tag)
		case scheme.GoPackage == "":
			return fmt.Errorf("plain driver %q has a dburl scheme with no Go package", p.Tag)
		}
		allDrivers[p.Tag] = DriverInfo{
			Tag:        p.Tag,
			Driver:     scheme.Name,
			Name:       scheme.Name,
			Pkg:        scheme.GoPackage,
			Desc:       scheme.Desc,
			URL:        scheme.DriverURL,
			CGO:        scheme.RequiresCGO,
			Deployment: scheme.Deployment,
			Build:      p.Build,
			Plain:      true,
		}
	}
	return nil
}

// markOptInDrivers marks each driver in optInDrivers as opt-in.
func markOptInDrivers() error {
	for _, tag := range slices.Sorted(maps.Keys(optInDrivers)) {
		v, ok := allDrivers[tag]
		switch {
		case !ok:
			return fmt.Errorf("opt-in driver %q is not a driver with a package under drivers or an entry in plainDrivers", tag)
		case optInDrivers[tag].Reason == "":
			return fmt.Errorf("opt-in driver %q has no reason", tag)
		}
		if _, err := time.Parse(time.DateOnly, optInDrivers[tag].Remove); err != nil {
			return fmt.Errorf("opt-in driver %q has a removal date that is not YYYY-MM-DD: %w", tag, err)
		}
		v.OptIn = true
		allDrivers[tag] = v
	}
	return nil
}

// loadCommands loads command descriptions.
func loadCommands(name string) error {
	f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments)
	if err != nil {
		return err
	}
	cmds = make(map[string][]desc)
	for _, d := range f.Decls {
		section, descs, ok, err := decodeCommand(d)
		switch {
		case err != nil:
			return err
		case !ok:
			continue
		}
		cmds[section] = append(cmds[section], descs...)
	}
	// check all sections have at least one command
	for _, section := range sections {
		if descs, ok := cmds[section]; !ok || len(descs) == 0 {
			return fmt.Errorf("section %q has no meta commands", section)
		}
	}
	return nil
}

// writeInternal writes internal.go, and a file for each driver and each
// feature, into the directory wd.
func writeInternal(wd string) error {
	// remove the files written before, so that a driver that is gone leaves
	// no file behind
	files, err := filepath.Glob(filepath.Join(wd, "*.go"))
	if err != nil {
		return err
	}
	for _, name := range files {
		buf, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		if bytes.Contains(buf, []byte("\n// Code generated by gen.go. DO NOT EDIT.\n")) {
			if err := os.Remove(name); err != nil {
				return err
			}
		}
	}
	// build known build tags
	known := sortedDrivers()
	knownStr := ""
	for _, v := range known {
		knownStr += fmt.Sprintf("\n%q: %q, // %s", v.Tag, v.Name, v.Pkg)
	}
	// a driver's extra tags report the same driver, under the folded scheme's
	// name when the tag is one
	var extra []string
	for _, v := range known {
		for _, tag := range v.Tags {
			name := v.Name
			if slices.ContainsFunc(v.Folded, func(s dburl.Scheme) bool { return s.Name == tag }) {
				name = tag
			}
			extra = append(extra, fmt.Sprintf("\n%q: %q, // %s", tag, name, v.Pkg))
		}
	}
	sort.Strings(extra)
	knownStr += strings.Join(extra, "")
	// format and write internal.go
	var tagOnlyStr string
	for _, tag := range slices.Sorted(maps.Keys(tagOnlyDrivers)) {
		var names []string
		for _, name := range tagOnlyDrivers[tag].Replaces {
			names = append(names, strconv.Quote(name))
		}
		tagOnlyStr += fmt.Sprintf("\n%q: {%s},", tag, strings.Join(names, ", "))
	}
	var optInStr string
	for _, tag := range slices.Sorted(maps.Keys(optInDrivers)) {
		optInStr += fmt.Sprintf("\n%q: %q,", tag, optInDrivers[tag].Remove)
	}
	buf, err := format.Source([]byte(fmt.Sprintf(internalGo, knownStr, tagOnlyStr, optInStr)))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(wd, "internal.go"), buf, 0o644); err != nil {
		return err
	}
	// write <tag>.go
	byTag := make(map[string]DriverInfo)
	for _, v := range known {
		byTag[v.Tag] = v
	}
	for _, v := range known {
		// a driver that is built on another driver, as tidb is on mysql, goes
		// when that driver goes
		var also []string
		for _, imp := range v.Imports {
			if d, ok := byTag[imp]; ok {
				also = append(append(also, d.Tag), d.Tags...)
			}
		}
		tags := buildConstraint(v.Tag, v.Tags, also, v.Build, v.OptIn)
		// a driver that a tag-only driver replaces goes when its tag is set
		for _, t := range slices.Sorted(maps.Keys(tagOnlyDrivers)) {
			if slices.Contains(tagOnlyDrivers[t].Replaces, v.Tag) {
				tags += " && !" + t
			}
		}
		dialects, err := driverDialects(v)
		if err != nil {
			return err
		}
		src := driverFile(tags, "github.com/xo/usql/drivers/"+v.Tag, v.Desc+" driver", "", dialects)
		if v.Plain {
			src = driverFile(tags, v.Pkg, "DRIVER", v.Name, dialects)
		}
		buf, err := format.Source([]byte(src))
		if err != nil {
			return fmt.Errorf("formatting the file of driver %s: %w", v.Tag, err)
		}
		if err := os.WriteFile(filepath.Join(wd, v.Tag+".go"), buf, 0o644); err != nil {
			return err
		}
	}
	// write each tag-only driver, which a build links only when it names the
	// tag
	for _, tag := range tagOnlyFound {
		tags := tag
		if b := tagOnlyDrivers[tag].Build; b != "" {
			tags += " && (" + b + ")"
		}
		// a tag-only driver has the dialects of the drivers that it replaces,
		// because dburl gives their names to its scheme
		var dialects []string
		for _, name := range tagOnlyDrivers[tag].Replaces {
			d, err := driverDialects(allDrivers[name])
			if err != nil {
				return err
			}
			for _, dialect := range d {
				if !slices.Contains(dialects, dialect) {
					dialects = append(dialects, dialect)
				}
			}
		}
		buf, err := format.Source([]byte(driverFile(tags, "github.com/xo/usql/drivers/"+tag, tag+" driver", "", dialects)))
		if err != nil {
			return fmt.Errorf("formatting the file of driver %s: %w", tag, err)
		}
		if err := os.WriteFile(filepath.Join(wd, tag+".go"), buf, 0o644); err != nil {
			return err
		}
	}
	// write the features, which are gated the same way as the drivers but are
	// not drivers: they register no URL scheme and they are absent from
	// KnownBuildTags and from the driver table in the README.
	for _, v := range features {
		tags := buildConstraint(v.Tag, nil, nil, v.Build, false)
		buf, err := format.Source([]byte(fmt.Sprintf(internalFeatureGo, tags, v.Pkg, v.Desc)))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(wd, v.Tag+".go"), buf, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// buildConstraint returns the //go:build constraint for a driver or a
// feature, named by tag.
//
// A build includes every driver and every feature. The tag no_<tag> leaves one
// out. The tag no_drivers leaves out all of them, except those that the build
// names by tag, so that `-tags 'no_drivers sqlite3'` builds usql with only the
// sqlite3 driver.
//
// also are further tags that select the driver, taken from a Tags: entry. Each
// selects it as its own tag does, and each no_ form excludes it.
//
// deps are the tags of the drivers that the driver is built on. Each no_ form
// excludes it.
//
// extra is a constraint of its own, taken from a Build: entry. A driver or a
// feature that cannot compile everywhere states so there, and it is combined
// here rather than in build.sh, so that `go build -tags ...` excludes it too.
//
// optIn is whether the driver is in optInDrivers. A build links an opt-in
// driver only when it names one of its tags, with or without no_drivers.
func buildConstraint(tag string, also, deps []string, extra string, optIn bool) string {
	names := strings.Join(append([]string{tag}, also...), " || ")
	tags := "(!no_drivers || " + names + ")"
	if optIn {
		tags = "(" + names + ")"
	}
	for _, t := range append(append([]string{tag}, also...), deps...) {
		tags += " && !no_" + t
	}
	if extra != "" {
		tags = "(" + tags + ") && (" + extra + ")"
	}
	return tags
}

func writeReadme(dir string, includeTagSummary bool) error {
	readme := filepath.Join(dir, "README.md")
	buf, err := os.ReadFile(readme)
	if err != nil {
		return err
	}
	start := bytes.Index(buf, []byte(driverTableStart))
	end := bytes.Index(buf, []byte(driverTableEnd))
	if start == -1 || end == -1 {
		return errors.New("unable to find driver table start/end in README.md")
	}
	b := new(bytes.Buffer)
	if _, err := b.Write(append(buf[:start+len(driverTableStart)], '\n', '\n')); err != nil {
		return err
	}
	if _, err := b.Write(append([]byte(buildDriverTable(includeTagSummary)), '\n')); err != nil {
		return err
	}
	if _, err := b.Write(buf[end:]); err != nil {
		return err
	}
	return os.WriteFile(readme, b.Bytes(), 0o644)
}

func writeLicenseFiles(licenseStart int, licenseAuthor string) error {
	s := fmt.Sprintf(license, licenseStart, time.Now().Year(), licenseAuthor)
	if err := os.WriteFile("LICENSE", append([]byte(s), '\n'), 0o644); err != nil {
		return err
	}
	textGo := fmt.Sprintf(licenseTextGo, s)
	if err := os.WriteFile("text/license.go", []byte(textGo), 0o644); err != nil {
		return err
	}
	return nil
}

func writeCommands(name string) error {
	// format and write internal.go
	var names, descs string
	for _, s := range sections {
		names += fmt.Sprintf("%q,\n", s)
		descs += fmt.Sprintf("// %s\n\t{\n", s)
		for _, desc := range cmds[s] {
			descs += fmt.Sprintf("\t%s,\n", desc)
		}
		descs += fmt.Sprint("},\n")
	}
	buf, err := format.Source([]byte(fmt.Sprintf(descsTpl, names, descs)))
	if err != nil {
		return err
	}
	return os.WriteFile(name, buf, 0644)
}

// writeHelp writes the table of package help, which holds the same
// descriptions as descs.go without the funcs, so that a reference can read
// them without package metacmd.
func writeHelp(name string) error {
	var sects string
	for _, s := range sections {
		sects += fmt.Sprintf("{\nName: %q,\nCommands: []Command{\n", s)
		for _, desc := range cmds[s] {
			sects += fmt.Sprintf("%s,\n", desc.help())
		}
		sects += "},\n},\n"
	}
	buf, err := format.Source([]byte(fmt.Sprintf(helpTpl, sects)))
	if err != nil {
		return err
	}
	return os.WriteFile(name, buf, 0o644)
}

// allDrivers are the drivers, by build tag. loadDrivers and loadPlainDrivers
// fill it.
var allDrivers = map[string]DriverInfo{}

// sortedDrivers returns the drivers in the order of their build tags.
func sortedDrivers() []DriverInfo {
	var drivers []DriverInfo
	for _, v := range allDrivers {
		drivers = append(drivers, v)
	}
	sort.Slice(drivers, func(i, j int) bool {
		return drivers[i].Tag < drivers[j].Tag
	})
	return drivers
}

// cmds are the meta command descriptions.
var cmds map[string][]desc

type DriverInfo struct {
	// Tag is the build Tag / name of the directory the driver lives in.
	Tag string
	// Driver is the dburl scheme the driver documents.
	Driver string
	// Name is the name the driver registers under in usql, which is the
	// SchemeName that dburl sets on a URL.
	Name string
	// Tags are further build tags that select the driver, parsed from the doc
	// comment's "Tags:" entry.
	Tags []string
	// Folded are the dburl schemes among Tags. The driver registers under
	// each of them as well, and its README row lists them and their aliases.
	Folded []dburl.Scheme
	// Imports are the packages under drivers that the driver imports, by
	// directory name. An import of another driver excludes this driver when
	// that one is excluded.
	Imports []string
	// Pkg is the imported driver package, taken from the import tagged with
	// DRIVER.
	Pkg string
	// Desc is the descriptive text of the driver, parsed from doc comment, ie,
	// "Package <tag> defines and registers usql's <Desc>."
	Desc string
	// URL is the driver's reference URL, parsed from doc comment's "See: <URL>".
	URL string
	// CGO is whether or not the driver requires CGO, based on presence of
	// 'Requires CGO.' in the comment
	CGO bool
	// Deployment is the deployment kinds the database offers, from dburl.
	Deployment dburl.Deployment
	// Build is an extra build constraint, from the Build: entry of the doc
	// comment or from plainDrivers. It is combined with the constraint of the
	// tags in the generated internal file. A driver uses it to exclude a
	// platform it cannot compile for.
	Build string
	// Plain is whether the driver is in plainDrivers. It has no package under
	// drivers, and its internal file imports Pkg and registers it.
	Plain bool
	// OptIn is whether the driver is in optInDrivers. A build links it only
	// when the build names its tag.
	OptIn bool
}

// Plain is a driver that usql registers with no hooks. It has no package under
// drivers. gen.go writes the import of its database/sql driver, and the call
// to drivers.Register, into the file of the driver in internal.
//
// The dburl scheme of the tag gives everything else: the package to import,
// the name to register, and the row of the README.
type Plain struct {
	// Tag is the build tag, and names the file written into internal.
	Tag string
	// Build is an extra build constraint, with the same meaning as the Build:
	// entry of a driver package.
	Build string
}

// TagOnly is a driver that a build links only when it names the driver's
// tag. In that build it replaces other drivers.
type TagOnly struct {
	// Replaces are the tags of the drivers that the driver replaces. dburl
	// gives their names and aliases to the scheme of the driver.
	Replaces []string
	// Build is an extra build constraint, such as js. A build that names the
	// tag and does not meet the constraint links neither the driver nor the
	// drivers that it replaces.
	Build string
}

// tagOnlyDrivers are the drivers that a build links only when it names their
// tag. dburl defines the scheme of such a driver only under the same tag, so
// the README has no row for it, and no_drivers does not select it. See the
// exception to hard rule 10 in AGENTS.md.
var tagOnlyDrivers = map[string]TagOnly{
	// SQLite in a browser (W84). Under the tag, dburl's sqlite3wasm scheme
	// takes the names, the aliases and the file types of sqlite3 and
	// moderncsqlite. Elsewhere, wazero runs SQLite, which the tests use.
	"sqlite3wasm": {Replaces: []string{"sqlite3", "moderncsqlite"}},
	// DuckDB in a browser (W84). Under the tag, dburl's duckdbwasm scheme
	// takes the names and the aliases of duckdb. The maintainer decided on
	// 2026-12-11 that usql links it only in a build for the browser.
	"duckdbwasm": {Replaces: []string{"duckdb"}, Build: "js"},
}

// tagOnlyFound are the tag-only drivers that have a package under drivers.
var tagOnlyFound []string

// OptIn is a driver that a build links only when it names the driver's tag.
// It replaces no other driver, and dburl defines its scheme in every build,
// so the README has a row for it, with a mark. The release builds name no
// opt-in tag, so no release links an opt-in driver.
type OptIn struct {
	// Reason says what the packages of the driver do in init that hard rule 9
	// of AGENTS.md forbids.
	Reason string
	// Remove is the date, as YYYY-MM-DD, on which the driver leaves usql if
	// its upstream has not fixed the fault by then.
	Remove string
}

// optInDrivers are the opt-in drivers, by build tag. Each one writes global
// process state from init, which hard rule 9 of AGENTS.md forbids. The
// maintainer decided on 2026-11-29 that each such driver leaves the default
// build, that the fault is reported upstream, and that the driver leaves usql
// on its removal date if the fault is not fixed. See the exception to hard
// rule 10 in AGENTS.md, and TestNoDriverWritesProcessState.
var optInDrivers = map[string]OptIn{
	"chai": {
		Reason: "chai imports github.com/cockroachdb/pebble, which imports" +
			" github.com/prometheus/client_golang, which imports expvar. expvar adds" +
			" /debug/vars to http.DefaultServeMux in init.",
		Remove: "2027-02-28",
	},
	"flightsql": {
		Reason: "google.golang.org/grpc imports golang.org/x/net/trace, which adds" +
			" /debug/requests and /debug/events to http.DefaultServeMux in init.",
		Remove: "2027-02-28",
	},
	"saphana": {
		Reason: "github.com/SAP/go-hdb/driver defines the flags -hdb.protTrace and" +
			" -hdb.sqlTrace on flag.CommandLine in init.",
		Remove: "2027-02-28",
	},
	"ydb": {
		Reason: "google.golang.org/grpc imports golang.org/x/net/trace, which adds" +
			" /debug/requests and /debug/events to http.DefaultServeMux in init.",
		Remove: "2027-02-28",
	},
}

// plainDrivers are the drivers that usql registers with no hooks, in the
// order of their tags. A driver that needs a hook, such as Err or Version,
// has a package under drivers instead. Each comment holds what usql knows of
// the driver that dburl and dbmeta do not hold.
var plainDrivers = []Plain{
	// dbimp's driver, pure Go, over the cursor API of HTTP.
	{Tag: "arangodb"},
	// dbimp's driver, pure Go, over HTTP. The URL is
	// athena://key:secret@host/database?workgroup=wg&output=s3://bucket/results/.
	// The server refuses a transaction, so \copy inserts each row without one.
	{Tag: "athena"},
	// dbimp's driver, pure Go, over the JSON of the HTTP API of Avatica, for
	// the standalone Avatica server and for the Apache Phoenix Query Server.
	// The URL is avatica://user:password@host:port, with the keys tls and
	// auth, and no path.
	{Tag: "avatica"},
	// dbimp's driver, pure Go, over HTTP. The user of the URL is ignored. The
	// service refuses a transaction, so \copy inserts each row without one.
	{Tag: "bigquery"},
	// github.com/xo/cassandra. The driver reports its own errors and row
	// counts, and a refused credential through the method
	// AuthenticationRefused of its errors (W66). dburl sets the timeout of a
	// request to five minutes when the URL has none. A batch from BEGIN BATCH
	// to APPLY BATCH is one statement, which the grammar of usql reads.
	{Tag: "cassandra"},
	// ChaiSQL, embedded. build.sh leaves it out of a build for 32 bit arm.
	{Tag: "chai"},
	// dbimp's driver, which speaks HTTP only, on port 8123 or, with
	// tls=true, 8443. It has no native protocol, and it refuses every key of
	// the URL but tls. ClickHouse has no transactions over HTTP, so \copy
	// inserts each row without one.
	{Tag: "clickhouse"},
	// dbimp's driver, pure Go, over HTTP. It reads only: Exec and BeginTx
	// fail with dbimp.ErrNotSupported. A wrong key is HTTP 401 on a hosted
	// account, and the emulator does not check it.
	{Tag: "cosmos"},
	// dbimp's driver, pure Go.
	{Tag: "couchbase"},
	// dbimp's driver, which replaced github.com/datafuselabs/databend-go in
	// dbimp v0.6.0. It refuses the keys of databend-go, such as sslmode,
	// tenant and warehouse. A statement such as CREATE TABLE sends no count
	// of rows, which the driver reports as ErrNotSupported (dbimp's D125).
	{Tag: "databend"},
	// dbimp's driver, pure Go, over HTTP. A wrong token is HTTP 403 with the
	// message "Invalid access token". The API has no session, so \copy
	// inserts each row without a transaction.
	{Tag: "databricks"},
	// dbimp's driver, pure Go, over HTTP.
	{Tag: "drill"},
	// dbimp's driver, pure Go, over the SQL API of the Router or the Broker.
	// It reads only, because the SQL API of Druid refuses INSERT, REPLACE,
	// UPDATE and DELETE.
	{Tag: "druid"},
	// dbimp's driver, pure Go, over HTTP. The URL is
	// dynamodb://key:secret@host:port?region=us-east-1, and a missing key is
	// dburl.ErrMissingUser.
	{Tag: "dynamodb"},
	// dbimp's driver, pure Go, over HTTP. It reads only, because the SQL of
	// Elasticsearch reads only.
	{Tag: "elasticsearch"},
	// dbimp's driver, pure Go, over the WebSocket API of Exasol.
	{Tag: "exasol"},
	// Registers under firebirdsql, the name of the scheme in dburl.
	{Tag: "firebird"},
	// Apache Arrow v18.
	{Tag: "flightsql"},
	// dbimp's driver, pure Go, over the HTTP transport of HiveServer2. It
	// serves Impala too. The URL is
	// hive://user:password@host:port/database?httpPath=cliservice, and the
	// default port is 10001. The binary ports, 10000 on Hive and 21050 on
	// Impala, do not work. It has no parameters and no transactions, and it
	// writes each argument into the text of the statement. See docs/HIVE.md
	// in dbimp.
	{Tag: "hive"},
	// dbimp's hive driver. dburl writes port 28000, the HTTP port of Impala.
	// Impala does not report the rows that a statement changed.
	{Tag: "impala"},
	// dbimp's driver, pure Go, over the Hrana protocol on HTTP, for sqld and
	// Turso Cloud. TLS is on unless the URL sets tls=false. The token is the
	// password of the URL. A transaction ends when no statement runs on it
	// for 10 seconds, and the server then rolls it back.
	{Tag: "libsql"},
	// dbimp's driver, pure Go, over the REST API of MaxCompute over HTTPS.
	// It has no parameters and no transactions, and it writes each argument
	// into the text of the statement. The server cuts a result at 10,000 rows
	// and returns no error. See docs/MAXCOMPUTE.md in dbimp.
	{Tag: "maxcompute"},
	// dbimp's driver, pure Go, over the Query API of HTTP.
	{Tag: "neo4j"},
	// github.com/xo/odbc, pure Go on purego, so it needs no cgo. It loads the
	// driver manager of the system when a connection opens. The URL is
	// odbc+<driver>://user:pass@host:port/db, and a setting of the ODBC
	// driver goes in the query. It reports a refused credential through the
	// method AuthenticationRefused of its errors (W66). The SQLite ODBC
	// driver crashes on Linux in a build that links go-sqlite3 and DuckDB,
	// and the README says to build with the tag libsqlite3 (W40).
	{Tag: "odbc"},
	// dbimp's driver, pure Go, over HTTP. OpenSearch has its own driver,
	// apart from Elasticsearch (dbimp's D162). It reads only.
	{Tag: "opensearch"},
	// github.com/xo/oracle, pure Go. It reports a refused credential through
	// the method AuthenticationRefused of its errors (W66).
	{Tag: "oracle"},
	// dbimp's driver, pure Go, over the query API of the Broker. It reads
	// only, because the Broker refuses a write of rows.
	{Tag: "pinot"},
	// dbimp's trino driver, which speaks the protocol of Presto too. dburl
	// writes flavor=presto, so the driver does not ask the server which
	// product it is.
	{Tag: "presto"},
	// dbimp's driver, pure Go, over the HTTP API of rqlite. rqlite shares one
	// write connection among every client, so the driver has no
	// transactions, and \copy inserts each row without one.
	{Tag: "rqlite"},
	// dbimp's driver, pure Go, over the SQL REST API of Snowflake. The URL is
	// snowflake://user:key@host/database/schema?role=r, and the password is
	// the private key, as base64url PKCS8 DER. The server has no transaction
	// across requests, so BeginTx fails and \copy inserts each row without
	// one.
	{Tag: "snowflake"},
	// dbimp's driver, pure Go, over HTTP. It reads only, because the SQL of
	// Solr has no write.
	{Tag: "solr"},
	// dbimp's driver, pure Go, over HTTP. The emulator accepts a wrong token.
	{Tag: "spanner"},
	// dbimp's driver, pure Go.
	{Tag: "surrealdb"},
	// dbimp's driver, pure Go, over the API of Tablestore over HTTPS. It has
	// no parameters and no transactions. It sends one statement in each
	// request, and holds the whole result in memory. See docs/TABLESTORE.md
	// in dbimp.
	{Tag: "tablestore"},
	// dbimp's driver, which serves Presto too. The URL is
	// trino://user:password@host:port/catalog/schema, and dburl writes the
	// user "user" when the URL has none.
	{Tag: "trino"},
	// The VoltDB client.
	{Tag: "voltdb"},
}

// Feature is a part of usql that is gated by a build tag, in the same way a
// driver is.
//
// A feature is not a driver. It registers no URL scheme, so it does not appear
// in KnownBuildTags or in the driver table in the README. It exists because a
// package can cost a large part of the size of the binary without being a
// driver, and the only way to leave such a package out is a build tag that
// reaches the import itself.
type Feature struct {
	// Tag is the build tag, and names the file written into internal.
	Tag string
	// Pkg is the package that the generated file imports for its init.
	Pkg string
	// Desc is the comment written beside that import.
	Desc string
	// Build is an extra build constraint, with the same meaning as a driver's.
	Build string
}

// features are the features that a build tag can leave out.
var features = []Feature{
	{
		// The renderer draws a Vega-Lite spec with zuzu, which is pure Go.
		// no_charts leaves it out.
		Tag:  "charts",
		Pkg:  "github.com/xo/usql/metacmd/charts/zuzu",
		Desc: "zuzu chart renderer",
	},
}

// Grammar is a SQL grammar of transit, which highlights the input of usql and
// gives the completer its keywords. A build links a grammar only with a driver
// whose dialect it parses, because the parse tables of the grammars are about
// half of the binary.
type Grammar struct {
	// Pkg is the package of the grammar.
	Pkg string
	// Dialects are the dialects of dbmeta that the grammar parses.
	Dialects []string
	// Embedded are the packages of the grammars of the code in a string of
	// SQL that the grammar hands on, by the name of the language that its
	// injection query gives.
	Embedded map[string]string
}

// grammars are the SQL grammars of transit that usql uses. transit does not
// know the dialects of dbmeta, so usql keeps the match of a dialect to a
// grammar (transit's docs/USQL.md). A dialect that no grammar here parses gets
// genericGrammar.
var grammars = []Grammar{
	{
		Pkg:      "github.com/xo/transit/grammars/postgres/postgres",
		Dialects: []string{"postgres", "cockroachdb", "cratedb", "redshift"},
		Embedded: map[string]string{"plpgsql": "github.com/xo/transit/grammars/postgres/plpgsql"},
	},
	{Pkg: "github.com/xo/transit/grammars/mysql", Dialects: []string{"mysql", "tidb", "memsql", "vitess"}},
	{Pkg: "github.com/xo/transit/grammars/sqlserver", Dialects: []string{"sqlserver"}},
	{Pkg: "github.com/xo/transit/grammars/oracle", Dialects: []string{"oracle"}},
	{Pkg: "github.com/xo/transit/grammars/cql", Dialects: []string{"cassandra"}},
	{Pkg: "github.com/xo/transit/grammars/sqlite3", Dialects: []string{"sqlite3", "libsql", "rqlite"}},
	{Pkg: "github.com/xo/transit/grammars/duckdb", Dialects: []string{"duckdb"}},
	{Pkg: "github.com/xo/transit/grammars/clickhouse", Dialects: []string{"clickhouse"}},
	{Pkg: "github.com/xo/transit/grammars/trino", Dialects: []string{"trino", "presto", "athena"}},
	{Pkg: "github.com/xo/transit/grammars/neo4j", Dialects: []string{"neo4j"}},
	{Pkg: "github.com/xo/transit/grammars/surrealdb", Dialects: []string{"surrealdb"}},
	{Pkg: "github.com/xo/transit/grammars/ydb", Dialects: []string{"ydb"}},
}

// genericGrammar parses the dialects that no grammar in grammars parses.
var genericGrammar = Grammar{Pkg: "github.com/xo/transit/grammars/sql"}

// grammarFor returns the grammar that parses a dialect.
func grammarFor(dialect string) Grammar {
	for _, g := range grammars {
		if slices.Contains(g.Dialects, dialect) {
			return g
		}
	}
	return genericGrammar
}

// models holds the package of the dbmeta model of each dialect, which
// loadModels reads from the source of dbmeta. A dialect with no model has no
// entry.
var models map[string]string

// loadModels reads the dbmeta module that go.mod pins, and finds the package
// under models that registers each dialect with dbmeta.RegisterDialect.
func loadModels() error {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/xo/dbmeta").Output()
	if err != nil {
		return fmt.Errorf("finding the dbmeta module: %w", err)
	}
	dir := strings.TrimSpace(string(out))
	// the value of each constant of type Dialect, such as PostgreSQL
	consts, err := dialectConsts(filepath.Join(dir, "dialect.go"))
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(dir, "models"))
	if err != nil {
		return err
	}
	models = make(map[string]string)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pkg := "github.com/xo/dbmeta/models/" + e.Name()
		names, err := registeredDialects(filepath.Join(dir, "models", e.Name()))
		if err != nil {
			return err
		}
		for _, name := range names {
			d, ok := consts[name]
			switch {
			case !ok:
				return fmt.Errorf("%s registers dbmeta.%s, which is not a constant of type Dialect", pkg, name)
			case models[d] != "":
				return fmt.Errorf("both %s and %s register the dialect %s", models[d], pkg, d)
			}
			models[d] = pkg
		}
	}
	if len(models) == 0 {
		return errors.New("no package of dbmeta registers a dialect")
	}
	return nil
}

// dialectConsts returns the value of each constant of type Dialect in the
// file name, by the name of the constant.
func dialectConsts(name string) (map[string]string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
	if err != nil {
		return nil, err
	}
	consts := make(map[string]string)
	for _, decl := range f.Decls {
		g, ok := decl.(*ast.GenDecl)
		if !ok || g.Tok != token.CONST {
			continue
		}
		for _, spec := range g.Specs {
			v := spec.(*ast.ValueSpec)
			if id, ok := v.Type.(*ast.Ident); !ok || id.Name != "Dialect" {
				continue
			}
			for i, n := range v.Names {
				lit, ok := v.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				value, err := strconv.Unquote(lit.Value)
				if err != nil {
					return nil, err
				}
				consts[n.Name] = value
			}
		}
	}
	return consts, nil
}

// registeredDialects returns the names of the constants that the package in
// dir passes to dbmeta.RegisterDialect, such as PostgreSQL.
func registeredDialects(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			return nil, err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 || !isSelector(call.Fun, "dbmeta", "RegisterDialect") {
				return true
			}
			if sel, ok := call.Args[0].(*ast.SelectorExpr); ok && isSelector(sel, "dbmeta", sel.Sel.Name) {
				names = append(names, sel.Sel.Name)
			}
			return true
		})
	}
	return names, nil
}

// isSelector reports whether e is the selector pkg.name.
func isSelector(e ast.Expr, pkg, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg
}

// driverDialects returns the dialects of a driver: the dialect of its scheme,
// and the dialect of each scheme that it folds in.
func driverDialects(v DriverInfo) ([]string, error) {
	scheme, ok := schemeFor(v.Tag)
	if !ok {
		return nil, fmt.Errorf("driver %q has no dburl scheme", v.Tag)
	}
	dialects := []string{scheme.Dialect}
	for _, s := range v.Folded {
		if !slices.Contains(dialects, s.Dialect) {
			dialects = append(dialects, s.Dialect)
		}
	}
	return dialects, nil
}

// writeGrammarsTest writes the file name, which registers every grammar of
// grammars for the tests of the highlight package, as the files of the drivers
// in internal do for a build. The generic grammar gets the dialects of the
// drivers that no other grammar parses.
func writeGrammarsTest(name string) error {
	var generic []string
	for _, v := range sortedDrivers() {
		dialects, err := driverDialects(v)
		if err != nil {
			return err
		}
		for _, d := range dialects {
			if grammarFor(d).Pkg == genericGrammar.Pkg && !slices.Contains(generic, d) {
				generic = append(generic, d)
			}
		}
	}
	slices.Sort(generic)
	imports := []string{}
	var body []string
	grammar := func(p string) string {
		alias := path.Base(p) + "grammar"
		imports = append(imports, fmt.Sprintf("%s %q", alias, p))
		return fmt.Sprintf("Grammar{Language: %[1]s.Language, Queries: %[1]s.Queries, Keywords: %[1]s.Keywords}", alias)
	}
	quote := func(v []string) string {
		var quoted []string
		for _, s := range v {
			quoted = append(quoted, strconv.Quote(s))
		}
		return strings.Join(quoted, ", ")
	}
	for _, g := range append(slices.Clone(grammars), Grammar{Pkg: genericGrammar.Pkg, Dialects: generic}) {
		body = append(body, fmt.Sprintf("Register(%s, %s)", grammar(g.Pkg), quote(g.Dialects)))
		for _, lang := range slices.Sorted(maps.Keys(g.Embedded)) {
			body = append(body, fmt.Sprintf("RegisterEmbedded(%q, %s)", lang, grammar(g.Embedded[lang])))
		}
	}
	src := "package highlight\n\n// Code generated by gen.go. DO NOT EDIT.\n\nimport (\n" + strings.Join(imports, "\n") +
		"\n)\n\n// init registers every grammar, as a build that links every driver does.\nfunc init() {\n" +
		strings.Join(body, "\n") + "\n}\n"
	buf, err := format.Source([]byte(src))
	if err != nil {
		return fmt.Errorf("formatting %s: %w", name, err)
	}
	return os.WriteFile(name, buf, 0o644)
}

// driverFile returns the source of the file in internal that links a driver.
// tags is its build constraint, and pkg is the package that it imports with
// the comment desc. name is the name to register a plain driver under, and is
// empty for a driver with a package under drivers. The file also links the
// dbmeta model and the grammar of each of the dialects, and registers the
// grammars with the highlighter.
func driverFile(tags, pkg, desc, name string, dialects []string) string {
	imports := []string{fmt.Sprintf("_ %q // %s", pkg, desc)}
	var body []string
	if name != "" {
		imports = append(imports, `"github.com/xo/usql/drivers"`)
		body = append(body, fmt.Sprintf("drivers.Register(%q, drivers.Driver{})", name))
	}
	var linked []string
	for _, d := range dialects {
		if m, ok := models[d]; ok && !slices.Contains(linked, m) {
			linked = append(linked, m)
			imports = append(imports, fmt.Sprintf("_ %q // the dbmeta model of %s", m, d))
		}
	}
	// the dialects of each grammar, in the order of the dialects
	var order []Grammar
	byPkg := make(map[string][]string)
	for _, d := range dialects {
		g := grammarFor(d)
		if _, ok := byPkg[g.Pkg]; !ok {
			order = append(order, g)
		}
		byPkg[g.Pkg] = append(byPkg[g.Pkg], d)
	}
	if len(order) != 0 {
		imports = append(imports, `"github.com/xo/usql/highlight"`)
	}
	grammar := func(p string) string {
		alias := path.Base(p) + "grammar"
		imports = append(imports, fmt.Sprintf("%s %q", alias, p))
		return fmt.Sprintf("highlight.Grammar{Language: %[1]s.Language, Queries: %[1]s.Queries, Keywords: %[1]s.Keywords}", alias)
	}
	for _, g := range order {
		var quoted []string
		for _, d := range byPkg[g.Pkg] {
			quoted = append(quoted, strconv.Quote(d))
		}
		body = append(body, fmt.Sprintf("highlight.Register(%s, %s)", grammar(g.Pkg), strings.Join(quoted, ", ")))
		for _, lang := range slices.Sorted(maps.Keys(g.Embedded)) {
			body = append(body, fmt.Sprintf("highlight.RegisterEmbedded(%q, %s)", lang, grammar(g.Embedded[lang])))
		}
	}
	src := "//go:build " + tags + "\n\npackage internal\n\n// Code generated by gen.go. DO NOT EDIT.\n\nimport (\n" +
		strings.Join(imports, "\n") + "\n)\n"
	if len(body) != 0 {
		src += "\nfunc init() {\n" + strings.Join(body, "\n") + "\n}\n"
	}
	return src
}

func parseDriverInfo(tag, filename string) (DriverInfo, error) {
	f, err := parser.ParseFile(token.NewFileSet(), filename, nil, parser.ParseComments)
	if err != nil {
		return DriverInfo{}, err
	}
	// The driver's facts come from dburl. Only the build system's own fields
	// are parsed from the doc comment.
	scheme, ok := schemeFor(tag)
	if !ok {
		return DriverInfo{}, fmt.Errorf("driver %q has no dburl scheme", tag)
	}
	comment := f.Doc.Text()
	// parse build:
	var build string
	if buildm := buildRE.FindAllStringSubmatch(comment, -1); buildm != nil {
		build = strings.TrimSpace(buildm[0][1])
	}
	// parse tags:
	var tags []string
	if tagsm := tagsRE.FindAllStringSubmatch(comment, -1); tagsm != nil {
		tags = strings.Fields(strings.ReplaceAll(tagsm[0][1], ",", " "))
	}
	// a tag that is a scheme folds that scheme into the row, and the row takes
	// the name of the database from the scheme that names the dialect
	desc := scheme.Desc
	var folded []dburl.Scheme
	for _, t := range tags {
		if s, ok := schemeFor(t); ok && s.Name == t {
			folded = append(folded, s)
			if s.Name == scheme.Dialect {
				desc = s.Desc
			}
		}
	}
	var imports []string
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return DriverInfo{}, err
		}
		if dir, ok := strings.CutPrefix(path, "github.com/xo/usql/drivers/"); ok && !strings.Contains(dir, "/") {
			imports = append(imports, dir)
		}
	}
	return DriverInfo{
		Tag:        tag,
		Driver:     scheme.Name,
		Name:       scheme.Name,
		Tags:       tags,
		Folded:     folded,
		Imports:    imports,
		Pkg:        scheme.GoPackage,
		Desc:       desc,
		URL:        scheme.DriverURL,
		CGO:        scheme.RequiresCGO,
		Deployment: scheme.Deployment,
		Build:      build,
	}, nil
}

// schemes indexes dburl's schemes by driver name and by alias, so that a usql
// build tag resolves even when it differs from the scheme.
var schemes = sync.OnceValue(func() map[string]dburl.Scheme {
	m := make(map[string]dburl.Scheme)
	for _, scheme := range dburl.BaseSchemes() {
		m[scheme.Name] = scheme
		for _, alias := range scheme.Aliases {
			if _, ok := m[alias]; !ok {
				m[alias] = scheme
			}
		}
	}
	return m
})

// schemeFor returns the dburl scheme for a usql build tag.
func schemeFor(tag string) (dburl.Scheme, bool) {
	scheme, ok := schemes()[tag]
	return scheme, ok
}

// desc is a meta command description.
type desc struct {
	Func       string
	Name       string
	Params     string
	Desc       string
	Hidden     bool
	Deprecated bool
}

func newDesc(funcName, alias string, v []string) desc {
	name, params, descstr, hidden := v[0], "", "", false
	switch n := len(v); {
	case n == 1:
		if i := strings.Index(name, ":"); i != -1 {
			name, alias = name[:i], name[i+1:]
		}
	case n == 2:
		descstr = v[1]
	case n >= 3:
		params, descstr = v[1], v[2]
	}
	if descstr == "" {
		hidden, descstr = true, `alias for \`+alias
	}
	return desc{
		Func:       funcName,
		Name:       name,
		Params:     params,
		Desc:       descstr,
		Hidden:     hidden,
		Deprecated: v[len(v)-1] == "DEPRECATED",
	}
}

func (d desc) String() string {
	s := strings.ReplaceAll(d.Desc, "{{CommandName}}", "` + text.CommandName + `")
	return fmt.Sprintf("{%s, `%s`, `%s`, `%s`, %t, %t}", d.Func, d.Name, d.Params, s, d.Hidden, d.Deprecated)
}

// help returns the description as a Command of package help.
func (d desc) help() string {
	s := strings.ReplaceAll(d.Desc, "{{CommandName}}", "` + text.CommandName + `")
	return fmt.Sprintf("{`%s`, `%s`, `%s`, %t, %t}", d.Name, d.Params, s, d.Hidden, d.Deprecated)
}

func buildDriverTable(includeTagSummary bool) string {
	hdr := []string{"Database", "Scheme / Tag", "Scheme Aliases", "Driver Package / Notes"}
	widths := []int{len(hdr[0]), len(hdr[1]), len(hdr[2]), len(hdr[3])}
	// the drivers of firstOrder come first, and the others follow in the
	// order of their descriptions
	var first, rest []DriverInfo
	for _, v := range sortedDrivers() {
		if slices.Contains(firstOrder, v.Tag) {
			first = append(first, v)
		} else {
			rest = append(rest, v)
		}
	}
	sort.Slice(first, func(i, j int) bool {
		return slices.Index(firstOrder, first[i].Tag) < slices.Index(firstOrder, first[j].Tag)
	})
	sort.SliceStable(rest, func(i, j int) bool {
		return strings.ToLower(rest[i].Desc) < strings.ToLower(rest[j].Desc)
	})
	firstRows, widths := buildRows(first, widths)
	restRows, widths := buildRows(rest, widths)
	s := tableRows(widths, ' ', hdr)
	s += tableRows(widths, '-')
	s += tableRows(widths, ' ', firstRows...)
	s += tableRows(widths, ' ')
	s += tableRows(widths, ' ', restRows...)
	if includeTagSummary {
		s += tableRows(widths, ' ')
		s += tableRows(widths, ' ',
			[]string{"**NO DRIVERS**", "`no_drivers`", "", "_leave out every driver that is not named by its tag_"},
			[]string{"**NO &lt;TAG&gt;**", "`no_<tag>`", "", "_leave out the driver with `<tag>`_"},
		)
	}
	return s + "\n" + buildTableLinks()
}

func buildRows(drivers []DriverInfo, widths []int) ([][]string, []int) {
	var rows [][]string
	for i, v := range drivers {
		notes := ""
		if v.CGO {
			notes += " <sup>[†][f-cgo]</sup>"
		}
		// Both markers mean the same thing to a reader: there is nothing you
		// can start. So both exclude a database that also ships a server
		// anyone can run, as CockroachDB does.
		if server := v.Deployment&dburl.DeploymentServer != 0; !server {
			if v.Deployment&dburl.DeploymentEmbedded != 0 {
				notes += " <sup>[§][f-embedded]</sup>"
			}
			if v.Deployment&dburl.DeploymentHosted != 0 {
				notes += " <sup>[¶][f-hosted]</sup>"
			}
		}
		if v.OptIn {
			notes += " <sup>[‡][f-opt-in]</sup>"
		}
		rows = append(rows, []string{
			v.Desc,
			"`" + v.Tag + "`",
			buildAliases(v),
			fmt.Sprintf("[%s][d-%s]%s", v.Pkg, v.Tag, notes),
		})
		// calc max
		for j := 0; j < len(rows[i]); j++ {
			widths[j] = max(runewidth.StringWidth(rows[i][j]), widths[j])
		}
	}
	return rows, widths
}

func buildAliases(v DriverInfo) string {
	name := v.Tag
	_, own := dburl.SchemeNameAndAliases(name)
	for i := 0; i < len(own); i++ {
		if own[i] == v.Tag {
			own[i] = v.Driver
		}
	}
	// the folded schemes come first, because the row is named for them
	var aliases []string
	for _, s := range v.Folded {
		_, a := dburl.SchemeNameAndAliases(s.Name)
		aliases = append(append(aliases, s.Name), a...)
	}
	aliases = append(aliases, own...)
	// replacing the tag with the driver name can repeat a name, as it does for
	// libpq, whose scheme pq is also among the aliases
	seen := make(map[string]bool)
	aliases = slices.DeleteFunc(aliases, func(a string) bool {
		dup := seen[a]
		seen[a] = true
		return dup
	})
	fileTypes := dburl.FileTypes()
	if slices.Contains(fileTypes, name) {
		aliases = append(aliases, `file`)
	}
	if len(aliases) > 0 {
		return "`" + strings.Join(aliases, "`, `") + "`"
	}
	return ""
}

func tableRows(widths []int, c rune, rows ...[]string) string {
	padding := string(c)
	if len(rows) == 0 {
		v := make([]string, len(widths))
		if c == '-' {
			for i, w := range widths {
				v[i] = strings.Repeat(padding, w)
			}
			padding = " "
		}
		rows = [][]string{v}
	}
	var s string
	for _, row := range rows {
		for i := 0; i < len(row); i++ {
			s += "|" + padding + row[i] + strings.Repeat(padding, widths[i]-runewidth.StringWidth(row[i])) + padding
		}
		s += "|\n"
	}
	return s
}

func buildTableLinks() string {
	var s string
	for _, v := range sortedDrivers() {
		s += fmt.Sprintf("[d-%s]: %s\n", v.Tag, v.URL)
	}
	return s
}

// decodeCommand decodes a command.
func decodeCommand(d ast.Decl) (string, []desc, bool, error) {
	f, ok := d.(*ast.FuncDecl)
	if !ok || !isCommand(f) {
		return "", nil, false, nil
	}
	switch section, descs, err := decodeCommandDoc(f); {
	case err != nil:
		return "", nil, false, err
	case !slices.Contains(sections, section):
		return "", nil, false, fmt.Errorf("meta command %s has invalid section name %q", f.Name, section)
	case len(descs) == 0:
		return "", nil, false, fmt.Errorf("meta command %s has no valid command descriptions", f.Name)
	default:
		return section, descs, true, nil
	}
}

// isCommand returns true if a meta command matches the signature for a command
// func.
func isCommand(f *ast.FuncDecl) bool {
	switch {
	case !unicode.IsUpper(rune(f.Name.String()[0])),
		f.Type.Params.NumFields() != 1,
		f.Type.Results.NumFields() != 1,
		fmt.Sprint(f.Type.Results.List[0].Type) != "error":
		return false
	}
	if e, ok := f.Type.Params.List[0].Type.(*ast.StarExpr); !ok || fmt.Sprint(e.X) != "Params" {
		return false
	}
	return true
}

// decodeCommandDoc decodes a meta command's doc comment.
func decodeCommandDoc(f *ast.FuncDecl) (string, []desc, error) {
	name, doc := f.Name.String()+" is a ", f.Doc.Text()
	if !strings.HasPrefix(doc, name) {
		return "", nil, fmt.Errorf("meta command %s doc comment does not start with %q", f.Name, name)
	}
	i := strings.Index(doc, "meta command (")
	if i == -1 {
		return "", nil, fmt.Errorf("meta command %s doc comment missing %q", f.Name, "meta command (")
	}
	section := strings.TrimSpace(doc[len(name):i])
	if i = strings.Index(doc, "Descs:\n\n"); i == -1 {
		return "", nil, fmt.Errorf("meta command %s doc comment missing %q", f.Name, "Descs:")
	}
	descs, err := decodeCommandDescs(f.Name.String(), doc[i+len("Descs:\n\n"):])
	if err != nil {
		return "", nil, fmt.Errorf("meta command %s has invalid desc: %w", f.Name, err)
	}
	return section, descs, nil
}

// decodeCommandDescs reads the Descs section of the doc comment of the meta
// command funcName, one description to a line.
func decodeCommandDescs(funcName string, doc string) ([]desc, error) {
	s := bufio.NewScanner(strings.NewReader(doc))
	var descs []desc
	var alias string
	for i := 0; s.Scan(); i++ {
		line := s.Text()
		if !strings.HasPrefix(line, "\t") {
			return nil, fmt.Errorf("line %d does not start with \\t", i+1)
		}
		v := strings.Split(line[1:], "\t")
		switch {
		case len(v) == 0:
			return nil, fmt.Errorf("line %d is invalid", i+1)
		case len(v[0]) == 0:
			return nil, fmt.Errorf("line %d has invalid name", i+1)
		}
		descs = append(descs, newDesc(funcName, alias, v))
		if alias == "" {
			alias = descs[0].Name
		}
	}
	return descs, nil
}

// firstOrder names the drivers that come first in the README table, in order,
// by tag. The other drivers follow them, in the order of their descriptions.
var firstOrder = []string{
	"pgx",
	"mysql",
	"sqlserver",
	"oracle",
	"sqlite3",
	"duckdb",
}

// sections are the section names for meta commands.
var sections = []string{
	"General",
	"Help",
	"Connection",
	"Query Execute",
	"Query View",
	"Query Buffer",
	"Informational",
	"Settings",
	"Input/Output",
	"Control/Conditional",
	"Transaction",
	"Operating System/Environment",
}

// regexps.
var (
	buildRE = regexp.MustCompile(`(?m)^Build:\s+(.*)$`)
	tagsRE  = regexp.MustCompile(`(?m)^Tags:\s+(.*)$`)
	dirRE   = regexp.MustCompile(`^([^/]+)/([^\./]+)\.go$`)
)

const (
	driverTableStart = "<!-- DRIVER DETAILS START -->"
	driverTableEnd   = "<!-- DRIVER DETAILS END -->"
)

const descsTpl = `package metacmd

// Code generated by gen.go. DO NOT EDIT.

import (
	"github.com/xo/usql/text"
)

// sections are the command description sections.
var sections = []string{
	%s
}

// descs are the command descriptions.
var descs [][]desc

// cmds are the command lookup map.
var cmds map[string]func(*Params) error

func init() {
	descs = [][]desc{
		%s
	}
	cmds = make(map[string]func(*Params) error)
	for i := range sections {
		for _, desc := range descs[i] {
			for _, n := range desc.Names() {
				cmds[n] = desc.Func
			}
		}
	}
}
`

const helpTpl = `package help

// Code generated by gen.go. DO NOT EDIT.

import (
	"github.com/xo/usql/text"
)

// sections are the sections of the help, with their commands, in the order
// of the help.
var sections = []Section{
	%s
}
`

const internalFeatureGo = `//go:build %s
package internal

// Code generated by gen.go. DO NOT EDIT.

import (
       _ %q // %s
)`

const internalGo = `// Package internal links the drivers and the features of a build of usql,
// each through a file that gen.go writes with its build constraint. It also
// says which drivers usql knows.
package internal

// Code generated by gen.go. DO NOT EDIT.

// KnownBuildTags returns the name that each driver registers under, keyed by
// its build tag. A driver with more than one tag has an entry for each.
func KnownBuildTags() map[string]string{
	return map[string]string{%s
	}
}

// TagOnlyDrivers returns the drivers that a build links only when it names
// their tag, each with the drivers that it replaces in that build. dburl
// defines the scheme of such a driver only under the same tag.
func TagOnlyDrivers() map[string][]string{
	return map[string][]string{%s
	}
}

// OptInDrivers returns the drivers that a build links only when it names
// their tag, keyed by the tag, each with the date on which it leaves usql.
// They replace no other driver, and they are in KnownBuildTags.
func OptInDrivers() map[string]string{
	return map[string]string{%s
	}
}`

const licenseTextGo = `package text

// Code generated by gen.go. DO NOT EDIT.

// License contains the license text for usql.
const License = ` + "`%s`" + `
`

const license = `The MIT License (MIT)

Copyright (c) %d-%d %s

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.`
