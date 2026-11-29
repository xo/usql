//go:build !sqlite3wasm

package handler

import (
	"time"

	_ "github.com/xo/usql/drivers/moderncsqlite"
)

// The SQLite driver that the tests open, and what it does where SQLite
// drivers differ. The build tag sqlite3wasm replaces them (W84).
const (
	// sqliteScheme is the scheme of the driver.
	sqliteScheme = "moderncsqlite"
	// sqliteIgnoresReadOnly is true when the driver begins a transaction
	// that writes when it is asked for one that only reads.
	sqliteIgnoresReadOnly = true
	// sqliteErrVerbose is what \errverbose writes after a select from the
	// table nope, which does not exist.
	sqliteErrVerbose = "ERROR:  1: no such table: nope\nDETAIL:  Generic error (SQLITE_ERROR)\n"
)

// sqliteZone is the zone in which the driver reads a time with no offset.
var sqliteZone = time.Local
