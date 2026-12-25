package env

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Files is the file system that usql reads and writes: its scripts, its
// output, its configuration and its temporary files. A name is absolute, or
// relative to the working directory of the Files. The files of the process
// are the default. A program that runs usql inside itself, such as the hail
// shell in a browser, gives its own (W84).
type Files interface {
	// OpenFile opens the file name with the flags and the mode of
	// os.OpenFile.
	OpenFile(name string, flag int, perm fs.FileMode) (File, error)
	// Stat returns the information of the file name, following a symbolic
	// link.
	Stat(name string) (fs.FileInfo, error)
	// ReadDir returns the entries of the directory name, sorted by name.
	ReadDir(name string) ([]fs.DirEntry, error)
	// Mkdir makes the directory name.
	Mkdir(name string, perm fs.FileMode) error
	// Rename renames the file oldname to newname.
	Rename(oldname, newname string) error
	// Remove removes the file or the empty directory name.
	Remove(name string) error
	// Getwd returns the working directory, as an absolute path.
	Getwd() (string, error)
	// Chdir changes the working directory to dir.
	Chdir(dir string) error
	// TempDir returns the directory of temporary files.
	TempDir() string
}

// File is a file of [Files]. An *os.File is one.
type File interface {
	io.ReadWriteCloser
	// Name returns the name of the file, as it was opened.
	Name() string
}

// Command is a program that usql runs, such as the shell for \!.
type Command struct {
	// Args holds the program and its arguments.
	Args []string
	// Stdin, Stdout and Stderr are the standard input, output and error of
	// the program.
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	// Env is the environment of the program, as NAME=value strings.
	Env []string
	// Dir is the working directory of the program. An empty Dir is the
	// working directory of usql.
	Dir string
}

// Runner runs the programs of usql: the shell of \!, of a backtick and of
// \o |, the pager, the editor and the password command. The programs of the process are
// the default. A program that runs usql inside itself gives its own (W84).
type Runner interface {
	// Run runs the program of c, and returns its exit status: 128 plus the
	// number of the signal that ended it, or -1 when it could not start.
	// The error is nil when the status is 0.
	Run(ctx context.Context, c Command) (int, error)
	// LookPath finds the program file, as exec.LookPath does.
	LookPath(file string) (string, error)
}

var (
	// files is the file system of usql.
	files Files = osFiles{}
	// runner runs the programs of usql.
	runner Runner = osRunner{}
	// stdin, stdout and stderr are the streams of usql, which a program
	// that uses the terminal, such as the shell of \! or the editor, gets.
	stdin  io.Reader = os.Stdin
	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
)

// SetStdio sets the streams of usql, which a program that uses the terminal,
// such as the shell of \! or the editor, gets. A nil stream is the stream of
// the process.
func SetStdio(in io.Reader, out, errOut io.Writer) {
	stdin, stdout, stderr = in, out, errOut
	if in == nil {
		stdin = os.Stdin
	}
	if out == nil {
		stdout = os.Stdout
	}
	if errOut == nil {
		stderr = os.Stderr
	}
}

// Stdio returns the standard output and the standard error of usql, which a
// program that uses the terminal gets.
func Stdio() (io.Writer, io.Writer) {
	return stdout, stderr
}

// SetFiles sets the file system of usql. With nil, usql uses the files of
// the process.
func SetFiles(f Files) {
	if f == nil {
		f = osFiles{}
	}
	files = f
}

// SetRunner sets what runs the programs of usql. With nil, usql runs the
// programs of the process.
func SetRunner(r Runner) {
	if r == nil {
		r = osRunner{}
	}
	runner = r
}

// ProcessFiles reports whether usql reaches the files of the process, which
// the line editor writes its history file to.
func ProcessFiles() bool {
	_, ok := files.(osFiles)
	return ok
}

// Open opens the file name for reading, as os.Open does.
func Open(name string) (File, error) {
	return files.OpenFile(name, os.O_RDONLY, 0)
}

