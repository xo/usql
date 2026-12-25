package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-billy/v5/util"
	"github.com/xo/usql/env"
)

// memTerminal is a terminal in memory, as a page in a browser gives one. The
// test writes the keys to keys, and reads what usql drew from out.
type memTerminal struct {
	keys io.Reader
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

// pagerRunner is the runner of a caller that has the pager less. It writes a
// line before the input of the pager.
type pagerRunner struct{}

// Run satisfies env.Runner.
func (pagerRunner) Run(_ context.Context, c env.Command) (int, error) {
	fmt.Fprintf(c.Stdout, "paged by %s\n", strings.Join(c.Args, " "))
	_, err := io.Copy(c.Stdout, c.Stdin)
	return 0, err
}

// LookPath satisfies env.Runner.
func (pagerRunner) LookPath(file string) (string, error) {
	if file != "less" {
		return "", fmt.Errorf("%s: not found", file)
	}
	return "/bin/less", nil
}

// TestMainPagerOfTheCaller checks that usql finds and runs the pager with the
// runner of its caller, on a terminal of the caller. PAGER comes from the Env
// of the caller, and with no PAGER usql looks for less with the runner.
func TestMainPagerOfTheCaller(t *testing.T) {
	for _, test := range []struct{ environ, want string }{
		{"PAGER=less -S", "paged by /bin/sh -c less -S\n"},
		{"LANG=C", "paged by /bin/sh -c less\n"},
	} {
		t.Run(test.environ, func(t *testing.T) {
			keys, typed := io.Pipe()
			term := &memTerminal{keys: keys}
			dir := t.TempDir()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			done := make(chan int, 1)
			go func() {
				done <- Main(ctx, Config{
					Args:     []string{"usql", "-X", "sq::memory:"},
					Stdin:    strings.NewReader(""),
					Stdout:   term,
					Stderr:   term,
					Terminal: term,
					Dir:      dir,
					Env:      []string{"HOME=" + dir, "USER=demo", "TERM=xterm-256color", "SHELL=/bin/sh", test.environ},
					Runner:   pagerRunner{},
				})
			}()
			go func() {
				_, _ = io.WriteString(typed, "with recursive t(i) as (select 1 union all select i+1 from t where i < 40) select i from t;\r")
				deadline := time.Now().Add(10 * time.Second)
				for !strings.Contains(term.String(), "(40 rows)") && time.Now().Before(deadline) {
					time.Sleep(10 * time.Millisecond)
				}
				_, _ = io.WriteString(typed, "\\q\r")
			}()
			select {
			case code := <-done:
				if out := term.String(); code != 0 || !strings.Contains(out, test.want) {
					t.Errorf("exit status %d, want 0 and %q on the terminal:\n%s", code, test.want, out)
				}
			case <-ctx.Done():
				t.Fatalf("usql did not end. The terminal holds:\n%s", term.String())
			}
		})
	}
}

// memFiles is a file system in memory, as the shell of the browser demo
// gives one.
type memFiles struct {
	fs  billy.Filesystem
	dir string
}

// abs returns name as an absolute path.
func (m *memFiles) abs(name string) string {
	if path.IsAbs(name) {
		return path.Clean(name)
	}
	return path.Join(m.dir, name)
}

// OpenFile satisfies env.Files.
func (m *memFiles) OpenFile(name string, flag int, perm fs.FileMode) (env.File, error) {
	return m.fs.OpenFile(m.abs(name), flag, perm)
}

// Stat satisfies env.Files.
func (m *memFiles) Stat(name string) (fs.FileInfo, error) {
	return m.fs.Stat(m.abs(name))
}

// ReadDir satisfies env.Files.
func (m *memFiles) ReadDir(name string) ([]fs.DirEntry, error) {
	infos, err := m.fs.ReadDir(m.abs(name))
	if err != nil {
		return nil, err
	}
	entries := make([]fs.DirEntry, len(infos))
	for i, fi := range infos {
		entries[i] = fs.FileInfoToDirEntry(fi)
	}
	return entries, nil
}

// Mkdir satisfies env.Files.
func (m *memFiles) Mkdir(name string, perm fs.FileMode) error {
	return m.fs.MkdirAll(m.abs(name), perm)
}

// Rename satisfies env.Files.
func (m *memFiles) Rename(oldname, newname string) error {
	return m.fs.Rename(m.abs(oldname), m.abs(newname))
}

// Remove satisfies env.Files.
func (m *memFiles) Remove(name string) error {
	return m.fs.Remove(m.abs(name))
}

// Getwd satisfies env.Files.
func (m *memFiles) Getwd() (string, error) {
	return m.dir, nil
}

// Chdir satisfies env.Files.
func (m *memFiles) Chdir(dir string) error {
	fi, err := m.Stat(dir)
	switch {
	case err != nil:
		return err
	case !fi.IsDir():
		return fmt.Errorf("%s: not a directory", dir)
	}
	m.dir = m.abs(dir)
	return nil
}

// TempDir satisfies env.Files.
func (m *memFiles) TempDir() string {
	return "/tmp"
}

// read returns the content of the file name, or its error.
func (m *memFiles) read(name string) string {
	buf, err := util.ReadFile(m.fs, name)
	if err != nil {
		return err.Error()
	}
	return string(buf)
}

// fakeRunner records the programs that usql runs, and runs none.
type fakeRunner struct {
	ran []env.Command
}

// Run satisfies env.Runner.
func (r *fakeRunner) Run(_ context.Context, c env.Command) (int, error) {
	r.ran = append(r.ran, c)
	fmt.Fprintln(c.Stdout, "ran", strings.Join(c.Args, " "))
	return 0, nil
}

// LookPath satisfies env.Runner.
func (r *fakeRunner) LookPath(file string) (string, error) {
	return "/bin/" + file, nil
}

// TestMainWithFilesAndRunnerOfTheCaller runs usql with the files and the
// runner of its caller, as the shell of the browser demo gives them. \i,
// \o, \cd and \! reach the files and the programs of the caller, and not
// those of the process.
func TestMainWithFilesAndRunnerOfTheCaller(t *testing.T) {
	files := &memFiles{fs: memfs.New(), dir: "/home/demo"}
	if err := files.fs.MkdirAll("/home/demo/sub", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := util.WriteFile(files.fs, "/home/demo/in.sql", []byte("\\echo included\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := files.fs.MkdirAll("/home/demo/.config/usql/charts", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := util.WriteFile(files.fs, "/home/demo/.config/usql/charts/mine.json", []byte("not a spec"), 0o644); err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	runner := new(fakeRunner)
	var stdout, stderr bytes.Buffer
	code := Main(context.Background(), Config{
		Args: []string{
			"usql", "-X",
			"-c", `\i in.sql`,
			"-c", `\o out.txt`,
			"-c", `\qecho written`,
			"-c", `\o`,
			"-c", `\cd sub`,
			"-c", `\! echo hi`,
			"-c", `\o rel.txt`,
			"-c", `\qecho relative`,
			// the error of the file shows that usql read it
			"-c", `\c sq::memory:`,
			"-c", `select 1 as n \chart spec=mine file=mine.svg`,
		},
		Stdin:  strings.NewReader(""),
		Stdout: &stdout,
		Stderr: &stderr,
		Dir:    "/home/demo",
		Env:    []string{"HOME=/home/demo", "USER=demo", "SHELL=/bin/sh"},
		Files:  files,
		Runner: runner,
	})
	if got := stderr.String(); code != 1 || !strings.Contains(got, "mine.json") || strings.Contains(got, "tried") {
		t.Fatalf("exit status %d, want 1, and the error of mine.json\nstderr:\n%s", code, got)
	}
	if got := stdout.String(); !strings.Contains(got, "included\n") || !strings.Contains(got, "ran /bin/sh -c echo hi\n") {
		t.Errorf("stdout = %q, want the line of in.sql and the line of the runner", got)
	}
	if got := files.read("/home/demo/out.txt"); got != "written\n" {
		t.Errorf("out.txt = %q, want %q", got, "written\n")
	}
	if got := files.read("/home/demo/sub/rel.txt"); got != "relative\n" {
		t.Errorf("sub/rel.txt = %q, want %q", got, "relative\n")
	}
	if len(runner.ran) != 1 || runner.ran[0].Dir != "/home/demo/sub" {
		t.Errorf("the runner ran %+v, want one program in /home/demo/sub", runner.ran)
	}
	if now, _ := os.Getwd(); now != wd {
		t.Errorf("the working directory of the process changed from %s to %s", wd, now)
	}
}

// TestMainPasswordInterrupted checks that Ctrl-C at the password prompt of -W
// ends usql with the status that a shell gives for SIGINT, so that a script
// does not take it for a success (W101).
func TestMainPasswordInterrupted(t *testing.T) {
	term := &memTerminal{keys: strings.NewReader("\x03")}
	stderr := new(bytes.Buffer)
	dir := t.TempDir()
	code := Main(context.Background(), Config{
		Args:     []string{"usql", "-X", "-W", "pg://u@127.0.0.1:1/x"},
		Stdin:    strings.NewReader(""),
		Stdout:   io.Discard,
		Stderr:   stderr,
		Terminal: term,
		Dir:      dir,
		Env:      []string{"HOME=" + dir, "USER=demo", "TERM=xterm-256color"},
	})
	if code != 130 {
		t.Errorf("status = %d, want 130", code)
	}
	if got := stderr.String(); got != "" {
		t.Errorf("expected no error, got: %q", got)
	}
}
