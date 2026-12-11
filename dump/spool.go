package dump

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"time"

	"github.com/xo/usql/env"
)

// Waits are the pauses before each new try of a dump that failed while it
// read the database. Oracle refuses a read-only transaction that reads a table
// made a few seconds before it started, with ORA-01466, and a new transaction
// a little later reads it.
var Waits = []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}

// retryError is an error that a new try of the dump can avoid.
type retryError struct {
	err error
}

// Error satisfies the error interface.
func (e retryError) Error() string {
	return e.err.Error()
}

// Unwrap returns the error.
func (e retryError) Unwrap() error {
	return e.err
}

// Retryable marks err as an error that a new try of the dump, in a new
// transaction, can avoid. It returns nil for nil.
func Retryable(err error) error {
	if err == nil {
		return nil
	}
	return retryError{err}
}

// Spool runs write against a temporary file, and copies the file to w only
// when write succeeds, so that w gets a complete script or nothing. When write
// fails with an error that Retryable marked, Spool calls again with the error
// and the pause, waits, and runs write again from an empty file, once for each
// pause of waits. The file can be read by its owner only, because it holds the
// rows of the database, and Spool removes it.
func Spool(ctx context.Context, w io.Writer, waits []time.Duration, write func(io.Writer) error, again func(error, time.Duration)) error {
	sp, err := newSpool()
	if err != nil {
		return err
	}
	defer sp.remove()
	for i := 0; ; i++ {
		err := write(sp)
		if err == nil {
			break
		}
		var re retryError
		if i == len(waits) || !errors.As(err, &re) {
			return err
		}
		if again != nil {
			again(re.err, waits[i])
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waits[i]):
		}
		if err := sp.reset(); err != nil {
			return err
		}
	}
	r, err := sp.reader()
	if err != nil {
		return err
	}
	_, err = io.Copy(w, r)
	return err
}

// spool holds a dump until it is complete.
type spool interface {
	io.Writer
	// reset empties the spool.
	reset() error
	// reader returns the dump from its start.
	reader() (io.Reader, error)
	// remove throws the spool away.
	remove()
}

// newSpool returns a temporary file, or a buffer in memory where usql does
// not reach the files of the process, such as in a browser.
func newSpool() (spool, error) {
	if !env.ProcessFiles() {
		return new(memSpool), nil
	}
	f, err := os.CreateTemp("", "usql-dump-*.sql")
	if err != nil {
		return nil, err
	}
	return fileSpool{f}, nil
}

// fileSpool is a spool in a temporary file.
type fileSpool struct {
	*os.File
}

// reset satisfies spool.
func (f fileSpool) reset() error {
	if err := f.Truncate(0); err != nil {
		return err
	}
	_, err := f.Seek(0, io.SeekStart)
	return err
}

// reader satisfies spool.
func (f fileSpool) reader() (io.Reader, error) {
	_, err := f.Seek(0, io.SeekStart)
	return f.File, err
}

// remove satisfies spool.
func (f fileSpool) remove() {
	_ = f.Close()
	_ = os.Remove(f.Name())
}

// memSpool is a spool in memory.
type memSpool struct {
	bytes.Buffer
}

// reset satisfies spool.
func (m *memSpool) reset() error {
	m.Reset()
	return nil
}

// reader satisfies spool.
func (m *memSpool) reader() (io.Reader, error) {
	return &m.Buffer, nil
}

// remove satisfies spool.
func (m *memSpool) remove() {
	m.Reset()
}
