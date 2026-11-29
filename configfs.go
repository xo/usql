//go:build !js

package main

import (
	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/osfs"
)

// configFS returns the file system of the configuration directory dir. It
// opens only the paths under dir.
func configFS(dir string) billy.Filesystem {
	return osfs.New(dir, osfs.WithBoundOS())
}
