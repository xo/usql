package metacmd

import (
	"testing"

	"github.com/xo/usql/metacmd/help"
)

// TestHelpMatchesDescs checks that package help holds the same sections and
// commands as the table of this package, which gen.go writes from the same
// comments.
func TestHelpMatchesDescs(t *testing.T) {
	got := help.Sections()
	if len(got) != len(sections) {
		t.Fatalf("help has %d sections, want %d", len(got), len(sections))
	}
	for i, s := range got {
		if s.Name != sections[i] {
			t.Errorf("section %d of help is %q, want %q", i, s.Name, sections[i])
		}
		if len(s.Commands) != len(descs[i]) {
			t.Errorf("section %s of help has %d commands, want %d", s.Name, len(s.Commands), len(descs[i]))
			continue
		}
		for j, c := range s.Commands {
			d := descs[i][j]
			want := help.Command{
				Name:       d.Name,
				Params:     d.Params,
				Desc:       d.Desc,
				Hidden:     d.Hidden,
				Deprecated: d.Deprecated,
			}
			if c != want {
				t.Errorf("command %d of section %s of help is %+v, want %+v", j, s.Name, c, want)
			}
		}
	}
}
