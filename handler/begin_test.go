package handler

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/xo/usql/text"
)

// TestBeginReadOnly refuses \begin -read-only on SQLite, whose driver would
// begin a transaction that writes. A driver that honors it begins a
// transaction in which a write fails.
func TestBeginReadOnly(t *testing.T) {
	h, _, _ := newConfigHandler(t)
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "b.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	if !sqliteIgnoresReadOnly {
		if err := h.RunCommand(`create table t (a int)`); err != nil {
			t.Fatal(err)
		}
		if err := h.RunCommand(`\begin -read-only`); err != nil {
			t.Fatal(err)
		}
		if err := h.RunCommand(`insert into t values (1)`); err == nil {
			t.Error("a write in a read-only transaction did not fail")
		}
		if err := h.RunCommand(`\rollback`); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := h.RunCommand(`\begin -read-only`); !errors.Is(err, text.ErrReadOnlyNotSupported) {
		t.Errorf("\\begin -read-only = %v, want %v", err, text.ErrReadOnlyNotSupported)
	}
	if h.tx != nil {
		t.Error("a transaction began, want none")
	}
	// a transaction that writes still begins
	if err := h.RunCommand(`\begin`); err != nil {
		t.Fatal(err)
	}
	if err := h.RunCommand(`\rollback`); err != nil {
		t.Fatal(err)
	}
}
