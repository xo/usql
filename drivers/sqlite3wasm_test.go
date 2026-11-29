//go:build sqlite3wasm

package drivers

// The SQLite scheme that dburl gives a SQLite file and the aliases of
// sqlite3. With the build tag sqlite3wasm, dburl's scheme sqlite3wasm takes
// the place of sqlite3 and moderncsqlite, with the aliases of both (W84).
const (
	// sqliteScheme is the scheme.
	sqliteScheme = "sqlite3wasm"
	// sqliteShortAlias is the alias that the error about a missing file
	// names. Since dburl v0.59.1, ShortAlias picks sq, as for sqlite3.
	sqliteShortAlias = "sq"
)
