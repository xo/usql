package drivers

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo/usql/env"
)

// TestURLFilesOfProgram checks that a path that names no driver opens a
// file of the files that a program gives usql, from the working directory of
// those files, as in the demo of usql.app, and that the URL of the driver
// holds the absolute path of the file (W84). The files of the process have
// no such file, so a path that dburl looked for there would not exist.
func TestURLFilesOfProgram(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the files of the test have paths of Unix")
	}
	t.Chdir(t.TempDir())
	files := &rootFiles{root: t.TempDir(), wd: "/home/user"}
	if err := os.MkdirAll(files.real("/home/user"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(files.real("/home/user/books.db"), []byte("SQLite format 3\000"), 0o600); err != nil {
		t.Fatal(err)
	}
	env.SetFiles(files)
	t.Cleanup(func() { env.SetFiles(nil) })
	for _, name := range []string{"books.db", "./books.db", "/home/user/books.db"} {
		u, err := URL(name)
		if err != nil {
			t.Errorf("URL(%q): %v", name, err)
			continue
		}
		if u.SchemeName != sqliteScheme || u.DSN != "/home/user/books.db" {
			t.Errorf("URL(%q) = scheme %q, dsn %q, want %q, %q", name, u.SchemeName, u.DSN, sqliteScheme, "/home/user/books.db")
		}
	}
	// a database that the driver creates gets the absolute path too
	if u, err := URL("sq:new.db"); err != nil || u.DSN != "/home/user/new.db" {
		t.Errorf(`URL("sq:new.db") = %v, %v, want the dsn /home/user/new.db`, u, err)
	}
	if _, err := URL("missing.db"); err == nil || !strings.Contains(err.Error(), "missing.db does not exist") {
		t.Errorf(`URL("missing.db") = %v, want the error that the file does not exist`, err)
	}
}

// rootFiles are the files of a program under the directory root of the
// process, with the working directory wd, as a path of those files.
type rootFiles struct {
	root, wd string
}

// real returns the path in the process of the path name of the files.
func (f *rootFiles) real(name string) string {
	if !path.IsAbs(name) {
		name = path.Join(f.wd, name)
	}
	return filepath.Join(f.root, filepath.FromSlash(name))
}

// OpenFile satisfies [env.Files].
func (f *rootFiles) OpenFile(name string, flag int, perm fs.FileMode) (env.File, error) {
	return os.OpenFile(f.real(name), flag, perm)
}

// Stat satisfies [env.Files].
func (f *rootFiles) Stat(name string) (fs.FileInfo, error) {
	return os.Stat(f.real(name))
}

// ReadDir satisfies [env.Files].
func (f *rootFiles) ReadDir(name string) ([]fs.DirEntry, error) {
	return os.ReadDir(f.real(name))
}

// Mkdir satisfies [env.Files].
func (f *rootFiles) Mkdir(name string, perm fs.FileMode) error {
	return os.Mkdir(f.real(name), perm)
}

// Rename satisfies [env.Files].
func (f *rootFiles) Rename(oldname, newname string) error {
	return os.Rename(f.real(oldname), f.real(newname))
}

// Remove satisfies [env.Files].
func (f *rootFiles) Remove(name string) error {
	return os.Remove(f.real(name))
}

// Getwd satisfies [env.Files].
func (f *rootFiles) Getwd() (string, error) {
	return f.wd, nil
}

// Chdir satisfies [env.Files].
func (f *rootFiles) Chdir(string) error {
	return errors.ErrUnsupported
}

// TempDir satisfies [env.Files].
func (f *rootFiles) TempDir() string {
	return "/tmp"
}
