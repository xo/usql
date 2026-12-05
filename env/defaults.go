package env

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/xo/usql/text"
)

// defaultConfig is the config.yaml that CreateConfigDir writes. Each key is
// commented out, and shows its default.
//
//go:embed defaults/config.yaml
var defaultConfig []byte

// defaultInit is the init.sql that CreateConfigDir writes. It holds only
// comments.
//
//go:embed defaults/init.sql
var defaultInit []byte

// CreateConfigDir makes the configuration directory of usql when it does not
// exist, with a config.yaml whose keys are commented out and an init.sql that
// holds only comments. It writes nothing when the directory exists, or when
// usql has no configuration directory, as when HOME is not set. It returns
// the directory.
func CreateConfigDir() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", nil
	}
	_, err = createConfigDir(dir)
	return dir, err
}

// createConfigDir makes dir, and writes config.yaml and init.sql in it, when
// dir does not exist. The files can come to hold passwords, so only the user
// can read them.
func createConfigDir(dir string) (bool, error) {
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return false, err
	}
	// Mkdir fails when dir exists, so that a directory that another usql
	// made at the same time is left alone
	switch err := os.Mkdir(dir, 0o700); {
	case errors.Is(err, fs.ErrExist):
		return false, nil
	case err != nil:
		return false, err
	}
	for _, f := range []struct {
		name string
		data []byte
	}{
		{text.ConfigName + ".yaml", defaultConfig},
		{"init.sql", defaultInit},
	} {
		if err := writeNew(filepath.Join(dir, f.name), f.data); err != nil {
			return true, err
		}
	}
	return true, nil
}

// writeNew writes data to the file name, which must not exist.
func writeNew(name string, data []byte) error {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return fmt.Errorf("writing %s: %w", name, err)
	}
	return f.Close()
}
