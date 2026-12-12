package drivers

import (
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xo/dburl"
	"github.com/xo/usql/env"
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
	return dburl.Parse(urlstr, append(fileOptions(), dburl.WithApplicationName(text.CommandName))...)
}

// fileOptions returns the options that make dburl look for a file in the
// files of usql, from the working directory of usql, when a program that
// runs usql inside itself gives its own files, as the demo of usql.app does
// (W84). dburl then writes the absolute path of a file into the URL of a
// driver of a file, such as sqlite3wasm:/home/user/books.db. With the files
// of the process, it returns no option, and dburl looks as it always did.
func fileOptions() []dburl.Option {
	if env.ProcessFiles() {
		return nil
	}
	opts := []dburl.Option{
		dburl.WithStat(env.Stat),
		dburl.WithOpenFile(func(name string) (fs.File, error) {
			f, err := env.Open(name)
			if err != nil {
				return nil, err
			}
			return statFile{f}, nil
		}),
	}
	if dir, err := env.Getwd(); err == nil && dir != "" {
		opts = append(opts, dburl.WithDir(dir))
	}
	return opts
}

// statFile is a file of usql that dburl reads the header of, which is an
// [fs.File].
type statFile struct {
	env.File
}

// Stat satisfies [fs.File].
func (f statFile) Stat() (fs.FileInfo, error) {
	return env.Stat(f.Name())
}

// stat returns the information of the file name, as dburl looks for it:
// in the files of usql and from its working directory when a program gives
// usql its own files, and in the files of the process otherwise.
func stat(name string) (fs.FileInfo, error) {
	if env.ProcessFiles() {
		return dburl.Stat(name)
	}
	if !filepath.IsAbs(name) {
		if dir, err := env.Getwd(); err == nil && dir != "" {
			name = filepath.Join(dir, name)
		}
	}
	return env.Stat(name)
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
	if _, err := stat(urlstr); err == nil {
		return ParseURL(urlstr)
	}
	if _, err := stat(v.Path); err == nil {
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
