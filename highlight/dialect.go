package highlight

import (
	"fmt"
	"io/fs"

	"github.com/xo/transit"
	"github.com/xo/transit/inject"
)

// Grammar is a SQL grammar of transit that parses the statements of a
// dialect. Its fields are the functions and the queries of the package of the
// grammar.
type Grammar struct {
	Language func() *transit.Language
	Queries  fs.FS
	Keywords func() []string
}

// The grammars of a build. usql links a grammar only when it links a driver
// whose dialect the grammar parses. The file of each driver that gen.go writes
// in internal registers the grammar of the dialects of the driver, so a build
// with no driver has no SQL grammar.
var (
	// grammars holds the SQL grammar of each dialect of dbmeta.
	grammars = make(map[string]Grammar)
	// embedded holds the grammars of the code in a string of SQL, by the name
	// of the language that the injection query of a SQL grammar gives. The
	// code of a language that is not here, such as python, javascript, java or
	// bash, stays a string.
	embedded = make(map[string]Grammar)
)

// Register makes g the SQL grammar of each dialect. Call it only from an init
// function, as the files that gen.go writes in internal do.
func Register(g Grammar, dialects ...string) {
	for _, dialect := range dialects {
		grammars[dialect] = g
	}
}

// RegisterEmbedded makes g the grammar of the code in a string of SQL that an
// injection query names name, such as plpgsql. Call it only from an init
// function, as the files that gen.go writes in internal do.
func RegisterEmbedded(name string, g Grammar) {
	embedded[name] = g
}

// compile compiles the injection query and the highlight query of g. name is
// the name of the language, which injection.self gives. The highlight query is
// nil when g has none.
func (g Grammar) compile(name string) (*inject.Config, *transit.Query, error) {
	c, err := inject.NewConfig(g.Language(), name, query(g.Queries, "injections.scm"))
	if err != nil {
		return nil, nil, fmt.Errorf("compiling the injection query of %s: %w", name, err)
	}
	text := query(g.Queries, "highlights.scm")
	if text == "" {
		return c, nil, nil
	}
	q, err := transit.NewQuery(g.Language(), text)
	if err != nil {
		return nil, nil, fmt.Errorf("compiling the highlight query of %s: %w", name, err)
	}
	return c, q, nil
}

// grammarFor returns the SQL grammar for a dialect of dbmeta, and false when
// the build has none. Before a connection the dialect is empty, and the
// grammar is the one of PostgreSQL, as in psql.
func grammarFor(dialect string) (Grammar, bool) {
	if dialect == "" {
		dialect = "postgres"
	}
	g, ok := grammars[dialect]
	return g, ok
}

// query returns the text of a query file of fsys, such as "highlights.scm", or
// the empty string when the grammar has no such file.
func query(fsys fs.FS, name string) string {
	b, err := fs.ReadFile(fsys, "queries/"+name)
	if err != nil {
		return ""
	}
	return string(b)
}