// Create creates or truncates the file name for writing, as os.Create does,
// with the mode 0644.
func Create(name string) (File, error) {
	return files.OpenFile(name, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0o644)
}

// CreateNew creates the file name for writing, and fails when it exists.
func CreateNew(name string, perm fs.FileMode) (File, error) {
	return files.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
}

// ReadFile returns the content of the file name.
func ReadFile(name string) ([]byte, error) {
	f, err := files.OpenFile(name, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// WriteFile writes data to the file name, which it creates with perm or
// truncates, as os.WriteFile does.
func WriteFile(name string, data []byte, perm fs.FileMode) error {
	f, err := files.OpenFile(name, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// Stat returns the information of the file name.
func Stat(name string) (fs.FileInfo, error) {
	return files.Stat(name)
}

// ReadDir returns the entries of the directory name.
func ReadDir(name string) ([]fs.DirEntry, error) {
	return files.ReadDir(name)
}

// Mkdir makes the directory name.
func Mkdir(name string, perm fs.FileMode) error {
	return files.Mkdir(name, perm)
}

// MkdirAll makes the directory name and the directories above it that do
// not exist, as os.MkdirAll does.
func MkdirAll(name string, perm fs.FileMode) error {
	if _, ok := files.(osFiles); ok {
		return os.MkdirAll(name, perm)
	}
	switch fi, err := files.Stat(name); {
	case err == nil && fi.IsDir():
		return nil
	case err == nil:
		return &fs.PathError{Op: "mkdir", Path: name, Err: syscall.ENOTDIR}
	}
	if parent := filepath.Dir(name); parent != name {
		if err := MkdirAll(parent, perm); err != nil {
			return err
		}
	}
	if err := files.Mkdir(name, perm); err != nil {
		// another call made it in the meantime
		if fi, serr := files.Stat(name); serr == nil && fi.IsDir() {
			return nil
		}
		return err
	}
	return nil
}

// Rename renames the file oldname to newname.
func Rename(oldname, newname string) error {
	return files.Rename(oldname, newname)
}

// Remove removes the file name.
func Remove(name string) error {
	return files.Remove(name)
}

// Getwd returns the working directory of usql.
func Getwd() (string, error) {
	return files.Getwd()
}

// CreateTemp creates a new temporary file in dir, or in the directory of
// temporary files when dir is empty, as os.CreateTemp does. The last * of
// pattern becomes a random string.
func CreateTemp(dir, pattern string) (File, error) {
	if _, ok := files.(osFiles); ok {
		return os.CreateTemp(dir, pattern)
	}
	if dir == "" {
		dir = files.TempDir()
	}
	prefix, suffix := pattern, ""
	if i := strings.LastIndex(pattern, "*"); i != -1 {
		prefix, suffix = pattern[:i], pattern[i+1:]
	}
	for range 100 {
		var b [6]byte
		if _, err := rand.Read(b[:]); err != nil {
			return nil, err
		}
		name := filepath.Join(dir, prefix+hex.EncodeToString(b[:])+suffix)
		f, err := CreateNew(name, 0o600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		return f, err
	}
	return nil, &fs.PathError{Op: "createtemp", Path: filepath.Join(dir, pattern), Err: fs.ErrExist}
}

// run runs the program of c with the runner of usql. An empty Dir is the
// working directory of usql.
func run(ctx context.Context, c Command) (int, error) {
	if c.Dir == "" {
		c.Dir, _ = files.Getwd()
	}
	return runner.Run(ctx, c)
}

// LookPath finds the program file with the runner of usql.
func LookPath(file string) (string, error) {
	return runner.LookPath(file)
}

// Waiter waits for a program to end.
type Waiter interface {
	// Wait waits for the program to end, and returns the error of its run.
	Wait() error
}

// pipe starts the program of c, and returns its standard input, which the
// caller closes, and the Waiter of the program. A write after the program
// stopped reading fails with an error that wraps syscall.EPIPE.
func pipe(c Command) (io.WriteCloser, Waiter, error) {
	if c.Dir == "" {
		c.Dir, _ = files.Getwd()
	}
	if _, ok := runner.(osRunner); ok {
		return osPipe(c)
	}
	r, w := io.Pipe()
	c.Stdin = r
	p := &piped{done: make(chan struct{})}
	go func() {
		defer close(p.done)
		if code, err := runner.Run(context.Background(), c); err != nil {
			p.err = &statusError{code: code, err: err}
		}
		// the program reads no more
		_ = r.CloseWithError(syscall.EPIPE)
	}()
	return w, p, nil
}

// piped is a program that reads what usql writes to it.
type piped struct {
	done chan struct{}
	err  error
}

// statusError is the error of a program that the runner of the caller ran,
// with its exit status, as an [exec.ExitError] has.
type statusError struct {
	code int
	err  error
}

// Error satisfies the [error] interface.
func (e *statusError) Error() string {
	return e.err.Error()
}

// Unwrap returns the error of the runner.
func (e *statusError) Unwrap() error {
	return e.err
}

// ExitCode returns the exit status of the program. For a program that could
// not start, it is 127, as a shell gives it.
func (e *statusError) ExitCode() int {
	if e.code == -1 {
		return 127
	}
	return e.code
}

// Wait satisfies [Waiter].
func (p *piped) Wait() error {
	<-p.done
	return p.err
}

// osFiles is the file system of the process.
type osFiles struct{}

// OpenFile satisfies [Files].
func (osFiles) OpenFile(name string, flag int, perm fs.FileMode) (File, error) {
	return os.OpenFile(name, flag, perm)
}

// Stat satisfies [Files].
func (osFiles) Stat(name string) (fs.FileInfo, error) {
	return os.Stat(name)
}

// ReadDir satisfies [Files].
func (osFiles) ReadDir(name string) ([]fs.DirEntry, error) {
	return os.ReadDir(name)
}

// Mkdir satisfies [Files].
func (osFiles) Mkdir(name string, perm fs.FileMode) error {
	return os.Mkdir(name, perm)
}

// Rename satisfies [Files].
func (osFiles) Rename(oldname, newname string) error {
	return os.Rename(oldname, newname)
}

// Remove satisfies [Files].
func (osFiles) Remove(name string) error {
	return os.Remove(name)
}

// Getwd satisfies [Files].
func (osFiles) Getwd() (string, error) {
	return os.Getwd()
}

// Chdir satisfies [Files].
func (osFiles) Chdir(dir string) error {
	return os.Chdir(dir)
}

// TempDir satisfies [Files].
func (osFiles) TempDir() string {
	return os.TempDir()
}

// osRunner runs the programs of the process.
type osRunner struct{}

// Run satisfies [Runner]. A program that the program started, and that keeps
// the output of the program open, does not keep usql waiting for more than
// a second after the program ends.
func (osRunner) Run(ctx context.Context, c Command) (int, error) {
	cmd := osCommand(ctx, c)
	cmd.Stdin = c.Stdin
	err := cmd.Run()
	return exitCode(err), err
}

// LookPath satisfies [Runner].
func (osRunner) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

// osCommand returns the command of the process for c, with no standard
// input.
func osCommand(ctx context.Context, c Command) *exec.Cmd {
	cmd := exec.CommandContext(ctx, c.Args[0], c.Args[1:]...)
	cmd.Stdout, cmd.Stderr, cmd.Env, cmd.Dir = c.Stdout, c.Stderr, c.Env, c.Dir
	cmd.WaitDelay = time.Second
	return cmd
}

// osPipe starts the program of c in the process, and returns its standard
// input.
func osPipe(c Command) (io.WriteCloser, Waiter, error) {
	cmd := osCommand(context.Background(), c)
	// the program runs until its input ends, so it waits for no delay
	cmd.WaitDelay = 0
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}
	return in, cmd, nil
}
