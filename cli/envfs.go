package cli

import (
	"io/fs"
	"path/filepath"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-billy/v5/util"
	"github.com/xo/usql/env"
)

// envFS reads the files below dir from the files that the caller of usql
// gives. It is for the specs of charts.path, which usql only reads. The file
// system in it holds a copy of each file that usql opened.
type envFS struct {
	billy.Filesystem
	dir string
}

// newEnvFS returns the files below dir.
func newEnvFS(dir string) envFS {
	return envFS{Filesystem: memfs.New(), dir: dir}
}

// Stat satisfies billy.Basic.
func (f envFS) Stat(name string) (fs.FileInfo, error) {
	return env.Stat(filepath.Join(f.dir, name))
}

// Open satisfies billy.Basic.
func (f envFS) Open(name string) (billy.File, error) {
	data, err := env.ReadFile(filepath.Join(f.dir, name))
	if err != nil {
		return nil, err
	}
	if err := util.WriteFile(f.Filesystem, name, data, 0o600); err != nil {
		return nil, err
	}
	return f.Filesystem.Open(name)
}

// Chroot satisfies billy.Chroot.
func (f envFS) Chroot(name string) (billy.Filesystem, error) {
	return newEnvFS(filepath.Join(f.dir, name)), nil
}
