package sqlserver

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/microsoft/go-mssqldb/msdsn"
	"github.com/xo/tblfmt"
	"github.com/xo/usql/drivers"
)

// TestUniqueIdentifier checks that a uniqueidentifier prints in lower case,
// as a uuid of PostgreSQL does, with its bytes in the order that SQL Server's
// own text shows.
func TestUniqueIdentifier(t *testing.T) {
	t.Parallel()
	// the bytes that SQL Server sends for 47EB423E-F36B-1410-8944-00F8E7EB68FD
	raw := []byte{0x3e, 0x42, 0xeb, 0x47, 0x6b, 0xf3, 0x10, 0x14, 0x89, 0x44, 0x00, 0xf8, 0xe7, 0xeb, 0x68, 0xfd}
	const exp = "47eb423e-f36b-1410-8944-00f8e7eb68fd"
	var u uniqueIdentifier
	if err := u.Scan(raw); err != nil {
		t.Fatal(err)
	}
	if got := u.String(); got != exp {
		t.Errorf("expected %s, got: %s", exp, got)
	}
	// tblfmt prints the value, and a null, through sql.Null
	var n sql.Null[uniqueIdentifier]
	if err := n.Scan(raw); err != nil {
		t.Fatal(err)
	}
	vals, err := tblfmt.NewEscapeFormatter().Format([]any{&u, &n, &sql.Null[uniqueIdentifier]{}})
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range vals[:2] {
		if got := string(bytes.TrimSpace(v.Buf)); got != exp {
			t.Errorf("value %d: expected %s, got: %s", i, exp, got)
		}
	}
	if vals[2] != nil {
		t.Errorf("expected a null, got: %q", vals[2].Buf)
	}
}

// TestErrorMessage checks that an error that does not come from the server
// keeps its whole message. A dump of a geography value once printed only
// "sqlserver: value does not fit its type", because the message was cut at
// the last "sqlserver:", which dbmeta's text holds as the name of the target.
func TestErrorMessage(t *testing.T) {
	t.Parallel()
	err := fmt.Errorf("dumping the rows of hr.departments: the column office_location of row 1: text with a NUL has no literal in sqlserver: %w", errors.New("value does not fit its type"))
	const exp = "sqlserver: dumping the rows of hr.departments: the column office_location of row 1: text with a NUL has no literal in sqlserver: value does not fit its type"
	if got := drivers.WrapErr("sqlserver", err).Error(); got != exp {
		t.Errorf("expected %q, got: %q", exp, got)
	}
}

// TestMessages checks that the logger gives a message to the collector of the
// statement that it came from, and drops every other text.
func TestMessages(t *testing.T) {
	t.Parallel()
	hook := drivers.Available()["sqlserver"].Messages
	one, readOne := hook(t.Context(), nil, "PRINT")
	two, readTwo := hook(t.Context(), nil, "PRINT")
	var l messageLogger
	l.Log(one, msdsn.LogMessages, "one")
	l.Log(two, msdsn.LogMessages, "two")
	l.Log(one, msdsn.LogErrors, "an error")
	l.Log(context.Background(), msdsn.LogMessages, "a login")
	l.Log(one, msdsn.LogMessages, "one again")
	if got, exp := readOne(), []string{"one", "one again"}; !slices.Equal(got, exp) {
		t.Errorf("expected %q, got: %q", exp, got)
	}
	if got, exp := readTwo(), []string{"two"}; !slices.Equal(got, exp) {
		t.Errorf("expected %q, got: %q", exp, got)
	}
	if got := readOne(); len(got) != 0 {
		t.Errorf("a second read: expected no message, got: %q", got)
	}
}
