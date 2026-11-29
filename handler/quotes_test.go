package handler

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo/dbmeta"
	"github.com/xo/dburl"
	"github.com/xo/usql/env"
	"github.com/xo/usql/feed"
	"github.com/xo/usql/text"
)

// TestBackslashSeparator runs scripts with \\, as -f runs them (issue 165).
// In psql, a \\ ends the meta command before it on the same line, so that a
// meta command or a statement can follow. Any other \\, at the start of a
// line, after a statement or after another \\, is a meta command with no
// name. psql reports it as invalid, and drops the rest of its line, as it
// does after each meta command that fails.
//
// The expected output comes from psql 18's psqlscanslash.l, psqlscan.l and
// HandleSlashCmds, as no test starts a database. psql writes "invalid
// command \" where usql writes its own text. The handler has no database, so
// a statement that runs writes the error that usql is not connected, where
// psql with a connection runs it.
func TestBackslashSeparator(t *testing.T) {
	tests := []struct {
		name   string
		script string
		stdout string
		stderr string
	}{
		{"after a command", `\echo a \\ \echo b`, "a\nb\n", ""},
		{"no separator", `\echo a \echo b`, "a\nb\n", ""},
		{"three commands", `\echo a \\ \echo b \\ \echo c`, "a\nb\nc\n", ""},
		{"at the end", "\\echo a \\\\\n\\echo b", "a\nb\n", ""},
		{"second in a row", `\echo a \\ \\ \echo b`, "a\n", `Invalid command \. Try \? for help.` + "\n"},
		{"start of a line", "\\\\ \\echo a\n\\echo b", "b\n", `Invalid command \. Try \? for help.` + "\n"},
		{"line of its own", "\\echo a\n\\\\\n\\echo b", "a\nb\n", `Invalid command \. Try \? for help.` + "\n"},
		{
			// the example of the issue: \x and select 1 run, and the second
			// \\ drops the last statement
			"after a statement",
			"\\x \\\\ select 1; \\\\ select * from foo;\n\\x",
			"Expanded display is on.\nExpanded display is off.\n",
			"error: not connected\n" + `Invalid command \. Try \? for help.` + "\n",
		},
		{"statement after", `\echo a \\ select 1;`, "a\n", "error: not connected\n"},
		{"failed command", "\\foo \\echo a \\\\ select 1;\n\\echo b", "b\n", `Invalid command \foo. Try \? for help.` + "\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr := runScript(t, test.script)
			if stdout != test.stdout {
				t.Errorf("stdout:\n%q\nexpected:\n%q", stdout, test.stdout)
			}
			if stderr != test.stderr {
				t.Errorf("stderr:\n%q\nexpected:\n%q", stderr, test.stderr)
			}
		})
	}
}

