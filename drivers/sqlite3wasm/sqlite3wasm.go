// Package sqlite3wasm defines and registers usql's driver for SQLite built
// for WebAssembly, for usql in a browser (W84). A build links it only when it
// names the tag sqlite3wasm, and then it takes the place of the sqlite3 and
// moderncsqlite drivers. See tagOnlyDrivers in gen.go.
//
// In a build for GOOS=js the browser runs SQLite. On any other target wazero
// runs it inside usql, which is for tests only.
//
// See: https://github.com/xo/sqlite3wasm
package sqlite3wasm

import (
	"errors"
	"strconv"

	"github.com/xo/sqlite3wasm" // DRIVER
	"github.com/xo/usql/drivers"
	"github.com/xo/usql/drivers/sqwire/sqshared"
)

func init() {
	// the error writes \errverbose itself, and says whether a credential was
	// refused, so usql needs no hook for either
	drivers.Register("sqlite3wasm", drivers.Driver{
		Err: func(err error) (string, string) {
			var e *sqlite3wasm.Error
			if errors.As(err, &e) {
				return strconv.Itoa(int(e.Code)), e.Message
			}
			return "", err.Error()
		},
		ConvertBytes: sqshared.ConvertBytes,
		// SQLite is in autocommit mode outside a transaction
		TxStatus: func(driverConn any) drivers.TxStatus {
			conn, ok := driverConn.(*sqlite3wasm.Conn)
			switch {
			case !ok:
				return drivers.TxUnknown
			case conn.AutoCommit():
				return drivers.TxIdle
			}
			return drivers.TxActive
		},
	})
}
