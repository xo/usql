package feed

import (
	"errors"
	"io"
	"strings"
	"testing"
)

// copyScript is a script as pg_dump writes it, with rows that look like a
// statement and a meta command, and a statement after the COPY on its line.
const copyScript = "create table t (a int, b text);\n" +
	"copy t (a, b) from stdin; select 'rest';\n" +
	"1\tone\n" +
	"2\tselect 2;\n" +
	"3\t\\echo not a command\n" +
	"\\.\n" +
	"select 3;\n"

// feedCopy feeds every item of s, and reads the rows of each statement that
// starts with copy, as the handler does for a COPY ... FROM STDIN. It writes
// the rows as D:rows, between the items. With drain, it reads only the first
// byte of the rows, and drains the rest.
func feedCopy(t *testing.T, s *Source, read func() (string, error), drain bool) string {
	t.Helper()
	var v []string
	for {
		it, err := s.Next()
		if errors.Is(err, io.EOF) {
			return strings.Join(v, " | ")
		}
		if err != nil {
			t.Fatal(err)
		}
		v = append(v, summary([]Item{it}))
		if it.Kind != Statement || !strings.HasPrefix(it.Text, "copy") {
			continue
		}
		data := s.CopyData(read)
		var rows []byte
		if drain {
			rows = make([]byte, 1)
			if _, err := io.ReadFull(data, rows); err != nil {
				t.Fatal(err)
			}
			err = data.Drain()
		} else {
			rows, err = io.ReadAll(data)
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := data.Close(); err != nil {
			t.Fatal(err)
		}
		v = append(v, "D:"+string(rows))
	}
}

// TestCopyData checks that the rows of a COPY ... FROM STDIN are the lines
// after the line of the statement, up to the line \. or the end of the
// input. No row is parsed as a statement or a meta command, and the rest of
// the line of the statement runs after the rows.
func TestCopyData(t *testing.T) {
	t.Parallel()
	rows := "1\tone\n2\tselect 2;\n3\t\\echo not a command\n"
	after := "S:select 'rest'; | S:select 3;"
	tests := []struct {
		name  string
		src   string
		push  bool
		read  []string
		drain bool
		exp   string
	}{
		{
			name: "script",
			src:  copyScript,
			exp:  "S:create table t (a int, b text); | S:copy t (a, b) from stdin; | D:" + rows + " | " + after,
		},
		{
			// the whole text is parsed at once, and the items parsed after
			// the statement are dropped
			name: "pushed",
			src:  copyScript,
			push: true,
			exp:  "S:create table t (a int, b text); | S:copy t (a, b) from stdin; | D:" + rows + " | " + after,
		},
		{
			name:  "drained",
			src:   copyScript,
			drain: true,
			exp:   "S:create table t (a int, b text); | S:copy t (a, b) from stdin; | D:1 | " + after,
		},
		{
			// the rows end at the end of the input
			name: "no end",
			src:  "copy t from stdin;\n1\tone\nselect 2;\n",
			exp:  "S:copy t from stdin; | D:1\tone\nselect 2;\n",
		},
		{
			// only a line that holds \. and nothing else ends the rows
			name: "end alone",
			src:  "copy t from stdin;\n\\. \n \\.\n\\.x\n\\.\nselect 2;\n",
			exp:  "S:copy t from stdin; | D:\\. \n \\.\n\\.x\n | S:select 2;",
		},
		{
			name: "empty",
			src:  "copy t from stdin;\n\\.\nselect 2;\n",
			exp:  "S:copy t from stdin; | D: | S:select 2;",
		},
		{
			// a line editor hands back an entry of many lines
			name: "entries",
			src:  "copy t from stdin;\n",
			read: []string{"1\tone\n2\ttwo", "3\tthree", "\\.\nselect 4;"},
			exp:  "S:copy t from stdin; | D:1\tone\n2\ttwo\n3\tthree\n | S:select 4;",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			r := NewLines(strings.NewReader(test.src))
			if test.push {
				r = NewLines(strings.NewReader(""))
			}
			s, err := NewSource(r, Language(postgres, false), nil)
			if err != nil {
				t.Fatal(err)
			}
			if test.push {
				s.Push(test.src)
			}
			var read func() (string, error)
			if test.read != nil {
				e := entries(test.read)
				read = func() (string, error) { return e.ReadLine("") }
			}
			if got := feedCopy(t, s, read, test.drain); got != test.exp {
				t.Errorf("\n got: %q\nwant: %q", got, test.exp)
			}
		})
	}
}

// TestCopyDataUnread checks that a CopyData that is not read leaves the
// source as it was, as for a statement that the driver says reads no rows.
func TestCopyDataUnread(t *testing.T) {
	t.Parallel()
	s, err := NewSource(NewLines(strings.NewReader("select 1; select 2;\nselect 3;\n")), Language(postgres, false), nil)
	if err != nil {
		t.Fatal(err)
	}
	var v []string
	for {
		it, err := s.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		v = append(v, summary([]Item{it}))
		if err := s.CopyData(nil).Close(); err != nil {
			t.Fatal(err)
		}
	}
	if got, exp := strings.Join(v, " | "), "S:select 1; | S:select 2; | S:select 3;"; got != exp {
		t.Errorf("\n got: %q\nwant: %q", got, exp)
	}
}

// TestNewCopyData checks that a CopyData from NewCopyData reads its rows
// only from its read function, as the rows of a COPY in the text of -c come
// from the standard input. The text that holds the statement stays as it
// was, and its next line is a statement and not a row. The input after the
// line \. is not read.
func TestNewCopyData(t *testing.T) {
	t.Parallel()
	s, err := NewSource(NewLines(strings.NewReader("copy t from stdin; select 'rest';\nselect 3;\n")), Language(postgres, false), nil)
	if err != nil {
		t.Fatal(err)
	}
	stdin := entries{"1\tone", "2\tselect 2;", `\.`, "select 4;"}
	var v []string
	for {
		it, err := s.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		v = append(v, summary([]Item{it}))
		if !strings.HasPrefix(it.Text, "copy") {
			continue
		}
		data := NewCopyData(func() (string, error) { return stdin.ReadLine("") })
		rows, err := io.ReadAll(data)
		if err != nil {
			t.Fatal(err)
		}
		if err := data.Close(); err != nil {
			t.Fatal(err)
		}
		v = append(v, "D:"+string(rows))
	}
	if got, exp := strings.Join(v, " | "), "S:copy t from stdin; | D:1\tone\n2\tselect 2;\n | S:select 'rest'; | S:select 3;"; got != exp {
		t.Errorf("\n got: %q\nwant: %q", got, exp)
	}
	if got, exp := strings.Join(stdin, " | "), "select 4;"; got != exp {
		t.Errorf("unread input = %q, want %q", got, exp)
	}
}