// TestQuotes checks the quotes and the variables in the arguments of \set
// and \echo, which need no database, against psql (issue 166).
// testdata/quotes.sql is the reference, and each expected value comes from
// it, from psql 18's psqlscanslash.l, and from psql_get_variable in
// common.c. psql writes "psql:FILE:LINE: error: " before an error, where
// usql writes "error: ".
//
// psql replaces :'name' and :"name" with PQescapeLiteral and
// PQescapeIdentifier, which need a connection. Without one, psql reports
// "cannot escape without active connection". So each case runs on a handler
// that is connected with the dialect of PostgreSQL, as connectAs connects it.
// TestQuoteDialect checks usql with no connection.
func TestQuotes(t *testing.T) {
	tests := []struct {
		name   string
		script string
		stdout string
		stderr string
		shell  bool
	}{
		{"unset is FALSE", "\\unset q166\n\\echo :{?q166}", "FALSE\n", "", false},
		// in an argument of a meta command, psql reads ::name as : and the
		// variable, because psqlscanslash.l has no rule for a cast (transit
		// v0.7.11). In a statement, :: stays a cast.
		{"colon before a variable", "\\set q166 bar\n\\echo x::q166 ::q166", "x:bar :bar\n", "", false},
		{"colon before an unset name", "\\unset q166\n\\echo x::q166", "x::q166\n", "", false},
		{"set is TRUE", "\\set q166 'bar'\n\\echo :{?q166}", "TRUE\n", "", false},
		{"unclosed test", `\echo :{?q166`, ":{?q166\n", "", false},
		// a single quoted string decodes '' as ' and the escapes of C
		{"plain value", `\set q166 'bar''bar\r\n'` + "\n" + `\echo :q166`, "bar'bar\r\n\n", "", false},
		{"escapes", `\set q166 'a\tb\x41\101\q\\'` + "\n" + `\echo :q166`, "a\tbAAq\\\n", "", false},
		// :'name' doubles ' and no other character
		{"literal", `\set q166 'bar''bar\r\n'` + "\n" + `\echo :'q166'`, "'bar''bar\r\n'\n", "", false},
		// :"name" doubles " and no other character
		{"identifier", `\set q166 'bar''bar\r\n'` + "\n" + `\echo :"q166"`, "\"bar'bar\r\n\"\n", "", false},
		{"identifier quote", `\set q166 'a"b'` + "\n" + `\echo :"q166"`, "\"a\"\"b\"\n", "", false},
		// \' is ' and \<char> is the char
		{"escaped quote", `\set q166 'bar\'''bar'` + "\n" + `\echo :q166 :'q166'`, "bar''bar 'bar''''bar'\n", "", false},
		{"escaped backslash", `\set q166 'bar\\\''` + "\n" + `\echo :q166 :"q166"`, "bar\\' \"bar\\'\"\n", "", false},
		// PQescapeLiteral writes a value with a backslash as an E'' string,
		// with a space before it, and so does usql
		{"literal backslash", `\set q166 'bar\\\''` + "\n" + `\echo :'q166'`, " E'bar\\\\'''\n", "", false},
		{"in a string", `\set q166 'bar'` + "\n" + `\echo ':q166' ":q166"`, ":q166 :q166\n", "", false},
		{"not set", `\echo :nope166 :'nope166' :"nope166"`, ":nope166 :'nope166' :\"nope166\"\n", "", false},
		{"touching", `\set q166 'bar'` + "\n" + `\echo x:q166 :q166:q166 :'q166'x`, "xbar barbar 'bar'x\n", "", false},
		{"empty", `\set q166 ''` + "\n" + `\echo :'q166' [:q166]`, "'' []\n", "", false},
		// a value is not read again, so its quote and its space end nothing
		{"value not read again", `\set q166 'a'' b'` + "\n" + `\set q167 :q166` + "\n" + `\echo :'q167'`, "'a'' b'\n", "", false},
		// in a command between backticks, :name is the value, :'name' is
		// the value quoted for the shell, and :"name" is text
		{"backtick", `\set q166 'bar'` + "\n" + "\\echo `echo :q166`", "bar\n", "", true},
		{"backtick literal", `\set q166 'it''s'` + "\n" + "\\echo `echo :'q166'`", "it's\n", "", true},
		{"backtick identifier", `\set q166 'bar'` + "\n" + "\\echo `echo :\"q166\"`", ":q166\n", "", true},
		// the shell cannot take a line end in a quoted word: psql reports
		// it, leaves :'name' as it is written, and runs the command
		{
			"backtick line end",
			`\set q166 'bar\r\n'` + "\n" + "\\echo `echo :'q166'`",
			":q166\n",
			"error: shell command argument contains a newline or carriage return: \"bar\r\n\"\n",
			true,
		},
	}
	shell, _ := env.Getshell()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// the quoting of :'name' for the shell is the quoting of sh
			if test.shell && (shell == "" || runtime.GOOS == "windows") {
				t.Skip("no sh to run a command between backticks")
			}
			stdout, stderr := runScriptAs(t, "postgres://localhost/app", test.script)
			if stdout != test.stdout {
				t.Errorf("stdout:\n%q\nexpected:\n%q", stdout, test.stdout)
			}
			if stderr != test.stderr {
				t.Errorf("stderr:\n%q\nexpected:\n%q", stderr, test.stderr)
			}
		})
	}
	for _, name := range []string{"q166", "q167"} {
		_ = env.Vars().Unset(name)
	}
}

// runScript runs script as -f runs a file, with a handler that has no
// database, and returns what it writes to standard output and standard
// error.
func runScript(t *testing.T, script string) (string, string) {
	t.Helper()
	return runScriptAs(t, "", script)
}

