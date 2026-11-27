package handler

import (
	"errors"
	"testing"

	"github.com/xo/usql/env"
	"github.com/xo/usql/text"
)

// TestPasswordDSN checks the URL that -W asks a password for: a URL as it
// is, the URL of a named connection, and no URL for a named connection of a
// driver and its parameters.
func TestPasswordDSN(t *testing.T) {
	for name, vals := range map[string][]string{
		"pwurl":    {"pg://app@localhost/app"},
		"pwparams": {"postgres", "host=localhost dbname=app"},
	} {
		if err := env.Vars().SetConn(name, vals...); err != nil {
			t.Fatalf("setting the connection %s: %v", name, err)
		}
		t.Cleanup(func() { _ = env.Vars().SetConn(name) })
	}
	tests := []struct {
		dsn, want string
		err       error
	}{
		{"pg://app@localhost/other", "pg://app@localhost/other", nil},
		{"pwurl", "pg://app@localhost/app", nil},
		{"pwparams", "", text.ErrNamedConnectionIsNotAURL},
		{"", "", text.ErrMissingDSN},
	}
	for _, test := range tests {
		got, err := passwordDSN(test.dsn)
		if got != test.want || !errors.Is(err, test.err) {
			t.Errorf("passwordDSN(%q) = %q, %v, want %q, %v", test.dsn, got, err, test.want, test.err)
		}
	}
}
