// Command usql is the universal command-line interface for SQL databases.
//
//go:debug x509negativeserial=1
package main

//go:generate go run gen.go

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/xo/rline"
	"github.com/xo/usql/drivers"
	"github.com/xo/usql/handler"
	"github.com/xo/usql/internal"
	"github.com/xo/usql/text"
)

func main() {
	// get available drivers and known build tags
	available, known := drivers.Available(), internal.KnownBuildTags()
	// report if database is supported
	if len(os.Args) == 2 &&
		strings.HasPrefix(os.Args[1], "--has-") &&
		strings.HasSuffix(os.Args[1], "-support") {
		n := os.Args[1][6 : len(os.Args[1])-8]
		if v, ok := known[n]; ok {
			n = v
		}
		var out int
		if _, ok := available[n]; ok {
			out = 1
		}
		fmt.Fprint(os.Stdout, out)
		return
	}
	// run
	if err := New(os.Args).ExecuteContext(context.Background()); err != nil && err != io.EOF && !errors.Is(err, rline.ErrInterrupted) {
		var he *handler.Error
		if !errors.As(err, &he) {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
		var e *drivers.Error
		if errors.As(err, &e) && e.Err == text.ErrDriverNotAvailable {
			// the hint is for a driver that usql knows and that this build
			// left out
			m := make(map[string]string, len(known))
			for k, v := range known {
				m[v] = k
			}
			if tag, ok := m[e.Driver]; ok {
				// a version with a -, such as 0.0.0-dev or the pseudo-version
				// of a build in a checkout of git, is not a release
				rev := "latest"
				if strings.Contains(text.CommandVersion, "-") {
					rev = "main"
				}
				// a build with no tags leaves out an opt-in driver, so the
				// hint names its tag
				if _, optIn := internal.OptInDrivers()[tag]; optIn {
					fmt.Fprintf(os.Stderr, text.GoInstallOptInHint, tag, tag, rev)
				} else {
					fmt.Fprintf(os.Stderr, text.GoInstallHint, tag, rev)
				}
			}
		}
		if IsUsageError(err) {
			fmt.Fprintln(os.Stderr, text.CommandHelpHint)
		}
		code := 1
		var ee *exitError
		if errors.As(err, &ee) {
			code = ee.code
		}
		os.Exit(code)
	}
}
