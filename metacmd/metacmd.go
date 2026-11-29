// Package metacmd contains meta information and implementation for usql's
// backslash (\) commands.
package metacmd

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"maps"
	"os/user"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
	"github.com/xo/dbfwd"
	"github.com/xo/dburl"
	"github.com/xo/rline"
	"github.com/xo/usql/drivers"
	"github.com/xo/usql/dump"
	"github.com/xo/usql/env"
	"github.com/xo/usql/feed"
	"github.com/xo/usql/metacmd/describe"
	"github.com/xo/usql/metacmd/help"
	"github.com/xo/usql/text"
)

// Handler is the shared interface for a command handler.
type Handler interface {
	// IO returns the session of the line editor.
	IO() *rline.Prompt
	// Stdout returns where a command writes its output. The output goes to
	// the pager when it does not fit on the terminal.
	Stdout() io.Writer
	// User returns the current user.
	User() *user.User
	// URL returns the current database URL.
	URL() *dburl.URL
	// Forward returns the URL that the forward of the connection resolved,
	// and the forward, or nil and nil.
	Forward() (*dburl.URL, *dbfwd.Forward)
	// DB returns the current database connection.
	DB() drivers.DB
	// LastExec returns the last executed query.
	LastExec() string
	// LastRaw returns the last raw (non-interpolated) query.
	LastRaw() string
	// LastError returns the error of the last statement that failed, and
	// the statement, or nil when none failed.
	LastError() (error, string)
	// Restrict enters restricted mode, in which no meta command runs but
	// \unrestrict with the same key.
	Restrict(string) error
	// Unrestrict leaves restricted mode when the key matches.
	Unrestrict(string) error
	// Buffer returns the query buffer.
	Buffer() *feed.Buffer
	// Lookup returns the value of a variable, for expanding the buffer.
	Lookup(string) (string, bool)
	// Quote returns a value as a string literal, for :'name', or as a quoted
	// name, for :"name" when the bool is set, as the database of the
	// connection reads it.
	Quote(string, bool) (string, error)
	// Reset empties the query buffer and forgets the last query.
	Reset()
	// Push puts text in front of the input, as \e does with the edited query.
	Push(string)
	// Bind binds query parameters.
	Bind([]interface{})
	// Open opens a database connection.
	Open(context.Context, ...string) error
	// CommandPassword adds the password that the password command of a
	// connection gives to its URL, when the URL has no password.
	CommandPassword(context.Context, string, *dburl.URL)
	// Close closes the current database connection.
	Close() error
	// ChangePassword changes the password for a user.
	ChangePassword(string) (string, error)
	// ReadVar reads a variable of a specified type.
	ReadVar(string, string) (string, error)
	// Include includes a file.
	Include(string, bool) error
	// If starts a conditional block. The handler calls the function for the
	// value of the expression only when the block starts in a branch that
	// runs.
	If(func() (bool, error)) error
	// ElseIf starts the next branch of the conditional block. The handler
	// calls the function only when no branch of the block ran yet.
	ElseIf(func() (bool, error)) error
	// Else starts the last branch of the conditional block.
	Else() error
	// EndIf ends the conditional block.
	EndIf() error
	// Begin begins a transaction.
	Begin(*sql.TxOptions) error
	// Commit commits the current transaction.
	Commit() error
	// Rollback aborts the current transaction.
	Rollback() error
	// GetTiming mode.
	GetTiming() bool
	// SetTiming mode.
	SetTiming(bool)
	// GetOutput writer.
	GetOutput() io.Writer
	// SetOutput writer.
	SetOutput(io.WriteCloser)
	// Formatter returns the formatter of the describe commands.
	Formatter(context.Context) (*describe.Formatter, error)
	// Print formats according to a format specifier and writes to handler's standard output.
	Print(string, ...interface{})
	// Dump writes the database of the connection as a script.
	Dump(context.Context, io.Writer, dump.Options) error
	// Highlight returns SQL in color for the terminal, when the input is
	// highlighted and the output goes to the terminal, and as it is
	// otherwise.
	Highlight(string) string
}

