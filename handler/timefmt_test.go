package handler

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xo/dbmeta"
	"github.com/xo/usql/env"
)

// TestFormatTime checks that each kind of dbmeta prints as psql prints it.
func TestFormatTime(t *testing.T) {
	jakarta := time.FixedZone("WIB", 7*3600)
	india := time.FixedZone("IST", 5*3600+30*60)
	newfoundland := time.FixedZone("NST", -(3*3600 + 30*60))
	// the offset of the local mean time of Jakarta, which psql prints with
	// its seconds for an old date
	lmt := time.FixedZone("LMT", 7*3600+7*60+12)
	stamp := time.Date(2026, 10, 10, 12, 34, 56, 0, jakarta)
	micro := time.Date(2026, 10, 10, 12, 34, 56, 123450000, jakarta)
	tests := []struct {
		kind dbmeta.TimeKind
		t    time.Time
		want string
	}{
		{dbmeta.TimeDate, time.Date(2026, 10, 10, 0, 0, 0, 0, time.UTC), "2026-10-10"},
		{dbmeta.TimeDate, time.Date(2026, 10, 10, 0, 0, 0, 0, jakarta), "2026-10-10"},
		{dbmeta.TimeDate, time.Date(-4712, 1, 1, 0, 0, 0, 0, time.UTC), "4713-01-01 BC"},
		{dbmeta.TimeDate, time.Date(0, 12, 31, 0, 0, 0, 0, time.UTC), "0001-12-31 BC"},
		{dbmeta.TimeDate, time.Date(5874897, 12, 31, 0, 0, 0, 0, time.UTC), "5874897-12-31"},
		{dbmeta.TimeOfDay, time.Date(0, 1, 1, 12, 34, 56, 0, time.UTC), "12:34:56"},
		{dbmeta.TimeOfDay, time.Date(1, 1, 1, 12, 34, 56, 500000000, time.UTC), "12:34:56.5"},
		{dbmeta.TimeOfDayZone, time.Date(0, 1, 1, 12, 34, 56, 0, india), "12:34:56+05:30"},
		{dbmeta.TimeOfDayZone, time.Date(0, 1, 1, 12, 34, 56, 0, time.UTC), "12:34:56+00"},
		{dbmeta.TimeStamp, stamp, "2026-10-10 12:34:56"},
		{dbmeta.TimeStamp, micro, "2026-10-10 12:34:56.12345"},
		{dbmeta.TimeStamp, time.Date(2026, 10, 10, 12, 34, 56, 123456700, time.UTC), "2026-10-10 12:34:56.1234567"},
		{dbmeta.TimeStamp, time.Date(-4712, 1, 1, 0, 0, 0, 0, time.UTC), "4713-01-01 00:00:00 BC"},
		{dbmeta.TimeStampZone, stamp, "2026-10-10 12:34:56+07"},
		{dbmeta.TimeStampZone, micro, "2026-10-10 12:34:56.12345+07"},
		{dbmeta.TimeStampZone, stamp.In(time.UTC), "2026-10-10 05:34:56+00"},
		{dbmeta.TimeStampZone, stamp.In(india), "2026-10-10 11:04:56+05:30"},
		{dbmeta.TimeStampZone, stamp.In(newfoundland), "2026-10-10 02:04:56-03:30"},
		{dbmeta.TimeStampZone, time.Date(1900, 1, 1, 0, 0, 0, 0, lmt), "1900-01-01 00:00:00+07:07:12"},
		{dbmeta.TimeStampZone, time.Date(-4712, 1, 1, 0, 0, 0, 0, time.UTC), "4713-01-01 00:00:00+00 BC"},
		{0, micro, "2026-10-10T12:34:56.12345+07:00"},
	}
	for _, test := range tests {
		if got := formatTime(test.kind, test.t); got != test.want {
			t.Errorf("formatTime(%s, %v) = %q, want %q", test.kind, test.t, got, test.want)
		}
	}
}

// TestCountedRowsTime checks what the rows put in the place of a time that
// they scan. The timezone setting moves only a timestamp with a time zone,
// and a time of a column with no kind stays a time, which tblfmt writes.
func TestCountedRowsTime(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip(err)
	}
	v := time.Date(2026, 11, 2, 9, 15, 0, 0, time.UTC)
	tests := []struct {
		layout string
		loc    *time.Location
		col    timeColumn
		want   any
	}{
		{"", nil, timeColumn{kind: dbmeta.TimeStampZone, moves: true}, "2026-11-02 09:15:00+00"},
		{"", newYork, timeColumn{kind: dbmeta.TimeStampZone, moves: true}, "2026-11-02 04:15:00-05"},
		{"", newYork, timeColumn{kind: dbmeta.TimeStamp}, "2026-11-02 09:15:00"},
		{"", newYork, timeColumn{kind: dbmeta.TimeDate}, "2026-11-02"},
		{"", newYork, timeColumn{moves: true}, v.In(newYork)},
		{"", nil, timeColumn{}, v},
		{time.Kitchen, newYork, timeColumn{kind: dbmeta.TimeStampZone, moves: true}, v.In(newYork)},
		{time.Kitchen, newYork, timeColumn{kind: dbmeta.TimeDate}, v},
	}
	for _, test := range tests {
		r := &countedRows{layout: test.layout, loc: test.loc}
		got := r.time(test.col, v)
		if gt, ok := got.(time.Time); ok {
			if wt, ok := test.want.(time.Time); ok && gt.Equal(wt) && gt.Location() == wt.Location() {
				continue
			}
		} else if got == test.want {
			continue
		}
		t.Errorf("layout %q, loc %v, column %+v: got %v, want %v", test.layout, test.loc, test.col, got, test.want)
	}
}

// TestTimeDefault checks that each date and time of SQLite prints in the
// form of psql for its declared type when the time setting is not set. The
// driver gives a value that it cannot read as a time as text, and it prints
// as that text. \gset stores the same text.
func TestTimeDefault(t *testing.T) {
	h, stdout, stderr := newConfigHandler(t)
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "t.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	t.Cleanup(func() {
		_ = env.Vars().SetOption("print.format=aligned")
		_ = env.Vars().Unset("gset_d")
		_ = env.Vars().Unset("gset_ts")
	})
	for _, cmd := range []string{
		`create table t (n integer, d date, ts timestamp, dt datetime, tm time);`,
		`insert into t values (1, '2026-11-02', '2026-11-02 09:15:00.5', '2026-11-02 09:15:00', '12:34:56');`,
		`insert into t values (2, '2026-02-29', 'soon', null, '24:00:00');`,
		`\pset format csv`,
	} {
		if err := h.RunCommand(cmd); err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, stderr)
		}
	}
	stdout.Reset()
	if err := h.RunCommand(`select d, ts, dt, tm from t order by n;`); err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	// usql quotes each field of csv that holds a space
	want := "d,ts,dt,tm\n" +
		"2026-11-02,\"2026-11-02 09:15:00.5\",\"2026-11-02 09:15:00\",12:34:56\n" +
		"2026-02-29,soon,,24:00:00\n"
	if got := strings.ReplaceAll(stdout.String(), "\r\n", "\n"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if err := h.RunCommand(`select d as gset_d, ts as gset_ts from t where n = 1 \gset`); err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if got, _ := env.Vars().Get("gset_d"); got != "2026-11-02" {
		t.Errorf("\\gset stored d as %q, want %q", got, "2026-11-02")
	}
	if got, _ := env.Vars().Get("gset_ts"); got != "2026-11-02 09:15:00.5" {
		t.Errorf("\\gset stored ts as %q, want %q", got, "2026-11-02 09:15:00.5")
	}
}
