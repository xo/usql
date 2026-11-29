//go:build !sqlite3wasm

package drivers

// The SQLite scheme that dburl gives a SQLite file and the aliases of
// sqlite3. The build tag sqlite3wasm replaces them (W84).
const (
	// sqliteScheme is the scheme.
	sqliteScheme = "sqlite3"
	// sqliteShortAlias is the alias that the error about a missing file
	// names.
	sqliteShortAlias = "sq"
)
