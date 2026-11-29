package feed

import (
	"errors"
	"io"
	"strings"
)

// CopyEnd is the line that ends the rows of a COPY ... FROM STDIN in the
// input, as psql reads them.
const CopyEnd = `\.`

// CopyData reads the rows of a COPY ... FROM STDIN from the input that holds
// the statement, as psql reads them. The rows are the lines after the line
// of the statement, up to a line that holds only \. or the end of the input.
// The rows are not parsed, and the line \. is not part of them.
//
// A CopyData does nothing to its Source until the first Read or Drain, so a
// driver can take one for a statement that turns out to read no rows. The
// rest of the line of the statement, after the statement, is not a row. Close
// gives it back to the Source, which parses it after the rows.
//
// A CopyData from NewCopyData has no Source. It reads every row from its
// read function.
type CopyData struct {
	s    *Source
	read func() (string, error)

	// text is the text that the rows are cut from. It points to the text of
	// s, or to own when there is no Source.
	text *string
	own  string
	// started is set at the first Read or Drain. rest is the text after the
	// statement on its line.
	started bool
	rest    string
	// row is what is left of the current row, with its line end.
	row string
	// done is set at the line \. or at the end of the input.
	done bool
	err  error
}

// CopyData returns a reader of the rows of a COPY ... FROM STDIN that was the
// last item that Next returned. Lines come from the text that is read and not
// fed yet, and then from read. When read is nil, they come from the reader of
// the source, with no prompt. read can return an entry of many lines, as a
// line editor does.
func (s *Source) CopyData(read func() (string, error)) *CopyData {
	if read == nil {
		read = func() (string, error) {
			return s.r.ReadLine("")
		}
	}
	return &CopyData{s: s, read: read, text: &s.text}
}

// NewCopyData returns a reader of the rows of a COPY ... FROM STDIN that
// reads every row from read, and no line from the input that holds the
// statement. That input is left as it was. psql reads the rows of a COPY in
// the text of -c in this way, from its standard input. When read returns an
// entry of many lines, the lines after the line \. are dropped.
func NewCopyData(read func() (string, error)) *CopyData {
	c := &CopyData{read: read, started: true}
	c.text = &c.own
	return c
}

// start takes the rest of the line of the statement out of the text, so
// that the rows start on the next line. The items that were parsed after the
// statement are dropped, and are parsed again after the rows.
func (c *CopyData) start() {
	if c.started {
		return
	}
	c.started = true
	s := c.s
	s.queue = nil
	c.rest, s.text, _ = strings.Cut(s.text, "\n")
	s.grown = false
}

// Read reads the rows. It returns io.EOF after the line \. or at the end of
// the input.
func (c *CopyData) Read(p []byte) (int, error) {
	c.start()
	if c.row == "" {
		if err := c.next(); err != nil {
			return 0, err
		}
	}
	n := copy(p, c.row)
	c.row = c.row[n:]
	return n, nil
}

// next reads the next row into c.row.
func (c *CopyData) next() error {
	switch {
	case c.err != nil:
		return c.err
	case c.done:
		return io.EOF
	}
	for *c.text == "" {
		line, err := c.read()
		switch {
		case errors.Is(err, io.EOF):
			c.done = true
			return io.EOF
		case err != nil:
			c.err = err
			return err
		}
		if c.s != nil {
			c.s.line += strings.Count(line, "\n") + 1
		}
		*c.text = line + "\n"
	}
	line, rest, _ := strings.Cut(*c.text, "\n")
	*c.text = rest
	if line == CopyEnd {
		c.done = true
		return io.EOF
	}
	c.row = line + "\n"
	return nil
}

// Drain reads and drops the rows that are not read yet, up to the line \. or
// the end of the input, so that they are not parsed as statements. It returns
// the error of the read, if any.
func (c *CopyData) Drain() error {
	c.start()
	c.row = ""
	for {
		switch err := c.next(); {
		case errors.Is(err, io.EOF):
			return nil
		case err != nil:
			return err
		}
	}
}

// Close gives the rest of the line of the statement back to the source, so
// that it is parsed after the rows. It reads no rows.
func (c *CopyData) Close() error {
	if !c.started || c.s == nil {
		return nil
	}
	if strings.TrimSpace(c.rest) != "" {
		c.s.text = c.rest + "\n" + c.s.text
	}
	c.rest = ""
	return nil
}
