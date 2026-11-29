package handler

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/xo/dburl"
	"github.com/xo/rline"
	"github.com/xo/usql/env"
	"github.com/xo/usql/feed"
	"github.com/xo/usql/text"
)

// passwordScript is a password command for the tests. It writes its standard
// input to the file of its first argument, and its second argument to its
// standard output. A third argument is its exit status.
const passwordScript = `cat > "$1"
printf '%s\n' "$2"
exit "${3:-0}"
`

// passwordHandler returns a handler for the tests of the password command,
// whose standard error is stderr, and a function that returns a password
// command. The command writes its input to the file in, prints pass, and
// exits with status.
func passwordHandler(t *testing.T, stderr *bytes.Buffer) (*Handler, func(in, pass, status string) string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the password command is a script of sh")
	}
	t.Setenv("USQL_SHELL", "sh")
	script := filepath.Join(t.TempDir(), "password.sh")
	if err := os.WriteFile(script, []byte(passwordScript), 0o600); err != nil {
		t.Fatal(err)
	}
	l, err := rline.New(
		rline.WithStdin(strings.NewReader("")),
		rline.WithStdout(new(bytes.Buffer)),
		rline.WithStderr(stderr),
		rline.WithColor(false),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	h, err := New(l, feed.NewLines(strings.NewReader("")), &user.User{Username: "osuser"}, ".", memfs.New(), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = env.Vars().SetSetting("password_command", "") })
	quote := func(s string) string {
		return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
	}
	return h, func(in, pass, status string) string {
		return "sh " + quote(script) + " " + quote(in) + " " + quote(pass) + " " + status
	}
}

// password returns the password of u, and whether u has one.
func password(u *dburl.URL) (string, bool) {
	if u.User == nil {
		return "", false
	}
	return u.User.Password()
}

// TestCommandPassword checks that a URL with no password takes the password
// that the password command gives, and that the command reads the parts of
// the URL on its standard input.
func TestCommandPassword(t *testing.T) {
	var stderr bytes.Buffer
	h, command := passwordHandler(t, &stderr)
	dir := t.TempDir()
	for _, test := range []struct {
		name, urlstr, status, pass string
		wantIn, wantPass           string
	}{
		{
			"every key", "pg://alice@db.example.com:5433/app?sslmode=disable", "0", "s3cret",
			"protocol=postgres\nhost=db.example.com\nport=5433\ndatabase=app\nusername=alice\n", "s3cret",
		},
		{
			"empty keys are left out", "mysql://db.example.com", "0", "s3cret",
			"protocol=mysql\nhost=db.example.com\nusername=osuser\n", "s3cret",
		},
		{
			"exit status", "pg://alice@db.example.com/app", "1", "s3cret",
			"protocol=postgres\nhost=db.example.com\ndatabase=app\nusername=alice\n", "",
		},
		{
			"no output", "pg://alice@db.example.com/app", "0", "",
			"protocol=postgres\nhost=db.example.com\ndatabase=app\nusername=alice\n", "",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			stderr.Reset()
			in := filepath.Join(dir, strings.ReplaceAll(test.name, " ", "_"))
			if err := env.Vars().SetSetting("password_command", command(in, test.pass, test.status)); err != nil {
				t.Fatal(err)
			}
			u, err := dburl.Parse(test.urlstr)
			if err != nil {
				t.Fatal(err)
			}
			h.CommandPassword(context.Background(), test.urlstr, u)
			buf, err := os.ReadFile(in)
			if err != nil {
				t.Fatalf("the command did not run: %v", err)
			}
			if got := string(buf); got != test.wantIn {
				t.Errorf("input = %q, want %q", got, test.wantIn)
			}
			got, ok := password(u)
			switch {
			case test.wantPass == "" && ok:
				t.Errorf("u has the password %q, want none", got)
			case test.wantPass != "" && got != test.wantPass:
				t.Errorf("password = %q, want %q", got, test.wantPass)
			case test.wantPass != "" && !strings.Contains(u.DSN, test.wantPass):
				t.Errorf("the DSN %q does not hold the password", u.DSN)
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr = %q, want nothing", stderr.String())
			}
		})
	}
}

// TestCommandPasswordNamed checks that the password command of a named
// connection wins over the setting password_command.
func TestCommandPasswordNamed(t *testing.T) {
	var stderr bytes.Buffer
	h, command := passwordHandler(t, &stderr)
	dir := t.TempDir()
	global, named := filepath.Join(dir, "global"), filepath.Join(dir, "named")
	if err := env.Vars().SetSetting("password_command", command(global, "global", "0")); err != nil {
		t.Fatal(err)
	}
	if err := env.Vars().SetConn("w17", "oracle://system@localhost:1521/free"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = env.Vars().SetConn("w17") })
	env.Vars().SetConnPasswordCommand("w17", command(named, "named", "0"))
	u, err := dburl.Parse("oracle://system@localhost:1521/free")
	if err != nil {
		t.Fatal(err)
	}
	h.CommandPassword(context.Background(), "w17", u)
	if got, _ := password(u); got != "named" {
		t.Errorf("password = %q, want %q", got, "named")
	}
	if _, err := os.Stat(global); err == nil {
		t.Errorf("the command of password_command ran")
	}
	buf, err := os.ReadFile(named)
	if err != nil {
		t.Fatalf("the command of the connection did not run: %v", err)
	}
	if got, want := string(buf), "protocol=oracle\nhost=localhost\nport=1521\ndatabase=free\nusername=system\n"; got != want {
		t.Errorf("input = %q, want %q", got, want)
	}
}

