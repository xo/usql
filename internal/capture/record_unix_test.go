//go:build linux || darwin

package capture

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestReadyWaitsThroughPause starts a program that pauses for longer than
// the quiet period before its prompt, as usql can on a slow machine. With
// Ready set, the prompt is in the startup output, and not in the answer to
// the first step. The terminal turns each \n into \r\n.
func TestReadyWaitsThroughPause(t *testing.T) {
	const script = `printf 'probe'; sleep 1; printf 'banner\nx=> '; read line; printf 'got %s\n' "$line"`
	for _, test := range []struct {
		ready string
		want  string
	}{
		{"", "probe"},
		{"=> ", "probebanner\r\nx=> "},
	} {
		tr, err := Record(context.Background(), "/bin/sh", Session{
			Name:  "pause",
			Args:  []string{"-c", script},
			Quiet: 200 * time.Millisecond,
			Ready: test.ready,
			Steps: []Step{{Send: "q" + KeyEnter, Wait: 2 * time.Second}},
		})
		if err != nil {
			t.Fatalf("Ready %q: %v", test.ready, err)
		}
		if got := string(tr.Exchanges[0].Recv); got != test.want {
			t.Errorf("Ready %q: the startup output is %q, want %q", test.ready, got, test.want)
		}
		if got := string(tr.Exchanges[1].Recv); !strings.Contains(got, "got q") {
			t.Errorf("Ready %q: the answer to the first step is %q, want it to hold %q", test.ready, got, "got q")
		}
	}
}
