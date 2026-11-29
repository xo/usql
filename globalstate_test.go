package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"maps"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xo/usql/internal"
)

// initState is the global process state as package initialization left it.
// Go initializes every imported package, and so every driver, before the
// variables of this package. So this variable sees what the init functions of
// the drivers did, before TestMain or any test changes anything.
var initState = readProcessState()

// exemption lets TestNoDriverWritesProcessState pass over one finding.
type exemption struct {
	// drivers are the scheme names of the drivers that cause the finding. Each
	// one must be an opt-in driver. The exemption holds only in a build that
	// links one of them, which is a build that names its tag.
	drivers []string
	// reason says why the finding is allowed, or what it waits for.
	reason string
}

// processStateExemptions lists the findings of TestNoDriverWritesProcessState
// that the test passes over. The key is the name of the finding, as the test
// prints it. Each entry needs a reason. An entry that the test no longer finds
// in a build that links its drivers is an error, so that it is removed.
//
// Only an opt-in driver can have an entry. The maintainer decided on
// 2026-11-29 that a driver that writes process state leaves the default build
// and becomes opt-in, and that it leaves usql on the date in optInDrivers of
// gen.go if its upstream does not fix it. So the default build needs no entry,
// and a build that names the tags of the opt-in drivers checks the entries.
//
// The csvq driver calls csvq.SetStdout in its init function. That sets where
// the csvq library writes its own output. It is state of that library, not of
// the process, so the test does not see it and it needs no entry.
var processStateExemptions = map[string]exemption{
	"log.SetFlags(16)": {
		drivers: []string{"voltdb"},
		reason: "github.com/VoltDB/voltdb-client-go/voltdbclient calls" +
			" log.SetFlags(log.Lshortfile) in init. This breaks rule 9 of AGENTS.md." +
			" Found on 2026-11-29. voltdb is opt-in until upstream fixes it",
	},
	"flag -hdb.protTrace": {
		drivers: []string{"hdb"},
		reason: "github.com/SAP/go-hdb/driver defines the flag on flag.CommandLine in init." +
			" usql does not parse its command line with the flag package, so the flag has no" +
			" effect. Found on 2026-11-29. saphana is opt-in until upstream fixes it",
	},
	"flag -hdb.sqlTrace": {
		drivers: []string{"hdb"},
		reason: "github.com/SAP/go-hdb/driver defines the flag on flag.CommandLine in init." +
			" usql does not parse its command line with the flag package, so the flag has no" +
			" effect. Found on 2026-11-29. saphana is opt-in until upstream fixes it",
	},
	"http.Handle /debug/requests": {
		drivers: []string{"flightsql", "ydb"},
		reason: "google.golang.org/grpc imports golang.org/x/net/trace, which adds the route" +
			" in init. The build tag grpcnotrace removes it. usql serves nothing from" +
			" http.DefaultServeMux. Found on 2026-11-29. flightsql and ydb are opt-in until" +
			" upstream fixes it",
	},
	"http.Handle /debug/events": {
		drivers: []string{"flightsql", "ydb"},
		reason: "google.golang.org/grpc imports golang.org/x/net/trace, which adds the route" +
			" in init. The build tag grpcnotrace removes it. usql serves nothing from" +
			" http.DefaultServeMux. Found on 2026-11-29. flightsql and ydb are opt-in until" +
			" upstream fixes it",
	},
	"http.Handle /debug/vars": {
		drivers: []string{"chai"},
		reason: "chai imports pebble, which imports github.com/prometheus/client_golang," +
			" which imports expvar. expvar adds the route in init. usql serves nothing from" +
			" http.DefaultServeMux. Found on 2026-11-29. chai is opt-in until upstream fixes it",
	},
}

// ownFlags are the flags that the tests of this package define. They are not
// a driver's.
var ownFlags = map[string]bool{
	// cli_test.go
	"update": true,
}

// debugRoutes are paths that a library registers on http.DefaultServeMux
// when it is imported.
var debugRoutes = []string{
	"/debug/pprof/",   // net/http/pprof
	"/debug/vars",     // expvar
	"/debug/requests", // golang.org/x/net/trace
	"/debug/events",   // golang.org/x/net/trace
}

// processState is the part of the global process state that the test can
// read cheaply and reliably.
type processState struct {
	slogHandler string
	slogDebug   bool
	slogInfo    bool

	logWriter io.Writer
	logFlags  int
	logPrefix string

	flags []string

	client    http.Client
	transport http.RoundTripper

	resolverPreferGo     bool
	resolverStrictErrors bool
	resolverDial         bool

	localIsUTC bool

	stdin  uintptr
	stdout uintptr
	stderr uintptr

	environ []string

	gcPercent   int
	memoryLimit int64

	routes map[string]string
}

