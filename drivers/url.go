package drivers

import (
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xo/dburl"
	"github.com/xo/usql/text"
)

// URL returns the URL of a connection. One parameter is a URL or a path on
// disk. More parameters are the name of a driver, which is a scheme or an
// alias of dburl, and the parameters that the driver takes, as in
// \c sqlite3 books.db. The parameters of the driver are joined with a space.
func URL(params ...string) (*dburl.URL, error) {
	switch len(params) {
	case 0:
		return nil, text.ErrMissingDSN
	case 1:
		return parseURL(params[0])
	}
	return driverURL(params[0], strings.Join(params[1:], " ")), nil
}

// ParseURL parses urlstr with dburl. To a server that takes the name of the
// application, such as PostgreSQL, the connection names usql, as psql names
// psql. A name that the URL gives wins.
func ParseURL(urlstr string) (*dburl.URL, error) {
	return dburl.Parse(urlstr, dburl.WithApplicationName(text.CommandName))
}

// parseURL parses urlstr as ParseURL does. A path on disk that names no
// driver must exist. For a path that does not exist, dburl picks the driver
// of a file by its extension, and the driver then creates an empty database,
// or it opens the directory above the path as the socket of postgres. A
// missing path whose extension is that of a database file is an error.
func parseURL(urlstr string) (*dburl.URL, error) {
	v, err := url.Parse(urlstr)
	if err != nil || v.Scheme != "" || !dburl.ResolveSchemeType {
		return ParseURL(urlstr)
	}
	// a path that exists, such as a file, a directory or a socket, opens as
	// dburl finds it
	if _, err := dburl.Stat(urlstr); err == nil {
		return ParseURL(urlstr)
	}
	if _, err := dburl.Stat(v.Path); err == nil {
		return ParseURL(urlstr)
	}
	// the name alone, so that dburl looks at its extension and not at the
	// directories above it
	typ, err := dburl.SchemeType(filepath.Base(v.Path))
	if err == nil && slices.Contains(dburl.FileTypes(), typ) {
		return nil, fmt.Errorf(text.FileDoesNotExist, urlstr, dburl.ShortAlias(typ), urlstr)
	}
	return ParseURL(urlstr)
}

// driverURL returns the URL that opens dsn with the driver of name, a scheme
// or an alias of dburl. A name that dburl does not know stays the scheme of
// the URL, and Open reports that its driver is not available.
func driverURL(name, dsn string) *dburl.URL {
	u := &dburl.URL{OriginalScheme: name, SchemeName: name, Driver: name, Dialect: name, DSN: dsn}
	scheme, _ := dburl.SchemeNameAndAliases(name)
	if scheme == "" {
		return u
	}
	u.SchemeName, u.Driver, u.Dialect = scheme, scheme, scheme
	for _, s := range dburl.BaseSchemes() {
		if s.Name != scheme {
			continue
		}
		if s.Dialect != "" {
			u.Dialect = s.Dialect
		}
		// the parameters of a scheme of a file, such as sqlite3, are the
		// path of the file, which the URL holds as sqlite3:PATH. So
		// \conninfo shows the file as the database, and the URL names it.
		if s.Opaque {
			u.URL.Scheme, u.URL.Opaque = name, dsn
		}
	}
	// dburl names the driver of database/sql only when it parses a URL. Each
	// scheme whose driver has another name, such as postgres, which opens
	// pgx, parses a URL with a host and a path. A scheme that cannot parse
	// it opens a driver of its own name.
	if z, err := dburl.Parse(scheme + "://localhost/"); err == nil {
		u.Driver = z.Driver
	}
	return u
}
