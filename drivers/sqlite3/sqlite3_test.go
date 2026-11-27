package sqlite3

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/xo/dburl"
	"github.com/xo/usql/drivers"
)

// TestTransaction checks that the state of a transaction comes from SQLite,
// so that the %x of the prompt shows a transaction that BEGIN starts.
func TestTransaction(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "tx.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := drivers.NewSession(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	u := &dburl.URL{SchemeName: "sqlite3"}
	for _, test := range []struct {
		stmt string
		want drivers.TxStatus
	}{
		{"", drivers.TxIdle},
		{"begin", drivers.TxActive},
		{"create table t (a int)", drivers.TxActive},
		{"commit", drivers.TxIdle},
	} {
		if test.stmt != "" {
			if _, err := conn.ExecContext(ctx, test.stmt); err != nil {
				t.Fatalf("%s: %v", test.stmt, err)
			}
		}
		if got := drivers.Transaction(u, conn); got != test.want {
			t.Errorf("after %q: Transaction = %q, want %q", test.stmt, got, test.want)
		}
	}
}
