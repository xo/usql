package pgshared

import (
	"errors"
	"testing"

	"github.com/xo/usql/drivers"
)

// TestCopyFromStdin checks which statements read their rows from the
// client. Only COPY ... FROM STDIN does. STDIN in a name, a string or a
// comment does not count, and neither does a copy to STDOUT or from a file.
func TestCopyFromStdin(t *testing.T) {
	tests := []struct {
		sqlstr string
		want   bool
		err    error
	}{
		{"COPY public.t (a, b) FROM stdin;", true, nil},
		{"copy t from stdin", true, nil},
		{"COPY t FROM STDIN WITH (FORMAT csv, HEADER true);", true, nil},
		{"COPY t FROM STDIN CSV HEADER;", true, nil},
		{"copy t from stdin where a > 1;", true, nil},
		{"/* load */ -- the rows\ncopy t from stdin;", true, nil},
		{`copy "from" from stdin;`, true, nil},
		{"copy t from stdin; -- the rows follow", true, nil},
		{"copy t to stdout;", false, nil},
		{"copy (select * from stdin) to stdout;", false, nil},
		{"copy t from '/tmp/stdin';", false, nil},
		{"copy t from program 'cat stdin';", false, nil},
		{"select 'copy t from stdin';", false, nil},
		{"select 1 -- copy t from stdin\n;", false, nil},
		{"insert into stdin values (1);", false, nil},
		{"select 1;", false, nil},
		{"select 1; copy t from stdin;", true, drivers.ErrCopyFromStdinNotAlone},
		{"copy t from stdin; copy u from stdin;", true, drivers.ErrCopyFromStdinNotAlone},
	}
	for _, test := range tests {
		got, err := CopyFromStdin(test.sqlstr)
		if got != test.want || !errors.Is(err, test.err) {
			t.Errorf("CopyFromStdin(%q) = %t, %v, want %t, %v", test.sqlstr, got, err, test.want, test.err)
		}
	}
}
