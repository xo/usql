package handler

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xo/usql/env"
)

// TestTimezone checks that the timezone setting moves no value of SQLite. The
// timezone setting moves only a timestamp with a time zone. A date and a
// timestamp with no time zone stay as they are, so that a date does not move
// to the day before. dbmeta gives no SQLite type a time zone (D309).
// TestCountedRowsTime checks the move of a timestamp with a time zone.
func TestTimezone(t *testing.T) {
	const layout = "2006-01-02 15:04 -0700"
	h, stdout, stderr := newConfigHandler(t)
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "z.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open
	defer h.Close()
	t.Cleanup(func() {
		for _, opt := range []string{"print.format=aligned", "print.time=", "print.timezone="} {
			_ = env.Vars().SetOption(opt)
		}
	})
	for _, cmd := range []string{
		`create table z (d date, ts timestamp, dt datetime);`,
		`insert into z values ('2026-11-02', '2026-11-02 09:15:00+00:00', '2026-11-02 09:15:00');`,
		`\pset format csv`,
		`\pset time '` + layout + `'`,
	} {
		if err := h.RunCommand(cmd); err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, stderr)
		}
	}
	stdout.Reset()
	if err := h.RunCommand(`\pset timezone America/New_York`); err != nil {
		t.Fatal(err)
	}
	if got, want := stdout.String(), "Time zone is \"America/New_York\".\n"; got != want {
		t.Errorf("\\pset timezone wrote %q, want %q", got, want)
	}
	stdout.Reset()
	if err := h.RunCommand(`select d, ts, dt from z;`); err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	// Since dburl v0.59.2 no SQLite scheme sets a zone (dburl's D79), so
	// the driver reads a value with no offset in UTC, and keeps the offset
	// of a value that has one, as SQLite stores them.
	d := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC).Format(layout)
	ts := time.Date(2026, 11, 2, 9, 15, 0, 0, time.UTC).Format(layout)
	dt := time.Date(2026, 11, 2, 9, 15, 0, 0, time.UTC).Format(layout)
	want := "d,ts,dt\n" + d + "," + ts + "," + dt + "\n"
	if got := strings.ReplaceAll(stdout.String(), "\r\n", "\n"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
