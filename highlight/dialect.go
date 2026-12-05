package highlight

import (
	"fmt"
	"io/fs"

	"github.com/xo/transit"
	"github.com/xo/transit/grammars/clickhouse"
	"github.com/xo/transit/grammars/cql"
	"github.com/xo/transit/grammars/duckdb"
	"github.com/xo/transit/grammars/mysql"
	"github.com/xo/transit/grammars/neo4j"
	"github.com/xo/transit/grammars/oracle"
	"github.com/xo/transit/grammars/postgres/plpgsql"
	"github.com/xo/transit/grammars/postgres/postgres"
	"github.com/xo/transit/grammars/sql"
	"github.com/xo/transit/grammars/sqlite3"
	"github.com/xo/transit/grammars/sqlserver"
	"github.com/xo/transit/grammars/surrealdb"
	"github.com/xo/transit/grammars/trino"
	"github.com/xo/transit/grammars/ydb"
	"github.com/xo/transit/inject"
)

// grammar is a SQL grammar of transit that parses the statements of a dialect.
type grammar struct {
	language func() *transit.Language
	queries  fs.FS
	keywords func() []string
}

// The SQL grammars that usql uses. transit does not know the dialects of
// dbmeta, so usql keeps the match of a dialect to a grammar (transit's
// docs/USQL.md).
var (
	genericGrammar    = grammar{sql.Language, sql.Queries, sql.Keywords}
	postgresGrammar   = grammar{postgres.Language, postgres.Queries, postgres.Keywords}
	mysqlGrammar      = grammar{mysql.Language, mysql.Queries, mysql.Keywords}
	sqlserverGrammar  = grammar{sqlserver.Language, sqlserver.Queries, sqlserver.Keywords}
	oracleGrammar     = grammar{oracle.Language, oracle.Queries, oracle.Keywords}
	cqlGrammar        = grammar{cql.Language, cql.Queries, cql.Keywords}
	sqlite3Grammar    = grammar{sqlite3.Language, sqlite3.Queries, sqlite3.Keywords}
	duckdbGrammar     = grammar{duckdb.Language, duckdb.Queries, duckdb.Keywords}
	clickhouseGrammar = grammar{clickhouse.Language, clickhouse.Queries, clickhouse.Keywords}
	trinoGrammar      = grammar{trino.Language, trino.Queries, trino.Keywords}
	neo4jGrammar      = grammar{neo4j.Language, neo4j.Queries, neo4j.Keywords}
	surrealdbGrammar  = grammar{surrealdb.Language, surrealdb.Queries, surrealdb.Keywords}
	ydbGrammar        = grammar{ydb.Language, ydb.Queries, ydb.Keywords}
)

// embedded holds the grammars of the code in a string of SQL, by the name of
// the language that the injection query of a SQL grammar gives. The code of a
// language that is not here, such as python, javascript, java or bash, stays a
// string, so that usql does not link those grammars.
var embedded = map[string]grammar{
	"plpgsql": {plpgsql.Language, plpgsql.Queries, plpgsql.Keywords},
}

// compile compiles the injection query and the highlight query of g. name is
// the name of the language, which injection.self gives. The highlight query is
// nil when g has none.
func (g grammar) compile(name string) (*inject.Config, *transit.Query, error) {
	c, err := inject.NewConfig(g.language(), name, query(g.queries, "injections.scm"))
	if err != nil {
		return nil, nil, fmt.Errorf("compiling the injection query of %s: %w", name, err)
	}
	text := query(g.queries, "highlights.scm")
	if text == "" {
		return c, nil, nil
	}
	q, err := transit.NewQuery(g.language(), text)
	if err != nil {
		return nil, nil, fmt.Errorf("compiling the highlight query of %s: %w", name, err)
	}
	return c, q, nil
}

// grammarFor returns the SQL grammar for a dialect of dbmeta. A dialect with
// no grammar of its own gets the generic SQL grammar. Before a connection the
// dialect is empty, and the grammar is the one of PostgreSQL, as in psql.
func grammarFor(dialect string) grammar {
	switch dialect {
	case "", "postgres", "cockroachdb", "cratedb", "redshift":
		return postgresGrammar
	case "mysql", "tidb", "memsql", "vitess":
		return mysqlGrammar
	case "sqlserver":
		return sqlserverGrammar
	case "oracle":
		return oracleGrammar
	case "cassandra":
		return cqlGrammar
	case "sqlite3", "libsql", "rqlite":
		return sqlite3Grammar
	case "duckdb":
		return duckdbGrammar
	case "clickhouse":
		return clickhouseGrammar
	case "trino", "presto", "athena":
		return trinoGrammar
	case "neo4j":
		return neo4jGrammar
	case "surrealdb":
		return surrealdbGrammar
	case "ydb":
		return ydbGrammar
	}
	return genericGrammar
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
