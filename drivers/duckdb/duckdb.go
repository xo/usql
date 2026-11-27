// Package duckdb defines and registers usql's DuckDB driver. Requires CGO.
//
// Build: !(linux && arm)
//
// See: https://github.com/duckdb/duckdb-go
package duckdb

import (
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"reflect"

	"github.com/duckdb/duckdb-go/v2" // DRIVER
	"github.com/xo/usql/drivers"
)

func init() {
	drivers.Register("duckdb", drivers.Driver{
		ColumnTypes: dest,
	})
}

// decimalType is the type that the driver scans a DECIMAL into.
var decimalType = reflect.TypeFor[duckdb.Decimal]()

// dest returns a new scan destination for a value of col. It satisfies the
// ColumnTypes field of drivers.Driver. A DECIMAL scans into a decimal, and
// any other column scans into a *any.
func dest(col *sql.ColumnType) (any, error) {
	if col.ScanType() == decimalType {
		return new(sql.Null[decimal]), nil
	}
	return new(any), nil
}

// errNotDecimal is the error of a decimal that scans a value that is not a
// duckdb.Decimal.
var errNotDecimal = errors.New("not a DuckDB decimal")

// decimal is a DECIMAL of DuckDB. The driver writes a duckdb.Decimal without
// the zeros at the end of its scale, as 4.5 for 4.50. decimal gives its digits
// and its scale to tblfmt, which writes 4.50, as psql writes a numeric.
type decimal struct {
	v duckdb.Decimal
}

// Scan satisfies the [database/sql.Scanner] interface.
func (d *decimal) Scan(src any) error {
	v, ok := src.(duckdb.Decimal)
	if !ok {
		return fmt.Errorf("scanning %T: %w", src, errNotDecimal)
	}
	d.v = v
	return nil
}

// Decompose returns the digits of d and its exponent, as the decimal
// interface of [database/sql] gives them. tblfmt reads a decimal by it.
func (d decimal) Decompose(buf []byte) (form byte, negative bool, coefficient []byte, exponent int32) {
	value := d.v.Value
	if value == nil {
		value = new(big.Int)
	}
	coefficient = append(buf[:0], new(big.Int).Abs(value).Bytes()...)
	return 0, value.Sign() < 0, coefficient, -int32(d.v.Scale)
}