// runScriptAs runs script as runScript does. When dsn is not empty, the
// handler is connected as connectAs connects it, with the dialect of dsn.
// Each setup function then changes the handler, before the script runs in a
// handler of its own, as \i runs a file.
func runScriptAs(t *testing.T, dsn, script string, setup ...func(*Handler)) (string, string) {
	t.Helper()
	name := filepath.Join(t.TempDir(), "script.sql")
	if err := os.WriteFile(name, []byte(script+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h, stdout, stderr := newTestHandler(t, feed.NewLines(strings.NewReader("")))
	if dsn != "" {
		connectAs(t, h, dsn)
		stdout.Reset()
		stderr.Reset()
	}
	for _, f := range setup {
		f(h)
	}
	// an error is written to stderr, which the test reads
	_ = h.Include(name, false)
	return stdout.String(), stderr.String()
}

// connectAs connects h to a SQLite database in a temporary directory, and
// then gives it the URL dsn, so that the handler quotes as it does for the
// database of dsn, with no server. The test is skipped when dbmeta has no
// model of that database in the build. The handler is closed when the test
// ends.
func connectAs(t *testing.T, h *Handler, dsn string) {
	t.Helper()
	u, err := dburl.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := dbmeta.Dialect(u.Dialect).Info(); !ok {
		t.Skipf("dbmeta has no model of %s in this build", u.Dialect)
	}
	if err := h.Open(context.Background(), sqliteScheme+":"+filepath.Join(t.TempDir(), "q.db")); err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove the file of the database while it is open, so
	// the URL of the connection closes it.
	sqlite := h.u
	t.Cleanup(func() {
		h.u = sqlite
		h.Close()
	})
	h.u = u
}

// TestQuoteDialect checks that :'name' and :"name" are written as the
// database of the connection reads them, with dbmeta's dump.QuoteLiteral and
// dump.QuoteIdentifier, and as usql wrote them before when it is not
// connected. psql writes a space before E'...', and so does usql.
func TestQuoteDialect(t *testing.T) {
	on := sql.Null[bool]{V: true, Valid: true}
	off := sql.Null[bool]{Valid: true}
	tests := []struct {
		name    string
		url     string
		quoting dbmeta.Quoting
		v       string
		ident   bool
		want    string
		err     error
	}{
		{"not connected literal", "", dbmeta.Quoting{}, `it's \x`, false, `'it''s \x'`, nil},
		{"not connected name", "", dbmeta.Quoting{}, `a"b`, true, `"a""b"`, nil},
		{"postgres literal", "postgres://localhost/app", dbmeta.Quoting{}, `it's`, false, `'it''s'`, nil},
		{"postgres backslash", "postgres://localhost/app", dbmeta.Quoting{}, `bar\'`, false, ` E'bar\\'''`, nil},
		{"postgres name", "postgres://localhost/app", dbmeta.Quoting{}, `a"b`, true, `"a""b"`, nil},
		{"postgres NUL", "postgres://localhost/app", dbmeta.Quoting{}, "a\x00b", false, "", dbmeta.ErrInvalidString},
		{"sqlserver literal", "sqlserver://localhost/app", dbmeta.Quoting{}, `it's \x`, false, `N'it''s \x'`, nil},
		{"sqlserver name", "sqlserver://localhost/app", dbmeta.Quoting{}, `a]b`, true, `[a]]b]`, nil},
		{"mysql name", "mysql://localhost/app", dbmeta.Quoting{}, "a`b", true, "`a``b`", nil},
		{"mysql literal", "mysql://localhost/app", dbmeta.Quoting{}, `it's`, false, `'it''s'`, nil},
		{"mysql backslash unknown", "mysql://localhost/app", dbmeta.Quoting{}, `a\b`, false, "", dbmeta.ErrQuotingUnknown},
		{"mysql backslash escapes", "mysql://localhost/app", dbmeta.Quoting{BackslashEscapes: on}, `a\b'`, false, `'a\\b'''`, nil},
		{"mysql no backslash escapes", "mysql://localhost/app", dbmeta.Quoting{BackslashEscapes: off}, `a\b'`, false, `'a\b'''`, nil},
		{"oracle quote in name", "oracle://localhost/app", dbmeta.Quoting{}, `a"b`, true, "", dbmeta.ErrInvalidString},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h, _, _ := newTestHandler(t, feed.NewLines(strings.NewReader("")))
			if test.url != "" {
				connectAs(t, h, test.url)
			}
			h.quoting = test.quoting
			got, err := h.Quote(test.v, test.ident)
			switch {
			case test.err != nil && !errors.Is(err, test.err):
				t.Fatalf("expected error %v, got %q, %v", test.err, got, err)
			case test.err == nil && err != nil:
				t.Fatalf("expected no error, got %v", err)
			case got != test.want:
				t.Errorf("expected %q, got %q", test.want, got)
			}
		})
	}
}

// TestQuoteStatement checks :'name' and :"name" in a statement, which \p
// prints as it is sent. A value that dbmeta cannot quote leaves the variable
// as it is written, with an error, as psql does when PQescapeLiteral fails.
func TestQuoteStatement(t *testing.T) {
	const script = `\set q168 'a\\b'` + "\nselect :'q168', :\"q168\" \\p\n\\r"
	escapes := dbmeta.Quoting{BackslashEscapes: sql.Null[bool]{V: true, Valid: true}}
	tests := []struct {
		name    string
		url     string
		quoting dbmeta.Quoting
		stdout  string
		stderr  string
	}{
		{"not connected", "", dbmeta.Quoting{}, `select 'a\b', "a\b"` + "\n", ""},
		{"postgres", "postgres://localhost/app", dbmeta.Quoting{}, `select  E'a\\b', "a\b"` + "\n", ""},
		{"sqlserver", "sqlserver://localhost/app", dbmeta.Quoting{}, `select N'a\b', [a\b]` + "\n", ""},
		{"mysql", "mysql://localhost/app", escapes, "select 'a\\\\b', `a\\b`\n", ""},
		{
			"mysql unknown", "mysql://localhost/app", dbmeta.Quoting{},
			"select :'q168', `a\\b`\n",
			"error: variable :'q168': quoting a value with a backslash for mysql, which needs a setting of the session that usql could not read: quoting unknown\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// the handler of the file takes the state of the session from
			// the handler that runs \i
			stdout, stderr := runScriptAs(t, test.url, script, func(h *Handler) { h.quoting = test.quoting })
			// \r empties the buffer, so that the statement does not run
			stdout = strings.TrimSuffix(stdout, text.QueryBufferReset+"\n")
			if stdout != test.stdout {
				t.Errorf("stdout:\n%q\nexpected:\n%q", stdout, test.stdout)
			}
			if stderr != test.stderr {
				t.Errorf("stderr:\n%q\nexpected:\n%q", stderr, test.stderr)
			}
		})
	}
	_ = env.Vars().Unset("q168")
}
