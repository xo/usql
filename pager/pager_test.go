package pager

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/xo/usql/env"
)

func TestWriter(t *testing.T) {
	tall := strings.Repeat("row\n", 10)
	tests := []struct {
		name  string
		cfg   Config
		input []string
		paged bool
	}{
		{"fits", Config{Width: 80, Height: 24}, []string{"a\nb\n"}, false},
		{"tall", Config{Width: 80, Height: 10}, []string{tall}, true},
		{"one short of tall", Config{Width: 80, Height: 11}, []string{tall}, false},
		{"last line without newline", Config{Width: 80, Height: 3}, []string{"a\nb\nc"}, true},
		{"wide", Config{Width: 4, Height: 24}, []string{"abcde\n"}, true},
		{"as wide as the terminal", Config{Width: 4, Height: 24}, []string{"abcd\n"}, false},
		{"wide in pieces", Config{Width: 4, Height: 24}, []string{"ab", "c", "de"}, true},
		{"wide characters", Config{Width: 5, Height: 24}, []string{"日本語\n"}, true},
		{"rune split across writes", Config{Width: 5, Height: 24}, []string{"日\xe6", "\x9c\xac語\n"}, true},
		{"escape codes take no room", Config{Width: 4, Height: 24}, []string{"\x1b[1;31mabcd\x1b[0m\n"}, false},
		{"osc takes no room", Config{Width: 4, Height: 24}, []string{"\x1b]8;;http://example.com/\x1b\\ab\x1b]8;;\x07\n"}, false},
		{"tab", Config{Width: 8, Height: 24}, []string{"a\tb\n"}, true},
		{"min lines holds back", Config{Width: 80, Height: 5, MinLines: 20}, []string{tall}, false},
		{"min lines reached", Config{Width: 80, Height: 5, MinLines: 10}, []string{tall}, true},
		{"min lines holds back wide", Config{Width: 4, Height: 24, MinLines: 2}, []string{"abcdef\n"}, false},
		{"always", Config{Always: true}, []string{"a\n"}, true},
		{"always with no output", Config{Always: true}, nil, false},
		{"size not known", Config{}, []string{tall}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg, paged := sh(t, test.cfg)
			var out bytes.Buffer
			w := New(&out, cfg)
			for _, s := range test.input {
				if _, err := w.Write([]byte(s)); err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
			}
			if err := w.Close(); err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			want := strings.Join(test.input, "")
			got, other := out.String(), paged()
			if test.paged {
				got, other = other, got
			}
			if got != want {
				t.Errorf("expected %q, got: %q", want, got)
			}
			if other != "" {
				t.Errorf("expected nothing on the other side, got: %q", other)
			}
		})
	}
}

func TestWriterNoCommand(t *testing.T) {
	var out bytes.Buffer
	w := New(&out, Config{Always: true})
	if _, err := w.Write([]byte("a\n")); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if out.String() != "a\n" {
		t.Errorf("expected the output to go straight out, got: %q", out.String())
	}
	if err := w.Close(); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestWriterQuit(t *testing.T) {
	cfg, _ := sh(t, Config{Always: true})
	cfg.Command = "exit 0"
	var out bytes.Buffer
	w := New(&out, cfg)
	// enough to fill the pipe after the pager is gone
	line := []byte(strings.Repeat("x", 1023) + "\n")
	for range 1024 {
		if _, err := w.Write(line); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("expected no output, got %d bytes", out.Len())
	}
}

func TestWriterNoShell(t *testing.T) {
	cfg, _ := sh(t, Config{Width: 80, Height: 2})
	t.Setenv("USQL_SHELL", filepath.Join(t.TempDir(), "missing"))
	var out bytes.Buffer
	w := New(&out, cfg)
	if _, err := w.Write([]byte("a\nb\nc\n")); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if _, err := w.Write([]byte("d\n")); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if err := w.Close(); err == nil {
		t.Errorf("expected an error")
	}
	if want := "a\nb\nc\nd\n"; out.String() != want {
		t.Errorf("expected %q, got: %q", want, out.String())
	}
}

func TestWriterNoTerminal(t *testing.T) {
	cfg, _ := sh(t, Config{Always: true})
	cfg.Terminal = func(func(stdout, stderr io.Writer) error) error {
		return errors.New("not a file")
	}
	var out bytes.Buffer
	w := New(&out, cfg)
	if _, err := w.Write([]byte("a\n")); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if err := w.Close(); err == nil || !strings.Contains(err.Error(), "not a file") {
		t.Errorf("expected the error of Terminal, got: %v", err)
	}
	if want := "a\n"; out.String() != want {
		t.Errorf("expected %q, got: %q", want, out.String())
	}
}

func TestWriterFailingPager(t *testing.T) {
	cfg, _ := sh(t, Config{Always: true})
	cfg.Command = "exit 3"
	w := New(new(bytes.Buffer), cfg)
	if _, err := w.Write([]byte("a\n")); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if err := w.Close(); err == nil || !strings.Contains(err.Error(), `running the pager "exit 3"`) {
		t.Errorf("expected the error to name the pager, got: %v", err)
	}
}

// TestWriterPagerNotRun runs a pager that the shell cannot run, because it
// does not exist or is not executable. The output goes to out, all of it and
// in order, and Close reports the exit status of the shell once.
func TestWriterPagerNotRun(t *testing.T) {
	dir := t.TempDir()
	notExec := filepath.Join(dir, "not-executable")
	if err := os.WriteFile(notExec, []byte("cat\n"), 0o600); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	small := []string{"a\n", "b\n", "c\n", "d\n"}
	// more than a pipe holds, so that a write fails after the pager exits
	var large []string
	for i := range 4096 {
		large = append(large, fmt.Sprintf("%04d %s\n", i, strings.Repeat("x", 250)))
	}
	tests := []struct {
		name    string
		command string
		code    int
		cfg     Config
		input   []string
	}{
		{"not found", filepath.Join(dir, "missing"), 127, Config{Always: true}, small},
		{"not found when tall", filepath.Join(dir, "missing"), 127, Config{Width: 80, Height: 2}, small},
		{"not found with large output", filepath.Join(dir, "missing"), 127, Config{Always: true}, large},
		{"not executable", notExec, 126, Config{Always: true}, small},
		{"not executable with large output", notExec, 126, Config{Width: 80, Height: 2}, large},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg, paged := sh(t, test.cfg)
			cfg.Command = test.command
			var out bytes.Buffer
			w := New(&out, cfg)
			for _, s := range test.input {
				if _, err := w.Write([]byte(s)); err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
			}
			err := w.Close()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != test.code {
				t.Errorf("expected the exit status %d, got: %v", test.code, err)
			}
			if err != nil && !strings.Contains(err.Error(), "running the pager") {
				t.Errorf("expected the error to name the pager, got: %v", err)
			}
			if want := strings.Join(test.input, ""); out.String() != want {
				t.Errorf("expected all %d bytes of the output in order, got %d bytes", len(want), out.Len())
			}
			// the shell writes its own error to the terminal, and no output
			if got := paged(); strings.Contains(got, "a\n") || strings.Contains(got, "xxx") {
				t.Errorf("expected no output on the terminal of the pager, got: %q", got)
			}
		})
	}
}

