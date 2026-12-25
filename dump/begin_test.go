package dump

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"testing"

	"github.com/xo/dbimp"
)

// TestBegin checks which transaction a dump begins, and that only a driver
// that refuses every transaction makes the error ErrNoTransactions.
func TestBegin(t *testing.T) {
	errLost := errors.New("connection lost")
	noTx := fmt.Errorf("beginning a transaction: %w", dbimp.ErrNotSupported)
	tests := []struct {
		name  string
		begin func(driver.TxOptions) error
		tries int
		noTx  bool
		err   error
	}{
		{"takes every transaction", func(driver.TxOptions) error { return nil }, 1, false, nil},
		{"takes only the default", func(opts driver.TxOptions) error {
			if opts.ReadOnly {
				return noTx
			}
			return nil
		}, 4, false, nil},
		{"has no transactions", func(driver.TxOptions) error { return noTx }, 4, true, ErrNoTransactions},
		{"fails at the default", func(opts driver.TxOptions) error {
			if opts.ReadOnly {
				return noTx
			}
			return errLost
		}, 4, false, errLost},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tries := 0
			db := sql.OpenDB(beginConnector(func(opts driver.TxOptions) error {
				tries++
				return test.begin(opts)
			}))
			defer db.Close()
			tx, err := Begin(t.Context(), db)
			switch {
			case !errors.Is(err, test.err):
				t.Fatalf("expected error %v, got: %v", test.err, err)
			case errors.Is(err, ErrNoTransactions) != test.noTx:
				t.Fatalf("expected ErrNoTransactions to be %t, got: %v", test.noTx, err)
			case tries != test.tries:
				t.Errorf("expected %d tries, got: %d", test.tries, tries)
			}
			if tx != nil {
				_ = tx.Rollback()
			}
		})
	}
}

// beginConnector opens connections that call it to begin a transaction.
type beginConnector func(driver.TxOptions) error

// Connect satisfies the driver.Connector interface.
func (c beginConnector) Connect(context.Context) (driver.Conn, error) {
	return beginConn{begin: c}, nil
}

// Driver satisfies the driver.Connector interface.
func (beginConnector) Driver() driver.Driver {
	return nil
}

// beginConn is a connection of beginConnector.
type beginConn struct {
	seriesConn
	begin beginConnector
}

// BeginTx satisfies the driver.ConnBeginTx interface.
func (c beginConn) BeginTx(_ context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if err := c.begin(opts); err != nil {
		return nil, err
	}
	return beginTx{}, nil
}

// beginTx is a transaction of beginConn.
type beginTx struct{}

// Commit satisfies the driver.Tx interface.
func (beginTx) Commit() error {
	return nil
}

// Rollback satisfies the driver.Tx interface.
func (beginTx) Rollback() error {
	return nil
}
