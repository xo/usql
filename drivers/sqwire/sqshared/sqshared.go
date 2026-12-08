// Package sqshared holds the conversion of bytes that the sqlite3,
// moderncsqlite and sqlite3wasm drivers share.
package sqshared

import (
	"strings"
	"time"
)

// ConvertBytes is the byte formatter func for SQLite databases. A value that
// is a timestamp in one of the formats of timestampFormats prints in the
// format tfmt. Any other value prints as it is.
func ConvertBytes(buf []byte, tfmt string) (string, error) {
	s := string(buf)
	if strings.TrimSpace(s) == "" {
		return s, nil
	}
	for _, f := range timestampFormats {
		if t, err := time.Parse(f, s); err == nil {
			return t.Format(tfmt), nil
		}
	}
	return s, nil
}

// timestampFormats are the formats of a timestamp that both go-sqlite3 and
// SQLite understand. They are tried in order.
var timestampFormats = []string{
	"2006-01-02 15:04:05.999999999-07:00",
	"2006-01-02T15:04:05.999999999-07:00",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04",
	"2006-01-02T15:04",
	"2006-01-02",
}
