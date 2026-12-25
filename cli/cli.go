// Package cli is the command usql. The command at the root of the repository
// calls [Main] with the arguments, the streams and the environment of its
// process. Another program calls Main to run usql inside itself, such as the
// hail shell of the demo of usql.app, which runs in a browser (D9).
//
// usql keeps its settings, its variables and its environment in the process,
// so only one call of Main runs at a time.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/xo/rline"
	"github.com/xo/usql/drivers"
	"github.com/xo/usql/env"
	"github.com/xo/usql/handler"
	"github.com/xo/usql/internal"
	"github.com/xo/usql/text"
)

// Config is what one run of usql takes from its caller. A field that is not
// set takes the value of the process.
type Config struct {
	// Args is the command line, with the name of the program first.
	Args []string
	// Stdin, Stdout and Stderr are the standard input, output and error.
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	// Terminal is the terminal that usql edits lines on and writes its
	// results to, where no file descriptor reaches a terminal, such as a
	// page in a browser. usql then reads its input from Terminal and not
	// from Stdin, and is interactive unless the command line gives -c, -f or
	// --dump. Errors still go to Stderr.
	Terminal rline.Terminal
	// Dir is the working directory, which a relative path starts from.
	Dir string
	// Env is the environment, as NAME=value strings. When it is not nil,
	// Main replaces the environment of the process with Env while usql
	// runs, and puts the old environment back when usql ends.
	Env []string
	// Files is the file system that usql reads and writes, such as the
	// files of \i, \o and \w, config.yaml and init.sql. When it is nil,
	// usql uses the files of the process. A Files of the caller holds no
	// history file, because the line editor writes it through the os
	// package.
	Files env.Files
	// Runner runs the shell of \!, of a backtick and of \o |, the pager, the
	// editor and the password command. When it is nil, usql runs the programs of
	// the process. They get Stdin, Stdout and Stderr.
	Runner env.Runner
}

// Main runs usql as the command usql does, and returns its exit status.
func Main(ctx context.Context, cfg Config) int {
	cfg = cfg.withDefaults()
	env.SetFiles(cfg.Files)
	env.SetRunner(cfg.Runner)
	env.SetStdio(cfg.Stdin, cfg.Stdout, cfg.Stderr)
	defer func() {
		env.SetFiles(nil)
		env.SetRunner(nil)
		env.SetStdio(nil, nil, nil)
	}()
	if cfg.Env != nil {
		defer setEnviron(os.Environ())
		setEnviron(cfg.Env)
	}
	if cfg.Env != nil || cfg.Runner != nil {
		env.Reset()
	}
	// get available drivers and known build tags
	available, known := drivers.Available(), internal.KnownBuildTags()
	// report if database is supported
	if len(cfg.Args) == 2 &&
		strings.HasPrefix(cfg.Args[1], "--has-") &&
		strings.HasSuffix(cfg.Args[1], "-support") {
		n := cfg.Args[1][6 : len(cfg.Args[1])-8]
		if v, ok := known[n]; ok {
			n = v
		}
		var out int
		if _, ok := available[n]; ok {
			out = 1
		}
		fmt.Fprint(cfg.Stdout, out)
		return 0
	}
	err := newCommandLine(cfg).ExecuteContext(ctx)
	switch {
	case err == nil, err == io.EOF:
		return 0
	case errors.Is(err, rline.ErrInterrupted):
		// Ctrl-C at the password prompt of the connection, before anything
		// ran. A shell gives this status for a program that SIGINT ends, as
		// it ends psql there.
		return 130
	}
	var he *handler.Error
	if !errors.As(err, &he) {
		fmt.Fprintf(cfg.Stderr, "error: %v\n", err)
	}
	var e *drivers.Error
	if errors.As(err, &e) && e.Err == text.ErrDriverNotAvailable {
		// the hint is for a driver that usql knows and that this build left
		// out
		m := make(map[string]string, len(known))
		for k, v := range known {
			m[v] = k
		}
		if tag, ok := m[e.Driver]; ok {
			// a version with a -, such as 0.0.0-dev or the pseudo-version of a
			// build in a checkout of git, is not a release
			rev := "latest"
			if strings.Contains(text.CommandVersion, "-") {
				rev = "main"
			}
			// a build with no tags leaves out an opt-in driver, so the hint
			// names its tag
			if _, optIn := internal.OptInDrivers()[tag]; optIn {
				fmt.Fprintf(cfg.Stderr, text.GoInstallOptInHint, tag, tag, rev)
			} else {
				fmt.Fprintf(cfg.Stderr, text.GoInstallHint, tag, rev)
			}
		}
	}
	if isUsageError(err) {
		fmt.Fprintln(cfg.Stderr, text.CommandHelpHint)
	}
	var ee *exitError
	if errors.As(err, &ee) {
		return ee.code
	}
	return 1
}

// withDefaults returns cfg with the values of the process in the fields that
// are not set.
func (cfg Config) withDefaults() Config {
	if cfg.Args == nil {
		cfg.Args = os.Args
	}
	if cfg.Stdin == nil {
		cfg.Stdin = os.Stdin
	}
	if cfg.Stdout == nil {
		cfg.Stdout = os.Stdout
	}
	if cfg.Stderr == nil {
		cfg.Stderr = os.Stderr
	}
	return cfg
}

// setEnviron replaces the environment of the process with environ.
func setEnviron(environ []string) {
	os.Clearenv()
	for _, s := range environ {
		if name, value, ok := strings.Cut(s, "="); ok && name != "" {
			_ = os.Setenv(name, value)
		}
	}
}