// Dump writes the command descriptions to w, separated by section.
func Dump(w io.Writer, hidden bool) error {
	n := 0
	for i := range sections {
		for _, desc := range descs[i] {
			if (!desc.Hidden && !desc.Deprecated) || hidden {
				n = max(n, runewidth.StringWidth(desc.Name)+1+runewidth.StringWidth(desc.Params))
			}
		}
	}
	for i, s := range sections {
		if i != 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintln(w, s)
		if note := help.Note(s); note != "" {
			fmt.Fprintln(w, "  "+note)
		}
		for _, desc := range descs[i] {
			if (!desc.Hidden && !desc.Deprecated) || hidden {
				_, _ = fmt.Fprintf(w, "  \\%- *s  %s\n", n, desc.Name+" "+desc.Params, wrap(desc.Desc, 95, n+5))
			}
		}
	}
	// the aliases of the configuration file follow, with the text that
	// each one runs
	if names := env.Vars().AliasNames(); hidden && len(names) != 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Aliases")
		for _, name := range names {
			body, _ := env.Vars().Alias(name)
			_, _ = fmt.Fprintf(w, "  \\%- *s  %s\n", n, name, wrap(fmt.Sprintf(text.AliasRuns, env.Quote(body)), 95, n+5))
		}
	}
	return nil
}

// Decode returns the function that runs the meta command it. The function
// returns the options of the command, and each argument that the command did
// not read.
func Decode(it feed.Item) (func(Handler) (Option, []string, error), error) {
	name := it.Name
	registered := name
	f, ok := cmds[name]
	if !ok {
		registered = relations(name)
		f, ok = cmds[registered]
	}
	if !ok || name == "" {
		return nil, text.ErrUnknownCommand
	}
	return func(h Handler) (Option, []string, error) {
		p := &Params{
			Handler: h,
			Name:    name,
			mods:    modifiers(registered),
			item:    it,
		}
		err := f(p)
		return p.Option, p.Unread(), err
	}, nil
}

// Words returns the values of the arguments of the meta command it, as a meta
// command such as \set reads them. Quotes are removed, a variable is replaced
// by its value, and a shell command between backticks runs. An option list,
// such as (format=csv), is a word as it is written. The handler gives these
// words to an alias of the configuration file. quote writes :'name' and
// :"name". An error after which psql goes on, such as a value that the shell
// cannot take, goes to stderr.
func Words(it feed.Item, quote feed.Quote, stderr io.Writer) ([]string, error) {
	p := &Params{Name: it.Name, item: it, quote: quote, stderr: stderr}
	v := make([]string, 0, len(it.Args))
	for _, a := range it.Args {
		s, err := p.value(a, true, false)
		if err != nil {
			return nil, err
		}
		v = append(v, s)
	}
	return v, nil
}

// Styles writes the names of the syntax highlighting styles to w, in columns
// that read down, as ls lists files, and then the style in use.
func Styles(w io.Writer, names []string, current string) error {
	width := 0
	for _, name := range names {
		width = max(width, runewidth.StringWidth(name))
	}
	width += 2
	cols := max(1, (95-2)/width)
	rows := (len(names) + cols - 1) / cols
	if _, err := fmt.Fprintln(w, text.StylesTitle); err != nil {
		return err
	}
	for r := range rows {
		var b strings.Builder
		b.WriteString("  ")
		for c := range cols {
			i := c*rows + r
			if i >= len(names) {
				break
			}
			b.WriteString(names[i])
			if c != cols-1 && i+rows < len(names) {
				b.WriteString(strings.Repeat(" ", width-runewidth.StringWidth(names[i])))
			}
		}
		if _, err := fmt.Fprintln(w, b.String()); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "\n"+text.StylesCurrent+"\n", current, text.CommandName)
	return err
}