// TestWriterPagerReadsLarge sends more output than pipeSize to a pager that
// reads it. All of it goes to the pager, and none to out.
func TestWriterPagerReadsLarge(t *testing.T) {
	cfg, paged := sh(t, Config{Always: true})
	var out bytes.Buffer
	w := New(&out, cfg)
	line := []byte(strings.Repeat("x", 1023) + "\n")
	for range 2 * pipeSize / len(line) {
		if _, err := w.Write(line); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("expected no output, got %d bytes", out.Len())
	}
	if got, want := len(paged()), 2*pipeSize; got != want {
		t.Errorf("expected %d bytes in the pager, got %d", want, got)
	}
}

// runner is a runner of the caller of usql, which runs run.
type runner func(c env.Command) (int, error)

// Run satisfies env.Runner.
func (r runner) Run(_ context.Context, c env.Command) (int, error) {
	return r(c)
}

// LookPath satisfies env.Runner.
func (runner) LookPath(file string) (string, error) {
	return "/bin/" + file, nil
}

// TestWriterRunner runs the pager with the runner of the caller of usql, as
// the browser demo does. The errors of that runner are not of os/exec.
func TestWriterRunner(t *testing.T) {
	const input = "a\nb\nc\n"
	tests := []struct {
		name  string
		run   runner
		out   string
		paged string
		err   string
	}{
		{"reads", func(c env.Command) (int, error) {
			_, err := io.Copy(c.Stdout, c.Stdin)
			return 0, err
		}, "", input, ""},
		{"quits", func(env.Command) (int, error) { return 0, nil }, "", "", ""},
		{"fails", func(env.Command) (int, error) { return 3, errors.New("status 3") }, "", "", "status 3"},
		{"not found", func(env.Command) (int, error) { return 127, errors.New("status 127") }, input, "", "status 127"},
		{"not started", func(env.Command) (int, error) { return -1, errors.New("no program") }, input, "", "no program"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var args []string
			env.SetRunner(runner(func(c env.Command) (int, error) {
				args = c.Args
				return test.run(c)
			}))
			t.Cleanup(func() { env.SetRunner(nil) })
			t.Setenv("USQL_SHELL", "/bin/hail")
			var out, tty bytes.Buffer
			w := New(&out, Config{Command: "less -S", Always: true, Terminal: func(fn func(stdout, stderr io.Writer) error) error {
				return fn(&tty, &tty)
			}})
			for line := range strings.Lines(input) {
				if _, err := w.Write([]byte(line)); err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
			}
			switch err := w.Close(); {
			case test.err == "" && err != nil:
				t.Errorf("expected no error, got: %v", err)
			case test.err != "" && (err == nil || !strings.Contains(err.Error(), test.err)):
				t.Errorf("expected the error %q, got: %v", test.err, err)
			}
			if out.String() != test.out || tty.String() != test.paged {
				t.Errorf("expected the output %q and the terminal %q, got: %q and %q", test.out, test.paged, out.String(), tty.String())
			}
			if want := []string{"/bin/hail", "-c", "less -S"}; !slices.Equal(args, want) {
				t.Errorf("expected the runner to run %q, got: %q", want, args)
			}
		})
	}
}

// sh adds to cfg a pager that copies its input to a file, and returns a func
// that reads the file.
func sh(t *testing.T, cfg Config) (Config, func() string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the test pager is a sh command")
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh")
	}
	name := filepath.Join(t.TempDir(), "paged")
	f, err := os.Create(name)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	t.Cleanup(func() { f.Close() })
	t.Setenv("USQL_SHELL", "sh")
	cfg.Command = "cat"
	cfg.Terminal = func(fn func(stdout, stderr io.Writer) error) error {
		return fn(f, f)
	}
	return cfg, func() string {
		buf, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		return string(buf)
	}
}
