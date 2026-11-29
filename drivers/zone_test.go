package drivers

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/xo/dburl"
)

// TestLoadZone checks the zones that PostgreSQL reports as its TimeZone: a
// name of the IANA database, and the POSIX zone that SET TIME ZONE gives for
// a number. A name that usql cannot read gives nil, and an instant then keeps
// the zone of the machine.
func TestLoadZone(t *testing.T) {
	t.Parallel()
	// 2026-10-10 12:34:56 UTC, when no zone of these tests has daylight saving time
	instant := time.Date(2026, 10, 10, 12, 34, 56, 0, time.UTC)
	tests := []struct {
		name string
		// off is the offset of the zone at instant, in seconds east of UTC.
		off int
		// abbr is the abbreviation of the zone at instant.
		abbr string
	}{
		{"Asia/Kolkata", 5*3600 + 30*60, "IST"},
		{"UTC", 0, "UTC"},
		{"Etc/GMT+3", -3 * 3600, "-03"},
		// SET TIME ZONE 7, and SET TIME ZONE -3.5
		{"<+07>-07", 7 * 3600, "+07"},
		{"<-03:30>+03:30", -(3*3600 + 30*60), "-03:30"},
		{"<+03:07:12>-03:07:12", 3*3600 + 7*60 + 12, "+03:07:12"},
		// the offset of POSIX is west of UTC, the opposite of ISO 8601
		{"UTC+3", -3 * 3600, "UTC"},
		{"utc-3", 3 * 3600, "utc"},
		{"ABC+05:30", -(5*3600 + 30*60), "ABC"},
		{"<XYZ>167", -167 * 3600, "XYZ"},
	}
	for _, test := range tests {
		loc := LoadZone(test.name)
		if loc == nil {
			t.Errorf("%q: expected a zone, got nil", test.name)
			continue
		}
		abbr, off := instant.In(loc).Zone()
		if off != test.off || abbr != test.abbr {
			t.Errorf("%q: expected %s %d, got %s %d", test.name, test.abbr, test.off, abbr, off)
		}
		// the second read comes from the cache
		if again := LoadZone(test.name); again != loc {
			t.Errorf("%q: expected the zone of the cache", test.name)
		}
	}
	for _, name := range []string{
		"",
		"Not/AZone",
		"Z+3",
		"<+07",
		"<+07>",
		"<+07>+",
		"UTC+168",
		"UTC+3:60",
		"UTC+3:7",
		"UTC+1:00:00:00",
		"UTC+0x1",
		"UTC+ 3",
		"EST+5EDT,M3.2.0,M11.1.0",
		"<+07>-07<+08>",
	} {
		if loc := LoadZone(name); loc != nil {
			t.Errorf("%q: expected nil, got %s", name, loc)
		}
	}
}

// TestSessionZone checks that SessionZone reads the zone of the connection
// of the session each time, so that it follows SET TIME ZONE, and that a
// driver with no hook, or a zone that usql cannot read, gives nil.
func TestSessionZone(t *testing.T) {
	// not parallel: it changes the registry of the drivers, which the
	// parallel tests read
	var name string
	drivers["zonetest"] = Driver{
		SessionZone: func(dc any) string {
			if _, ok := dc.(*sessionConn); !ok {
				return ""
			}
			return name
		},
	}
	drivers["nozonetest"] = Driver{}
	t.Cleanup(func() {
		delete(drivers, "zonetest")
		delete(drivers, "nozonetest")
	})
	db := sql.OpenDB(&sessionConnector{})
	defer db.Close()
	s, err := NewSession(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	u := &dburl.URL{SchemeName: "zonetest"}
	tests := []struct {
		name string
		exp  string
	}{
		{"Asia/Kolkata", "Asia/Kolkata"},
		{"<+07>-07", "+07"},
		{"", ""},
		{"Not/AZone", ""},
	}
	for _, test := range tests {
		name = test.name
		var got string
		if loc := SessionZone(u, s); loc != nil {
			got = loc.String()
		}
		if got != test.exp {
			t.Errorf("%q: expected %q, got %q", test.name, test.exp, got)
		}
	}
	name = "Asia/Kolkata"
	if loc := SessionZone(u, nil); loc != nil {
		t.Errorf("expected nil with no session, got %s", loc)
	}
	if loc := SessionZone(&dburl.URL{SchemeName: "nozonetest"}, s); loc != nil {
		t.Errorf("expected nil for a driver with no hook, got %s", loc)
	}
}