// Has reports whether a meta command has the name, as Decode finds it.
func Has(name string) bool {
	_, ok := cmds[name]
	if !ok {
		_, ok = cmds[relations(name)]
	}
	return ok
}

// relations returns name with the class letters of \d in the order that
// they are registered in, so that \dvt finds \dtv, as psql allows.
func relations(name string) string {
	base := strings.TrimRight(name, modifierLetters)
	if len(base) < 2 || base[0] != 'd' || strings.Trim(base[1:], "tvmsEi") != "" {
		return name
	}
	var b strings.Builder
	b.WriteByte('d')
	for _, c := range "tvmsEi" {
		if strings.ContainsRune(base[1:], c) {
			b.WriteRune(c)
		}
	}
	return b.String() + name[len(base):]
}

// Params are the name and the arguments of one meta command, as the usql
// grammar parsed them. A command reads its arguments in order, and the
// handler reports the ones that it did not read.
type Params struct {
	// Handler is the process handler.
	Handler Handler
	// Name is the name of the metacmd.
	Name string
	// Option contains resulting command execution options.
	Option Option

	// mods are the letters of Name that are modifiers, such as S, x and +.
	mods string
	// item is the meta command.
	item feed.Item
	// next is the index of the next argument to read.
	next int
	// options is set once the option list of \g has been read.
	options bool
	// stderr is where warn writes, when the command has no Handler.
	stderr io.Writer
	// quote writes :'name' and :"name", when the command has no Handler.
	quote feed.Quote
}

// warn writes an error that does not stop the command, as psql writes it and
// goes on. Each error of a joined error is on a line of its own.
func (p *Params) warn(err error) {
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		for _, e := range j.Unwrap() {
			p.warn(e)
		}
		return
	}
	w := p.stderr
	if w == nil && p.Handler != nil {
		w = p.Handler.IO().Stderr()
	}
	if w != nil {
		fmt.Fprintln(w, "error:", err)
	}
}

// quoter returns what writes :'name' and :"name": the handler, the quote of
// Words, or usql's own quoting when it is not connected.
func (p *Params) quoter() feed.Quote {
	switch {
	case p.Handler != nil:
		return p.Handler.Quote
	case p.quote != nil:
		return p.quote
	}
	return feed.Double
}

// Base returns the name of the command without its modifiers, such as dt for
// \dtS+ and dx for \dxx.
func (p *Params) Base() string {
	return p.Name[:len(p.Name)-len(p.mods)]
}

// Modifier reports whether the command was given the modifier c, such as S,
// x or +.
func (p *Params) Modifier(c rune) bool {
	return strings.ContainsRune(p.mods, c)
}

// arg returns the next argument that is not an option list, and moves past
// it. It returns false when no argument is left.
func (p *Params) arg() (feed.Arg, bool) {
	for p.next < len(p.item.Args) {
		a := p.item.Args[p.next]
		p.next++
		if a.Parts[0].Kind != feed.Options {
			return a, true
		}
	}
	return feed.Arg{}, false
}

