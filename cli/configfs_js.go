//go:build js

package cli

import (
	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/osfs"
)

// configFS returns the file system of the configuration directory dir. A
// browser has no file system that Go can open, and go-billy's osfs for js
// keeps the files in memory, so the directory starts empty (W84).
func configFS(dir string) billy.Filesystem {
	return osfs.New(dir)
}

// osFiles is false, because the os package reaches no file system in a
// browser. usql then makes no directory, and keeps its history in memory.
const osFiles = false
