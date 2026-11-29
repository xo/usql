package handler

import (
	"database/sql"
	"strconv"
	"time"

	"github.com/xo/dbmeta"
	dbdump "github.com/xo/dbmeta/dump"
)

// timeColumn says how a column of a result set prints a date or a time.
type timeColumn struct {
	// kind is the kind that dbmeta gives the type of the column, or zero.
	kind dbmeta.TimeKind
	// moves is true when the timezone setting moves a value of the column to
	// its zone.
	moves bool
}

// timeColumns returns how each column of cols prints a date or a time. The
// kind of a column comes from the model of d (dbmeta's D309).
func timeColumns(d dbmeta.Dialect, cols []*sql.ColumnType) []timeColumn {
	v := make([]timeColumn, len(cols))
	for i, col := range cols {
		kind := d.TimeKind(col)
		v[i] = timeColumn{kind: kind, moves: moves(d, col, kind)}
	}
	return v
}

// moves reports whether the timezone setting moves a value of col, which has
// kind. Only a timestamp with a time zone holds an instant. A date, a time of
// day and a timestamp with no time zone stay as they are, so that a date does
// not move to the day before. When dbmeta gives no kind, the type that the
// dump of dbmeta parses decides, and a type that it does not know holds an
// instant.
func moves(d dbmeta.Dialect, col *sql.ColumnType, kind dbmeta.TimeKind) bool {
	if kind != 0 {
		return kind == dbmeta.TimeStampZone
	}
	typ, err := dbdump.ParseType(d, col.DatabaseTypeName())
	return err != nil || !noZone[typ.Kind]
}

// noZone are the kinds of the types of the dump of dbmeta that hold no
// instant.
var noZone = map[dbdump.Kind]bool{
	dbdump.Date:           true,
	dbdump.TimeOfDay:      true,
	dbdump.LocalTimestamp: true,
}

// timeKinds returns the kind of each column of rows, as dbmeta gives it for
// the type of the column.
func timeKinds(d dbmeta.Dialect, rows *sql.Rows) ([]dbmeta.TimeKind, error) {
	cols, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	kinds := make([]dbmeta.TimeKind, len(cols))
	for i, col := range cols {
		kinds[i] = d.TimeKind(col)
	}
	return kinds, nil
}

// timeDest wraps f, which gives the scan destination of a column, so that a
// column that dbmeta gives a kind scans into a *any where f gives a
// time.Time. The result set then puts the text of the value in its place.
// A destination of another type stays, because the driver knows its column
// better, as with a time of day of PostgreSQL.
func timeDest(d dbmeta.Dialect, f func(*sql.ColumnType) (any, error)) func(*sql.ColumnType) (any, error) {
	return func(col *sql.ColumnType) (any, error) {
		v, err := f(col)
		if err != nil || d.TimeKind(col) == 0 {
			return v, err
		}
		switch v.(type) {
		case *sql.NullTime, *time.Time:
			return new(any), nil
		}
		return v, nil
	}
}

// formatTime writes t as psql writes a value of kind:
//
//	date                 2026-11-29
//	time                 14:48:35.5
//	time with zone       14:48:35.5+05:30
//	timestamp            2026-11-29 14:48:35.5
//	timestamp with zone  2026-11-29 14:48:35.5+07
//
// A fraction of a second has no zeros at its end. It keeps each digit that t
// holds, so a value of a database that keeps more digits than PostgreSQL does
// keeps them. An offset has its minutes and its seconds only when they are not
// zero. A year before 1 AD ends with BC, as in 4713-01-01 BC. A value with
// no kind prints in RFC 3339, because usql cannot tell what it is.
func formatTime(kind dbmeta.TimeKind, t time.Time) string {
	b := make([]byte, 0, 40)
	switch kind {
	case dbmeta.TimeDate:
		b = appendDate(b, t)
	case dbmeta.TimeOfDay:
		b = appendClock(b, t)
	case dbmeta.TimeOfDayZone:
		b = appendOffset(appendClock(b, t), t)
	case dbmeta.TimeStamp:
		b = appendClock(append(appendDate(b, t), ' '), t)
	case dbmeta.TimeStampZone:
		b = appendOffset(appendClock(append(appendDate(b, t), ' '), t), t)
	default:
		return t.Format(time.RFC3339Nano)
	}
	if kind != dbmeta.TimeOfDay && kind != dbmeta.TimeOfDayZone && t.Year() <= 0 {
		b = append(b, " BC"...)
	}
	return string(b)
}

// appendDate appends the date of t to b. A year before 1 AD is written as the
// year BC, so year 0 is 1 BC.
func appendDate(b []byte, t time.Time) []byte {
	year, month, day := t.Date()
	if year <= 0 {
		year = 1 - year
	}
	b = appendInt(b, year, 4)
	b = append(b, '-')
	b = appendInt(b, int(month), 2)
	b = append(b, '-')
	return appendInt(b, day, 2)
}

// appendClock appends the time of day of t to b, with the fraction of a
// second and no zeros at its end.
func appendClock(b []byte, t time.Time) []byte {
	hour, minute, second := t.Clock()
	b = appendInt(b, hour, 2)
	b = append(b, ':')
	b = appendInt(b, minute, 2)
	b = append(b, ':')
	b = appendInt(b, second, 2)
	ns := t.Nanosecond()
	if ns == 0 {
		return b
	}
	b = append(b, '.')
	b = appendInt(b, ns, 9)
	for b[len(b)-1] == '0' {
		b = b[:len(b)-1]
	}
	return b
}

// appendOffset appends the offset of the zone of t to b, as +07, +05:30 or
// -03:07:12.
func appendOffset(b []byte, t time.Time) []byte {
	_, off := t.Zone()
	sign := byte('+')
	if off < 0 {
		sign, off = '-', -off
	}
	b = append(b, sign)
	b = appendInt(b, off/3600, 2)
	if minute, second := off/60%60, off%60; minute != 0 || second != 0 {
		b = append(b, ':')
		b = appendInt(b, minute, 2)
		if second != 0 {
			b = append(b, ':')
			b = appendInt(b, second, 2)
		}
	}
	return b
}

// appendInt appends n to b with zeros before it to width digits.
func appendInt(b []byte, n, width int) []byte {
	s := strconv.Itoa(n)
	for i := len(s); i < width; i++ {
		b = append(b, '0')
	}
	return append(b, s...)
}
