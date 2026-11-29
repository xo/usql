//go:build sqlite3wasm

package handler

import (
	"time"

	_ "github.com/xo/usql/drivers/sqlite3wasm"
)

// The SQLite driver that the tests open, and what it does where SQLite
// drivers differ. With the build tag sqlite3wasm, sqlite3wasm takes the place
// of moderncsqlite (W84). Its databases are in memory, so a test that names a
// file runs on a database that no other sql.DB sees.
const (
	// sqliteScheme is the scheme of the driver.
	sqliteScheme = "sqlite3wasm"
	// sqliteIgnoresReadOnly is true when the driver begins a transaction
	// that writes when it is asked for one that only reads. sqlite3wasm
	// sets PRAGMA query_only for a transaction that only reads.
	sqliteIgnoresReadOnly = false
	// sqliteErrVerbose is what \errverbose writes after a select from the
	// table nope, which does not exist. sqlite3wasm writes it itself.
	sqliteErrVerbose = "ERROR:  SQLITE_ERROR: no such table: nope\n"
)

// sqliteZone is the zone in which the driver reads a time with no offset.
var sqliteZone = time.UTC
