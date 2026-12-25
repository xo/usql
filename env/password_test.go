package env

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestReadPassword runs password commands through sh. The command reads its
// input on its standard input, and the first line of its output is the
// password. A status other than 0, or no output, gives no password and no
// error. A command that runs too long is stopped, and the error names it. Only
// that command has a short limit, because a busy macOS machine can take more
// than 200ms to start a process.
func TestReadPassword(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are for sh")
	}
	t.Setenv("USQL_SHELL", "sh")
	dir := t.TempDir()
	in := filepath.Join(dir, "in")
	for _, test := range []struct {
		name, command, want, wantErr, wantStderr string

		timeout time.Duration
	}{
		{"password", "cat > '" + in + "'; printf 'P4ss word\\nsecond\\n'", "P4ss word", "", "", time.Minute},
		{"crlf", `printf 'pw\r\n'`, "pw", "", "", time.Minute},
		{"no newline", `printf pw`, "pw", "", "", time.Minute},
		{"exit status", "echo pw; echo not found >&2; exit 1", "", "", "not found\n", time.Minute},
		{"no output", "true", "", "", "", time.Minute},
		{"empty line", "echo", "", "", "", time.Minute},
		{"timeout", "sleep 5", "", `the password command "sleep 5" did not end in 200ms, so it was stopped`, "", 200 * time.Millisecond},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stderr bytes.Buffer
			start := time.Now()
			got, err := ReadPassword(context.Background(), test.command, []byte("protocol=postgres\nhost=db\n"), &stderr, test.timeout)
			switch {
			case test.wantErr == "" && err != nil:
				t.Fatalf("ReadPassword: %v", err)
			case test.wantErr != "" && (err == nil || err.Error() != test.wantErr):
				t.Fatalf("ReadPassword error = %v, want %q", err, test.wantErr)
			}
			if got != test.want {
				t.Errorf("password = %q, want %q", got, test.want)
			}
			if stderr.String() != test.wantStderr {
				t.Errorf("stderr = %q, want %q", stderr.String(), test.wantStderr)
			}
			if d := time.Since(start); test.wantErr != "" && d > 3*time.Second {
				t.Errorf("ReadPassword took %v to stop the command", d)
			}
		})
	}
	buf, err := os.ReadFile(in)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(buf), "protocol=postgres\nhost=db\n"; got != want {
		t.Errorf("input = %q, want %q", got, want)
	}
}

// TestPasswordCommand checks that the password command of a named connection
// wins over the setting password_command, and that setting the connection
// again removes it.
func TestPasswordCommand(t *testing.T) {
	v := NewDefaultVars()
	name := writeConfig(t, `
usql:
  password_command: op read op://Databases/default/password
connections:
  ora:
    protocol: oracle
    username: system
    hostname: localhost
    port: 1521
    database: free
    password_command: op read op://Databases/ora-prod/password
  pg: postgres://localhost/db
`)
	if errs := v.LoadConfig(name, nil); len(errs) != 0 {
		t.Fatalf("errors: %v", errs)
	}
	for _, test := range []struct {
		name, want string
	}{
		{"ora", "op read op://Databases/ora-prod/password"},
		{"pg", "op read op://Databases/default/password"},
		{"postgres://localhost/db", "op read op://Databases/default/password"},
		{"", "op read op://Databases/default/password"},
	} {
		if got := v.PasswordCommand(test.name); got != test.want {
			t.Errorf("PasswordCommand(%q) = %q, want %q", test.name, got, test.want)
		}
	}
	// the URL leaves out the command
	if got, _ := v.GetConn("ora"); len(got) != 1 || strings.Contains(got[0], "password_command") || got[0] != "oracle://system@localhost:1521/free" {
		t.Errorf("ora = %q", got)
	}
	if got, want := v.SettingText("password_command"), `"op read op://Databases/default/password"`; got != want {
		t.Errorf("SettingText = %q, want %q", got, want)
	}
	if err := v.SetConn("ora", "oracle://system@localhost/free"); err != nil {
		t.Fatal(err)
	}
	if got, want := v.PasswordCommand("ora"), "op read op://Databases/default/password"; got != want {
		t.Errorf("after SetConn: PasswordCommand = %q, want %q", got, want)
	}
}