// value returns the value of an argument.
//
// A string and a quoted name lose their quotes, and a variable is replaced by
// its value: :'name' as a string literal and :"name" as a quoted name, which
// the handler writes as the database of the connection reads them, as psql
// does. When the value cannot be quoted, the error goes to stderr and the
// variable stays as it is written, as in psql. A shell command between backticks runs when exec is set. A quoted
// name keeps its quotes when pattern is set, so that a psql pattern can tell
// it from a name that the database folds.
func (p *Params) value(a feed.Arg, exec, pattern bool) (string, error) {
	var b strings.Builder
	for _, part := range a.Parts {
		raw := p.item.Text[part.Start:part.End]
		switch part.Kind {
		case feed.String:
			s, err := env.Unquote(raw)
			if err != nil {
				return "", err
			}
			b.WriteString(s)
		case feed.QuotedIdentifier:
			if pattern {
				b.WriteString(raw)
				continue
			}
			s, err := env.Unquote(raw)
			if err != nil {
				return "", err
			}
			b.WriteString(s)
		case feed.Variable:
			v, ok := env.Vars().Get(part.Name)
			switch {
			case part.Quote == '?' && ok:
				b.WriteString("TRUE")
			case part.Quote == '?':
				b.WriteString("FALSE")
			case !ok:
				b.WriteString(raw)
			case part.Quote == '\'' || part.Quote == '"':
				s, err := p.quoter()(v, part.Quote == '"')
				if err != nil {
					p.warn(fmt.Errorf("variable %s: %w", raw, err))
					s = raw
				}
				b.WriteString(s)
			default:
				b.WriteString(v)
			}
		case feed.Backtick:
			if !exec {
				b.WriteString(raw)
				continue
			}
			cmd, err := expandShell(part.Value)
			if err != nil {
				p.warn(err)
			}
			out, err := env.Exec(cmd)
			if err != nil {
				return "", err
			}
			b.WriteString(out)
		case feed.Pipe:
			b.WriteString("|" + part.Value)
		case feed.Shell:
			b.WriteString(part.Value)
		default:
			b.WriteString(raw)
		}
	}
	return b.String(), nil
}

// Next returns the value of the next argument, or an empty string when none
// is left. A shell command between backticks runs when exec is set.
func (p *Params) Next(exec bool) (string, error) {
	v, _, err := p.NextOK(exec)
	return v, err
}

// NextOK returns the value of the next argument, and false when none is left.
func (p *Params) NextOK(exec bool) (string, bool, error) {
	a, ok := p.arg()
	if !ok {
		return "", false, nil
	}
	v, err := p.value(a, exec, false)
	return v, err == nil, err
}

// NextOpt returns the value of the next argument. It returns true when the
// value starts with a "-", along with the value without the "-".
func (p *Params) NextOpt(exec bool) (string, bool, error) {
	v, err := p.Next(exec)
	switch {
	case err != nil:
		return "", false, err
	case len(v) > 0 && v[0] == '-':
		return v[1:], true, nil
	}
	return v, false, nil
}

// RawOpt reads the option -raw, which \e, \p and \w take before their other
// arguments, and returns true when it is there. It leaves any other argument
// unread, and fails on any other option.
func (p *Params) RawOpt() (bool, error) {
	opts, err := p.flags("raw")
	return opts["raw"], err
}

// flags reads the options that come before the other arguments, such as -all,
// and returns the ones that were given. It leaves the first argument that is
// not an option unread, and fails on an option that is not one of names.
func (p *Params) flags(names ...string) (map[string]bool, error) {
	opts := make(map[string]bool)
	for {
		next := p.next
		a, ok := p.arg()
		if !ok {
			return opts, nil
		}
		v, err := p.value(a, false, false)
		switch {
		case err != nil:
			return nil, err
		case len(v) > 1 && v[0] == '-' && slices.Contains(names, v[1:]):
			opts[v[1:]] = true
			continue
		case len(v) > 1 && v[0] == '-':
			return nil, fmt.Errorf(text.InvalidOption, v[1:])
		}
		p.next = next
		return opts, nil
	}
}

// All returns the values of the arguments that are left.
func (p *Params) All(exec bool) ([]string, error) {
	var v []string
	for {
		s, ok, err := p.NextOK(exec)
		switch {
		case err != nil:
			return nil, err
		case !ok:
			return v, nil
		}
		v = append(v, s)
	}
}

// NextPattern returns the value of the next argument as a psql pattern, in
// which a quoted name keeps its quotes.
func (p *Params) NextPattern() (string, error) {
	a, ok := p.arg()
	if !ok {
		return "", nil
	}
	return p.value(a, true, true)
}

// Patterns returns the values of the arguments that are left, as psql
// patterns. See NextPattern.
func (p *Params) Patterns() ([]string, error) {
	var v []string
	for {
		a, ok := p.arg()
		if !ok {
			return v, nil
		}
		s, err := p.value(a, true, true)
		if err != nil {
			return nil, err
		}
		v = append(v, s)
	}
}

