// Package duckdbwasm defines and registers usql's driver for DuckDB built for
// WebAssembly, for usql in a browser (W84). A build links it only when it
// names the tag duckdbwasm and is for GOOS=js, and then it takes the place of
// the duckdb driver. See tagOnlyDrivers in gen.go.
//
// The package also builds for other targets, where wazero runs DuckDB inside
// usql, so that go vet and go test reach it.
//
// See: https://github.com/xo/duckdbwasm
package duckdbwasm

import (
	"errors"

	"github.com/xo/duckdbwasm" // DRIVER
	"github.com/xo/usql/drivers"
)

func init() {
	// the error writes \errverbose itself, and says whether a credential was
	// refused, so usql needs no hook for either. DuckDB returns a DECIMAL as
	// a string, so usql needs no hook to scan one.
	drivers.Register("duckdbwasm", drivers.Driver{
		Err: func(err error) (string, string) {
			var e *duckdbwasm.Error
			if errors.As(err, &e) {
				return e.Kind.Name(), e.Message
			}
			return "", err.Error()
		},
		// DuckDB is in autocommit mode outside a transaction
		TxStatus: func(driverConn any) drivers.TxStatus {
			conn, ok := driverConn.(*duckdbwasm.Conn)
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