// readProcessState reads the global process state.
func readProcessState() processState {
	ctx := context.Background()
	s := processState{
		slogHandler:          fmt.Sprintf("%T", slog.Default().Handler()),
		slogDebug:            slog.Default().Enabled(ctx, slog.LevelDebug),
		slogInfo:             slog.Default().Enabled(ctx, slog.LevelInfo),
		logWriter:            log.Writer(),
		logFlags:             log.Flags(),
		logPrefix:            log.Prefix(),
		client:               *http.DefaultClient,
		transport:            http.DefaultTransport,
		resolverPreferGo:     net.DefaultResolver.PreferGo,
		resolverStrictErrors: net.DefaultResolver.StrictErrors,
		resolverDial:         net.DefaultResolver.Dial != nil,
		localIsUTC:           time.Local == time.UTC,
		stdin:                os.Stdin.Fd(),
		stdout:               os.Stdout.Fd(),
		stderr:               os.Stderr.Fd(),
		environ:              os.Environ(),
		// a negative limit reads the limit without changing it
		memoryLimit: debug.SetMemoryLimit(-1),
		routes:      make(map[string]string),
	}
	// SetGCPercent is the only way to read the value, so set it back at once
	s.gcPercent = debug.SetGCPercent(100)
	debug.SetGCPercent(s.gcPercent)
	flag.VisitAll(func(f *flag.Flag) {
		s.flags = append(s.flags, f.Name)
	})
	for _, path := range debugRoutes {
		_, pattern := http.DefaultServeMux.Handler(httptest.NewRequest(http.MethodGet, path, nil))
		if pattern != "" {
			s.routes[path] = pattern
		}
	}
	return s
}

// TestNoDriverWritesProcessState holds rule 9 of AGENTS.md. A driver may
// register itself with database/sql and do nothing else. This test is the
// cheap version of W20. It reads the global process state after every package
// is initialized, and compares it with the state that Go starts with. The
// build that names no tag links every driver but the opt-in drivers, and finds
// nothing. A build that names the tags of the opt-in drivers checks the
// exemptions of processStateExemptions, as in:
//
//	go test -tags 'chai flightsql saphana voltdb ydb' -run TestNoDriverWritesProcessState .
//
// The test cannot see a call to signal.Notify, and it does not check
// rand.Seed, which does nothing since Go 1.24.
func TestNoDriverWritesProcessState(t *testing.T) {
	t.Parallel()
	s := initState
	found := make(map[string]string)
	report := func(name, format string, args ...any) {
		found[name] = fmt.Sprintf(format, args...)
	}
	if s.slogHandler != "*slog.defaultHandler" {
		report("slog.SetDefault", "the default slog handler is a %s", s.slogHandler)
	}
	if s.slogDebug || !s.slogInfo {
		report("slog.SetLogLoggerLevel", "the default slog logger has a level other than INFO")
	}
	if s.logWriter != os.Stderr {
		report("log.SetOutput", "the standard logger writes to a %T, not to os.Stderr", s.logWriter)
	}
	if s.logFlags != log.LstdFlags {
		// the value is in the name, so that an exemption covers one value only
		report(fmt.Sprintf("log.SetFlags(%d)", s.logFlags), "the standard logger has the flags %d, not %d",
			s.logFlags, log.LstdFlags)
	}
	if s.logPrefix != "" {
		report("log.SetPrefix", "the standard logger has the prefix %q", s.logPrefix)
	}
	for _, name := range s.flags {
		if !strings.HasPrefix(name, "test.") && !ownFlags[name] {
			report("flag -"+name, "flag.CommandLine holds the flag -%s", name)
		}
	}
	if c := s.client; c.Transport != nil || c.CheckRedirect != nil || c.Jar != nil || c.Timeout != 0 {
		report("http.DefaultClient", "http.DefaultClient is not an empty http.Client")
	}
	checkTransport(s.transport, report)
	if s.resolverPreferGo || s.resolverStrictErrors || s.resolverDial {
		report("net.DefaultResolver", "net.DefaultResolver is not an empty net.Resolver")
	}
	if s.localIsUTC {
		report("time.Local", "time.Local is time.UTC")
	}
	for _, fd := range []struct {
		name      string
		got, want uintptr
	}{{"os.Stdin", s.stdin, 0}, {"os.Stdout", s.stdout, 1}, {"os.Stderr", s.stderr, 2}} {
		if fd.got != fd.want {
			report(fd.name, "%s has the descriptor %d, not %d", fd.name, fd.got, fd.want)
		}
	}
	if diff := environDiff(t, s.environ); diff != "" {
		report("os.Setenv", "the environment differs from the one the process started with: %s", diff)
	}
	if want, ok := gcPercent(); ok && s.gcPercent != want {
		report("debug.SetGCPercent", "the GC percent is %d, not %d", s.gcPercent, want)
	}
	if _, ok := os.LookupEnv("GOMEMLIMIT"); !ok && s.memoryLimit != math.MaxInt64 {
		report("debug.SetMemoryLimit", "the memory limit is %d", s.memoryLimit)
	}
	for _, path := range slices.Sorted(maps.Keys(s.routes)) {
		report("http.Handle "+path, "http.DefaultServeMux serves %s with the pattern %s", path, s.routes[path])
	}
	optIn := make(map[string]bool)
	known := internal.KnownBuildTags()
	for tag := range internal.OptInDrivers() {
		optIn[known[tag]] = true
	}
	for _, name := range slices.Sorted(maps.Keys(processStateExemptions)) {
		for _, driver := range processStateExemptions[name].drivers {
			if !optIn[driver] {
				t.Errorf("processStateExemptions has an entry for %s that names the driver %s,"+
					" which is not opt-in. Only an opt-in driver can have an entry. See"+
					" optInDrivers in gen.go and rule 10 of AGENTS.md.", name, driver)
			}
		}
	}
	linked := linkedDrivers(t)
	applies := func(e exemption) bool {
		return slices.ContainsFunc(e.drivers, func(name string) bool {
			return slices.Contains(linked, name)
		})
	}
	for _, name := range slices.Sorted(maps.Keys(found)) {
		if e, ok := processStateExemptions[name]; ok && applies(e) {
			t.Logf("%s: %s. Exempt: %s", name, found[name], e.reason)
			continue
		}
		t.Errorf("%s: %s.\nA driver may register itself with database/sql and do nothing"+
			" else. Find the package whose init function does this. See rule 9 of AGENTS.md.", name, found[name])
	}
	for _, name := range slices.Sorted(maps.Keys(processStateExemptions)) {
		if _, ok := found[name]; !ok && applies(processStateExemptions[name]) {
			t.Errorf("processStateExemptions has an entry for %s, and this build links %v"+
				" without the finding. Remove the entry.", name, processStateExemptions[name].drivers)
		}
	}
}