// Raw returns the shell command of \!, as it is written.
func (p *Params) Raw() string {
	a, ok := p.arg()
	if !ok {
		return ""
	}
	s, _ := p.value(a, false, false)
	return s
}

// Options returns the keys and values of the option list of \g and its forms,
// such as (format=csv), in order.
func (p *Params) Options() []feed.Option {
	p.options = true
	for _, a := range p.item.Args {
		if a.Parts[0].Kind == feed.Options {
			return a.Parts[0].Options
		}
	}
	return nil
}

// Unread returns each argument that the command did not read, as it is
// written, so that the handler can report it as ignored.
func (p *Params) Unread() []string {
	var v []string
	for _, a := range p.item.Args[p.next:] {
		if a.Parts[0].Kind == feed.Options && p.options {
			continue
		}
		first, last := a.Parts[0], a.Parts[len(a.Parts)-1]
		v = append(v, p.item.Text[first.Start:last.End])
	}
	return v
}

// Option contains parsed result options of a metacmd.
type Option struct {
	// Quit instructs the handling code to quit.
	Quit bool
	// Exec informs the handling code of the type of execution.
	Exec ExecType
	// Params are accompanying string parameters for execution.
	Params map[string]string
	// Crosstab are the crosstab column parameters.
	Crosstab []string
	// Watch is the watch duration interval.
	Watch time.Duration
}

// ExecType represents the type of execution requested.
type ExecType int

const (
	// ExecNone indicates no execution.
	ExecNone ExecType = iota
	// ExecOnly indicates plain execution only (\g).
	ExecOnly
	// ExecPipe indicates execution and piping results (\g |file)
	ExecPipe
	// ExecSet indicates execution and setting the resulting columns as
	// variables (\gset).
	ExecSet
	// ExecExec indicates execution and executing the resulting rows (\gexec).
	ExecExec
	// ExecDescribe indicates describing the result without executing the
	// query (\gdesc).
	ExecDescribe
	// ExecCrosstab indicates execution using crosstabview (\crosstabview).
	ExecCrosstab
	// ExecChart indicates execution using chart (\chart).
	ExecChart
	// ExecWatch indicates repeated execution with a fixed time interval.
	ExecWatch
)

// desc wraps a meta command description.
type desc struct {
	Func       func(*Params) error
	Name       string
	Params     string
	Desc       string
	Hidden     bool
	Deprecated bool
}

// Names returns the names for the command. Each group of letters between
// brackets adds every combination of its letters, in their order, so d[S+]
// is d, dS, d+ and dS+, and df[an][S+] adds dfa, dfan, dfaS+ and the rest.
func (d desc) Names() []string {
	var names []string
	for _, n := range d.names() {
		names = append(names, n.name)
	}
	return names
}

// modifierLetters are the letters of a group between brackets that is a group
// of modifiers: S for the objects of the system, x for expanded output, and +
// for more columns.
const modifierLetters = "Sx+"

// name is one name of a command, and the letters of it that are modifiers.
type name struct {
	name string
	mods string
}

// names returns the names for the command, as Names does, each with the
// letters that came from a group of modifiers. A group is one of modifiers
// when each of its letters is in modifierLetters, as [Sx+] is and [an] is not.
func (d desc) names() []name {
	i := strings.Index(d.Name, "[")
	if i == -1 {
		return []name{{name: d.Name}}
	}
	names := []name{{name: d.Name[:i]}}
	for s := d.Name[i:]; s != ""; {
		j := strings.Index(s, "]")
		if s[0] != '[' || j == -1 {
			panic(fmt.Sprintf("invalid command %q", d.Name))
		}
		group := s[1:j]
		mod := strings.Trim(group, modifierLetters) == ""
		for _, c := range group {
			for _, n := range names {
				m := n.mods
				if mod {
					m += string(c)
				}
				names = append(names, name{name: n.name + string(c), mods: m})
			}
		}
		s = s[j+1:]
	}
	return names
}

