// Package moderncsqlite defines and registers usql's ModernC SQLite3 driver.
// Transpilation of SQLite3 to Go.
//
// See: https://gitlab.com/cznic/sqlite
package moderncsqlite

import (
	"errors"
	"regexp"
	"strconv"

	"github.com/xo/usql/drivers"
	"github.com/xo/usql/drivers/sqwire/sqshared"
	"modernc.org/sqlite" // DRIVER
)

// errorRE splits the text of an error of modernc.org/sqlite.
var errorRE = regexp.MustCompile(`^[^:]+: (.*) \(\d+\)$`)

func init() {
	drivers.Register("moderncsqlite", drivers.Driver{
		// modernc words an error as "SQL logic error: message (1)", where
		// go-sqlite3 says "message", so the code and the name of the code are
		// taken off the text, and the two drivers print the same
		Err: func(err error) (string, string) {
			var e *sqlite.Error
			if errors.As(err, &e) {
				msg := e.Error()
				if m := errorRE.FindStringSubmatch(msg); m != nil {
					msg = m[1]
				}
				return strconv.Itoa(e.Code()), msg
			}
			return "", err.Error()
		},
		// psql's layout, with the extended result code as the code, and its
		// name in DETAIL
		ErrVerbose: func(err error, _ string) string {
			var e *sqlite.Error
			if !errors.As(err, &e) {
				return ""
			}
			msg := e.Error()
			if m := errorRE.FindStringSubmatch(msg); m != nil {
				msg = m[1]
			}
			return drivers.Verbose(strconv.Itoa(e.Code()), msg, [2]string{"DETAIL", sqlite.ErrorCodeString[e.Code()]})
		},
		ConvertBytes: sqshared.ConvertBytes,
		// the driver begins a transaction that can write when ReadOnly is
		// set, so usql refuses the read-only transaction
		IgnoresReadOnly: true,
	})
}