// TestCommandPasswordNotRun checks that no command runs for a URL that has a
// password, for the path of a file, and for a named connection of a driver
// and its parameters.
func TestCommandPasswordNotRun(t *testing.T) {
	var stderr bytes.Buffer
	h, command := passwordHandler(t, &stderr)
	in := filepath.Join(t.TempDir(), "in")
	if err := env.Vars().SetSetting("password_command", command(in, "s3cret", "0")); err != nil {
		t.Fatal(err)
	}
	if err := env.Vars().SetConn("w17list", "postgres", "host=localhost"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = env.Vars().SetConn("w17list") })
	for _, test := range []struct {
		name, urlstr string
	}{
		{"pg://alice:given@localhost/app", "pg://alice:given@localhost/app"},
		{"pg://alice:@localhost/app", "pg://alice:@localhost/app"},
		{"sqlite3:test.db", "sqlite3:test.db"},
		{"w17list", "postgres://localhost/"},
	} {
		u, err := dburl.Parse(test.urlstr)
		if err != nil {
			t.Fatal(err)
		}
		before := u.String()
		h.CommandPassword(context.Background(), test.name, u)
		if _, err := os.Stat(in); err == nil {
			t.Fatalf("%s: the command ran", test.name)
		}
		if got := u.String(); got != before {
			t.Errorf("%s: URL = %q, want %q", test.name, got, before)
		}
	}
}

// TestCommandPasswordTimeout checks that a command that runs too long is
// stopped, that the error names the command, and that the URL keeps no
// password.
func TestCommandPasswordTimeout(t *testing.T) {
	var stderr bytes.Buffer
	h, _ := passwordHandler(t, &stderr)
	h.pwTimeout = 200 * time.Millisecond
	if err := env.Vars().SetSetting("password_command", "sleep 5; echo s3cret"); err != nil {
		t.Fatal(err)
	}
	u, err := dburl.Parse("pg://alice@localhost/app")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	h.CommandPassword(context.Background(), "pg://alice@localhost/app", u)
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("the command ran for %v", d)
	}
	if _, ok := password(u); ok {
		t.Errorf("u has a password")
	}
	if got, want := stderr.String(), "error: the password command \"sleep 5; echo s3cret\" did not end in 200ms, so it was stopped\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

// TestOpenRunsPasswordCommand checks that \c runs the password command, and
// that -W asks for a password only when the command gives none.
func TestOpenRunsPasswordCommand(t *testing.T) {
	var stderr bytes.Buffer
	h, command := passwordHandler(t, &stderr)
	dir := t.TempDir()
	open, force, none := filepath.Join(dir, "open"), filepath.Join(dir, "force"), filepath.Join(dir, "none")
	// nothing listens on port 1, so the connection fails after the command
	// ran
	urlstr := "pg://alice@127.0.0.1:1/app"
	if err := env.Vars().SetSetting("password_command", command(open, "s3cret", "0")); err != nil {
		t.Fatal(err)
	}
	if err := h.Open(context.Background(), urlstr); err == nil {
		t.Fatalf("Open: no error")
	}
	if _, err := os.Stat(open); err != nil {
		t.Errorf("Open did not run the command: %v", err)
	}
	if strings.Contains(stderr.String(), "s3cret") {
		t.Errorf("stderr shows the password: %q", stderr.String())
	}
	// -W takes the password of the command, and asks for none
	if err := env.Vars().SetSetting("password_command", command(force, "s3cret", "0")); err != nil {
		t.Fatal(err)
	}
	dsn, err := h.ForcePassword(context.Background(), urlstr)
	if err != nil {
		t.Fatalf("ForcePassword: %v", err)
	}
	u, err := dburl.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := password(u); got != "s3cret" {
		t.Errorf("ForcePassword: password = %q, want %q", got, "s3cret")
	}
	// when the command gives no password, -W asks for one, and the input
	// has none
	if err := env.Vars().SetSetting("password_command", command(none, "", "1")); err != nil {
		t.Fatal(err)
	}
	if _, err := h.ForcePassword(context.Background(), urlstr); !errors.Is(err, text.ErrNoPasswordEntered) {
		t.Errorf("ForcePassword: error = %v, want %v", err, text.ErrNoPasswordEntered)
	}
	if _, err := os.Stat(none); err != nil {
		t.Errorf("ForcePassword did not run the command: %v", err)
	}
}