// modifiers returns the letters of name that are modifiers, by the command
// that registers name. A later command wins, as it does in cmds, so \dx is
// the extensions and not \d with x.
func modifiers(cmd string) string {
	var mods string
	for _, section := range descs {
		for _, d := range section {
			for _, n := range d.names() {
				if n.name == cmd {
					mods = n.mods
				}
			}
		}
	}
	return mods
}

// Completions returns the names of the commands, with their backslash, for
// the completer. A group of letters between brackets that names a kind of
// object, as the a and n of df[an], adds each letter alone, and the modifiers
// S, x and + add each combination of them, as Names does. So \d<Tab> offers
// \dfa and \dfS+, and not \dfan. A deprecated command is left out.
func Completions() []string {
	seen := make(map[string]bool)
	for _, section := range descs {
		for _, d := range section {
			if d.Deprecated {
				continue
			}
			for _, name := range d.completions() {
				seen[`\`+name] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// completions returns the names of the command for the completer.
func (d desc) completions() []string {
	i := strings.Index(d.Name, "[")
	if i == -1 {
		return []string{d.Name}
	}
	names := []string{d.Name[:i]}
	for s := d.Name[i:]; s != ""; {
		j := strings.Index(s, "]")
		if s[0] != '[' || j == -1 {
			panic(fmt.Sprintf("invalid command %q", d.Name))
		}
		var kinds, mods []rune
		for _, c := range s[1:j] {
			if strings.ContainsRune(modifierLetters, c) {
				mods = append(mods, c)
			} else {
				kinds = append(kinds, c)
			}
		}
		// a kind of object, alone
		next := slices.Clone(names)
		for _, c := range kinds {
			for _, n := range names {
				next = append(next, n+string(c))
			}
		}
		names = next
		// the modifiers, in every combination
		for _, c := range mods {
			for _, n := range names {
				names = append(names, n+string(c))
			}
		}
		s = s[j+1:]
	}
	return names
}

// wrap wraps a line of text to the specified width, and adding the prefix to
// each wrapped line.
func wrap(s string, width, prefixWidth int) string {
	words := strings.Fields(strings.TrimSpace(s))
	if len(words) == 0 {
		return ""
	}
	prefix, wrapped := strings.Repeat(" ", prefixWidth), words[0]
	left := width - prefixWidth - len(wrapped)
	for _, word := range words[1:] {
		if left < len(word)+1 {
			wrapped += "\n" + prefix + word
			left = width - prefixWidth - len(word)
		} else {
			wrapped += " " + word
			left -= 1 + len(word)
		}
	}
	return wrapped
}

// shellVarRE matches a variable in the text of a shell command: :name, and
// :'name', which is quoted for the shell.
var shellVarRE = regexp.MustCompile(`:'([\pL_][\pL\pN_]*)'|:([\pL_][\pL\pN_]*)`)

// expandShell replaces the variables in the text of a command between
// backticks, as psql does: :name by its value, and :'name' by its value quoted
// for the shell. A variable that is not set stays as it is written.
//
// The shell cannot take a line feed or a carriage return in a quoted word, so
// :'name' with such a value stays as it is written too, and expandShell
// returns an error for it with the text. psql reports the error and runs the
// command, and so does usql.
func expandShell(s string) (string, error) {
	var errs []error
	out := shellVarRE.ReplaceAllStringFunc(s, func(m string) string {
		sub := shellVarRE.FindStringSubmatch(m)
		name, quoted := sub[2], false
		if sub[1] != "" {
			name, quoted = sub[1], true
		}
		v, ok := env.Vars().Get(name)
		switch {
		case !ok:
			return m
		case quoted && strings.ContainsAny(v, "\r\n"):
			errs = append(errs, fmt.Errorf("%w: \"%s\"", text.ErrShellArgLineEnd, v))
			return m
		case quoted:
			return "'" + strings.ReplaceAll(v, "'", `'\''`) + "'"
		}
		return v
	})
	return out, errors.Join(errs...)
}
