package duckdb

import (
	"database/sql"
	"testing"

	"github.com/xo/tblfmt"
)

// TestDecimal writes a DECIMAL with every digit of its scale, as psql writes
// a numeric, where the driver writes 4.50 as 4.5.
func TestDecimal(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(`select 4.50::decimal(8,2), 4.5::decimal(8,3), 100::decimal(10,0), -0.05::decimal(4,2), 0::decimal(5,2), 123456789012345678901234567.890::decimal(38,3), null::decimal(5,2), 'a'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols, err := rows.ColumnTypes()
	if err != nil {
		t.Fatal(err)
	}
	dests := make([]any, len(cols))
	for i, col := range cols {
		if dests[i], err = dest(col); err != nil {
			t.Fatal(err)
		}
	}
	if !rows.Next() {
		t.Fatalf("no row: %v", rows.Err())
	}
	if err := rows.Scan(dests...); err != nil {
		t.Fatal(err)
	}
	vals, err := tblfmt.NewEscapeFormatter().Format(dests)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"4.50", "4.500", "100", "-0.05", "0.00", "123456789012345678901234567.890", "", "a"}
	for i, v := range vals {
		var got string
		if v != nil {
			got = string(v.Buf)
		}
		if got != want[i] {
			t.Errorf("column %d = %q, want %q", i+1, got, want[i])
		}
	}
}
