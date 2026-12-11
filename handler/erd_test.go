package handler

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// erdSchema makes the tables of the tests of \erd: two tables, a table that
// joins them with a composite primary key, and a key of a table to itself.
const erdSchema = `create table authors (
	id integer primary key,
	name varchar(40) not null,
	mentor_id integer references authors (id)
);
create table books (
	id integer primary key,
	title text not null
);
create table book_authors (
	book_id integer not null references books (id),
	author_id integer not null references authors,
	primary key (book_id, author_id)
);
create view book_titles as select title from books;
`

// TestERDSource checks that \erd source writes the source of the diagram of
// the tables of the database, read from dbmeta, in each syntax, and leaves out
// a view.
func TestERDSource(t *testing.T) {
	h, stdout, stderr := newChartHandler(t)
	if err := h.RunCommand(erdSchema); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if err := h.RunCommand(`\erd source`); err != nil {
		t.Fatalf("\\erd source: %v (stderr %q)", err, stderr.String())
	}
	want := `erDiagram
    authors {
        INTEGER id PK
        varchar(40) name
        INTEGER mentor_id FK
    }
    book_authors {
        INTEGER book_id PK, FK
        INTEGER author_id PK, FK
    }
    books {
        INTEGER id PK
        TEXT title
    }
    authors }o--o| authors : "mentor_id"
    book_authors }o--|| authors : "author_id"
    book_authors }o--|| books : "book_id"
`
	if got := stdout.String(); got != want {
		t.Errorf("\\erd source =\n%s\nwant:\n%s", got, want)
	}
	stdout.Reset()
	if err := h.RunCommand(`\erd syntax=dot source title=Library`); err != nil {
		t.Fatalf("\\erd syntax=dot source: %v (stderr %q)", err, stderr.String())
	}
	got := stdout.String()
	for _, s := range []string{
		`digraph erd {`,
		`label="Library"`,
		`<b>book_authors</b>`,
		`"authors":c3e:e -> "authors":c1w:w [arrowhead=teeodot`,
		`"book_authors":c2e:e -> "authors":c1w:w [arrowhead=teetee`,
		`"book_authors":c1e:e -> "books":c1w:w [arrowhead=teetee`,
	} {
		if !strings.Contains(got, s) {
			t.Errorf("\\erd syntax=dot source holds no %q:\n%s", s, got)
		}
	}
	if strings.Contains(got, "book_titles") {
		t.Errorf("\\erd syntax=dot source holds the view book_titles:\n%s", got)
	}
}

// TestERDFile checks that \erd file=NAME writes the diagram as SVG, as PNG
// for a name that ends in .png, and as its source with source, and that the
// message about the file comes only after the file is written.
func TestERDFile(t *testing.T) {
	h, stdout, stderr := newChartHandler(t)
	if err := h.RunCommand(erdSchema); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	tests := []struct {
		args string
		name string
		want []byte
	}{
		{`syntax=mermaid`, "erd.svg", []byte("<svg")},
		{`syntax=dot`, "erd.svg", []byte("<svg")},
		{`syntax=mermaid size=300x200 bg=black`, "erd.png", []byte("\x89PNG")},
		{`syntax=dot`, "ERD.PNG", []byte("\x89PNG")},
		{`source`, "erd.mmd", []byte("erDiagram\n")},
		{`source syntax dot`, "erd.dot", []byte("digraph erd {\n")},
	}
	for _, test := range tests {
		stdout.Reset()
		// a meta command reads a backslash as the start of another command,
		// so the path of the file is written with forward slashes, which
		// Windows also takes
		file := filepath.ToSlash(filepath.Join(dir, test.name))
		if err := h.RunCommand(`\erd ` + test.args + ` file=` + file); err != nil {
			t.Fatalf("\\erd %s: %v (stderr %q)", test.args, err, stderr.String())
		}
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(b, test.want) {
			t.Errorf("\\erd %s: %s holds no %q: %.40q", test.args, file, test.want, b)
		}
		// an image holds the name of a table as pixels
		if png := bytes.HasPrefix(test.want, []byte("\x89PNG")); !png && !bytes.Contains(b, []byte("authors")) {
			t.Errorf("\\erd %s: %s holds no table authors", test.args, file)
		}
		if got, want := stdout.String(), `Wrote diagram to file "`+file+`".`+"\n"; got != want {
			t.Errorf("\\erd %s: stdout = %q, want %q", test.args, got, want)
		}
	}
}

// TestERDErrors checks the errors of \erd, and that none of them writes a
// file.
func TestERDErrors(t *testing.T) {
	missing := filepath.ToSlash(filepath.Join(t.TempDir(), "missing", "erd.svg"))
	tests := []struct {
		cmd  string
		want string
	}{
		{`\erd`, `\erd: graphics not supported in terminal`},
		{`\erd syntax=plantuml source`, `\erd: invalid argument for "syntax": use mermaid or dot`},
		{`\erd size=big file=` + missing, `\erd: invalid argument for "size": provide size as NxN`},
		{`\erd bg=nocolor file=` + missing, `\erd: invalid argument for "bg": `},
		{`\erd color=red source`, `\erd: unknown option "color": \erd help lists the options`},
		{`\erd file`, `\erd: option "file" has no value: \erd help lists the options`},
		{`\erd bogus`, `\erd: option "bogus" has no value: \erd help lists the options`},
		{`\erd schema=nosuch source`, `\erd: no schema "nosuch"`},
		{`\erd file=` + missing, `\erd: open ` + missing + `: `},
	}
	for _, test := range tests {
		t.Run(test.cmd, func(t *testing.T) {
			h, _, _ := newChartHandler(t)
			if err := h.RunCommand(erdSchema); err != nil {
				t.Fatal(err)
			}
			err := h.RunCommand(test.cmd)
			if err == nil || !strings.HasPrefix(err.Error(), test.want) {
				t.Fatalf("RunCommand = %v, want an error that starts with %q", err, test.want)
			}
		})
	}
	if _, err := os.Stat(missing); err == nil {
		t.Errorf("%s exists, want no file", missing)
	}
}