// checkTransport reports a change to http.DefaultTransport. It compares the
// fields that the net/http package sets, and the TLS setting that turns off
// certificate checks.
func checkTransport(rt http.RoundTripper, report func(name, format string, args ...any)) {
	const name = "http.DefaultTransport"
	tr, ok := rt.(*http.Transport)
	if !ok {
		report(name, "http.DefaultTransport is a %T, not a *http.Transport", rt)
		return
	}
	switch {
	case tr.Proxy == nil || reflect.ValueOf(tr.Proxy).Pointer() != reflect.ValueOf(http.ProxyFromEnvironment).Pointer():
		report(name, "the proxy of http.DefaultTransport is not http.ProxyFromEnvironment")
	case tr.DialContext == nil || tr.Dial != nil || tr.DialTLSContext != nil || tr.DialTLS != nil:
		report(name, "http.DefaultTransport has a dial function that net/http did not set")
	case !tr.ForceAttemptHTTP2 || tr.MaxIdleConns != 100 || tr.IdleConnTimeout != 90*time.Second ||
		tr.TLSHandshakeTimeout != 10*time.Second || tr.ExpectContinueTimeout != time.Second:
		report(name, "a field of http.DefaultTransport has a value that net/http did not set")
	case tr.TLSClientConfig != nil && tr.TLSClientConfig.InsecureSkipVerify:
		report(name, "http.DefaultTransport does not check certificates")
	}
}

// environDiff compares the environment with the one that the kernel gave the
// process, and names each variable that differs. Only Linux shows the
// starting environment, in /proc/self/environ, so elsewhere it returns "".
func environDiff(t *testing.T, environ []string) string {
	t.Helper()
	if runtime.GOOS != "linux" {
		return ""
	}
	buf, err := os.ReadFile("/proc/self/environ")
	if err != nil {
		t.Logf("cannot read the starting environment: %v", err)
		return ""
	}
	start := make(map[string]int)
	for v := range bytes.SplitSeq(bytes.TrimSuffix(buf, []byte{0}), []byte{0}) {
		start[string(v)]++
	}
	now := make(map[string]int)
	for _, v := range environ {
		now[v]++
	}
	names := make(map[string]bool)
	for v := range start {
		if start[v] != now[v] {
			names[envName(v)] = true
		}
	}
	for v := range now {
		if start[v] != now[v] {
			names[envName(v)] = true
		}
	}
	return strings.Join(slices.Sorted(maps.Keys(names)), ", ")
}

// envName returns the name of an environment variable from its NAME=value
// form.
func envName(v string) string {
	name, _, _ := strings.Cut(v, "=")
	return name
}

// gcPercent returns the GC percent that the GOGC variable sets. It returns
// false when the value of GOGC is one the test does not read.
func gcPercent() (int, bool) {
	switch v := os.Getenv("GOGC"); v {
	case "":
		return 100, true
	case "off":
		return -1, true
	default:
		n, err := strconv.Atoi(v)
		return n, err == nil
	}
}
