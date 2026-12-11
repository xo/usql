//go:build !js

package cli

import (
	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/osfs"
)

// configFS returns the file system of the configuration directory dir. It
// opens only the paths under dir.
func configFS(dir string) billy.Filesystem {
	return osfs.New(dir, osfs.WithBoundOS())
}

// osFiles is true where the os package reaches a file system, so that usql
// can make its configuration directory and the directory of its history.
const osFiles = true
