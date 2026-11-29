package drivers

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/xo/dburl"
)

// SessionZone returns the time zone of the session conn, as the server of
// the driver of u reports it. It returns nil when the driver does not report
// one, or when usql cannot read the name that the server gives. A timestamp
// with a time zone then keeps the zone that the driver gives it.
func SessionZone(u *dburl.URL, conn *Session) *time.Location {
	d, ok := drivers[u.SchemeName]
	if !ok || d.SessionZone == nil || conn == nil {
		return nil
	}
	var name string
	if err := conn.Raw(func(driverConn any) error {
		name = d.SessionZone(driverConn)
		return nil
	}); err != nil {
		return nil
	}
	return LoadZone(name)
}

// zones holds the zone of each name that LoadZone read, and nil for a name
// that it cannot read, so that a query reads no file.
var zones sync.Map

// LoadZone returns the zone that name gives, or nil when usql cannot read it.
// name is the name of a zone of the IANA database, such as Asia/Kolkata, or
// a POSIX zone with no daylight saving time, such as <+07>-07 or UTC+3.
// PostgreSQL gives a POSIX zone for SET TIME ZONE 7.
func LoadZone(name string) *time.Location {
	if name == "" {
		return nil
	}
	if v, ok := zones.Load(name); ok {
		return v.(*time.Location)
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		loc = posixZone(name)
	}
	zones.Store(name, loc)
	return loc
}

// posixZone returns the zone of s, a POSIX zone with no daylight saving
// time, or nil. s is a name and an offset, such as UTC+3 or <+05:30>-05:30.
// A name in angle brackets can hold any character but >. A name with no
// brackets has 3 letters or more. The offset is the time to add to get UTC,
// so UTC+3 is 3 hours west of UTC.
func posixZone(s string) *time.Location {
	var name string
	if strings.HasPrefix(s, "<") {
		i := strings.IndexByte(s, '>')
		if i < 0 {
			return nil
		}
		name, s = s[1:i], s[i+1:]
	} else {
		i := 0
		for i < len(s) && ('a' <= s[i] && s[i] <= 'z' || 'A' <= s[i] && s[i] <= 'Z') {
			i++
		}
		if i < 3 {
			return nil
		}
		name, s = s[:i], s[i:]
	}
	off, ok := posixOffset(s)
	if !ok {
		return nil
	}
	return time.FixedZone(name, -off)
}

// posixOffset returns the seconds of s, a POSIX offset such as 7, -05:30 or
// +03:07:12. The hours are 167 at most, as RFC 8536 allows. It returns false
// for anything else, such as an offset with the rule of daylight saving time
// after it.
func posixOffset(s string) (int, bool) {
	sign := 1
	switch {
	case strings.HasPrefix(s, "+"):
		s = s[1:]
	case strings.HasPrefix(s, "-"):
		sign, s = -1, s[1:]
	}
	parts := strings.Split(s, ":")
	if len(parts) > 3 {
		return 0, false
	}
	// the most that each part can be: the hours, the minutes and the seconds
	limits := [...]int{167, 59, 59}
	off := 0
	for i, p := range parts {
		if len(p) == 0 || len(p) > 3 || (i > 0 && len(p) != 2) || strings.Trim(p, "0123456789") != "" {
			return 0, false
		}
		n, err := strconv.Atoi(p)
		if err != nil || n > limits[i] {
			return 0, false
		}
		off = off*60 + n
	}
	for range 3 - len(parts) {
		off *= 60
	}
	return sign * off, true
}
