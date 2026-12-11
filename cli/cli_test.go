package cli

import (
	"bytes"
	"context"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// memTerminal is a terminal in memory, as a page in a browser gives one. The
// test writes the keys to keys, and reads what usql drew from out.
type memTerminal struct {
	keys *io.PipeReader
	mu   sync.Mutex
	out  bytes.Buffer
}

// Read satisfies io.Reader.
func (t *memTerminal) Read(p []byte) (int, error) {
	return t.keys.Read(p)
}

// Write satisfies io.Writer.
func (t *memTerminal) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.out.Write(p)
}

// Size satisfies rline.Terminal.
func (t *memTerminal) Size() (int, int) {
	return 80, 24
}

// String returns what usql drew.
func (t *memTerminal) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.out.String()
}

// TestMainOnATerminalOfTheCaller runs usql on a terminal that the caller
// gives, with no file descriptor, as the browser demo does. usql is
// interactive there: it draws its prompt, runs what is typed, writes the
// result to the terminal, and ends at \q with the status 0.
func TestMainOnATerminalOfTheCaller(t *testing.T) {
	keys, typed := io.Pipe()
	term := &memTerminal{keys: keys}
	var stderr bytes.Buffer
	dir := t.TempDir()
	done := make(chan int, 1)
	go func() {
		done <- Main(context.Background(), Config{
			Args:     []string{"usql", "-X", "sq::memory:"},
			Stdin:    strings.NewReader(""),
			Stdout:   io.Discard,
			Stderr:   &stderr,
			Terminal: term,
			Dir:      dir,
			Env:      []string{"HOME=" + dir, "USER=demo", "TERM=xterm-256color"},
		})
	}()
	go func() {
		_, _ = io.WriteString(typed, "select 41 + 1 as answer;\r")
		// the result is drawn before \q is typed, so that the test reads it
		// whatever rline does with input that comes in one read
		deadline := time.Now().Add(10 * time.Second)
		for !strings.Contains(term.String(), "(1 row)") && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		_, _ = io.WriteString(typed, "\\q\r")
	}()
	select {
	case code := <-done:
		if code != 0 {
			t.Errorf("exit status %d, want 0\nstderr:\n%s", code, stderr.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("usql did not end. The terminal holds:\n%s", term.String())
	}
	out := term.String()
	for _, want := range []string{"answer", "42", "(1 row)"} {
		if !strings.Contains(out, want) {
			t.Errorf("the terminal does not hold %q:\n%s", want, out)
		}
	}
}
