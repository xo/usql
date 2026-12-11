package handler

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/all" // every model, which a build links only with its driver
)

// TestDialectsWithTypes checks the number of dialects whose types dbmeta
// records, which docs/RELEASE.md states, and the dialects that it names as
// recording none. The handler aligns a column by those types. It counts every
// model of dbmeta, which the build of a test links whatever its drivers are.
func TestDialectsWithTypes(t *testing.T) {
	name := filepath.Join("..", "docs", "RELEASE.md")
	buf, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(string(buf)), " ")
	var with, without []string
	for _, d := range dbmeta.Dialects() {
		if info, ok := d.Info(); ok && info.ColumnAlign != nil {
			with = append(with, string(d))
		} else {
			without = append(without, string(d))
		}
	}
	slices.Sort(without)
	m := regexp.MustCompile(`dbmeta records the types of (\d+) dialects\.`).FindAllStringSubmatch(text, -1)
	if len(m) != 1 {
		t.Fatalf("%s: expected 1 sentence that gives the number of dialects with types, found %d", name, len(m))
	}
	if n, _ := strconv.Atoi(m[0][1]); n != len(with) {
		t.Errorf("%s says dbmeta records the types of %d dialects. It records them for %d", name, n, len(with))
	}
	names := regexp.MustCompile(`as before\. ([^.]+) record no types yet\.`).FindStringSubmatch(text)
	if names == nil {
		t.Fatalf("%s does not name the dialects that record no types", name)
	}
	var got []string
	for _, part := range strings.Split(names[1], ", ") {
		for _, s := range strings.Split(part, " and ") {
			got = append(got, strings.ToLower(s))
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, without) {
		t.Errorf("%s says %v record no types. dbmeta records none for %v", name, got, without)
	}
}
