package readme

import (
	"testing"
)

func TestRender(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"text", "a\r\nb\r\n", "a\nb"},
		{"colors are dropped", "\x1b[32mgreen\x1b[39m\r\n", "green"},
		{"a redraw replaces the line", "db=> s\rdb=> se\x1b[K\rdb=> sel\x1b[K\r\n", "db=> sel"},
		{"erase to the end", "abcdef\r\x1b[3C\x1b[K\r\n", "abc"},
		{"up and over", "a\r\nb\x1b[1A\rc\r\n", "c\nb"},
		{"a title is dropped", "\x1b]0;title\aok\r\n", "ok"},
		{"private modes are dropped", "\x1b[?25lx\x1b[?25h\r\n", "x"},
		{"trailing blank lines", "a\r\n\r\n\r\n", "a"},
		{"trailing spaces", "a   \r\n", "a"},
		{"wide characters", "日本\r\x1b[2C\x1b[K\r\n", "日"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := RenderFrom(nil, []byte(test.in)); got != test.want {
				t.Errorf("expected %q, got: %q", test.want, got)
			}
		})
	}
}

// TestRenderFrom checks that a prompt written before the input stays on the
// row of the input, when the line editor moves the cursor past the prompt
// and does not write it again, as rline does since v0.15.0 (its D90).
func TestRenderFrom(t *testing.T) {
	before := []byte("Type \"help\" for help.\r\n\r\n\x1b[?2004h(not connected)=> ")
	b := []byte("\r\x1b[18C\\set\x1b[K\r\x1b[22C\x1b[?2004l\r\r\n\x1b[?2004h(not connected)=> ")
	want := "(not connected)=> \\set\n(not connected)=>"
	if got := RenderFrom(before, b); got != want {
		t.Errorf("RenderFrom = %q, want %q", got, want)
	}
	if got, want := RenderFrom(nil, b), "                  \\set\n(not connected)=>"; got != want {
		t.Errorf("Render = %q, want %q", got, want)
	}
}
