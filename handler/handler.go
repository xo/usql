// Package handler provides a input process handler implementation for usql.
package handler

import (
	"bytes"
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"io"
	"log"
	"maps"
	"net/url"
	"os"
	"os/signal"
	"os/user"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-git/go-billy/v5"
	"github.com/mattn/go-isatty"
	"github.com/mattn/go-runewidth"
	"github.com/xo/dbfwd"
	"github.com/xo/dbmeta"
	dbdump "github.com/xo/dbmeta/dump"
	"github.com/xo/dburl"
	"github.com/xo/rline"
	"github.com/xo/tblfmt"
	"github.com/xo/usql/drivers"
	"github.com/xo/usql/env"
	"github.com/xo/usql/feed"
	"github.com/xo/usql/highlight"
	"github.com/xo/usql/metacmd"
	"github.com/xo/usql/metacmd/charts"
	"github.com/xo/usql/metacmd/complete"
	"github.com/xo/usql/metacmd/describe"
	"github.com/xo/usql/pager"
	"github.com/xo/usql/text"
)

// Handler is a input process handler.
//
// Glues together usql's components to provide a "read-eval-print loop" (REPL)
// for usql's interactive command-line and manages most of the core/high-level logic.
//
// Manages the active statement buffer, application IO, executing/querying SQL
// statements, and handles backslash (\) meta commands encountered in the input
// stream.
type Handler struct {
	// l is the session of the line editor. The handler writes through it, and
	// reads passwords and answers to \prompt with it.
	l *rline.Prompt
	// src is the input of the handler: the line editor at a terminal, a
	// script, a pipe, or an included file.
	src *feed.Source
	// input is the source that New made. src is another source while the
	// text of -c or of an alias runs.
	input *feed.Source
	// stdin is set when input reads the line editor, which reads the
	// standard input, and not a file or the text of -c.
	stdin bool
	// outer is the handler that runs the file of this handler, as \i, -f and
	// init.sql run it, or nil. It reads the answers to \prompt.
	outer *Handler
	// command is set while the text of -c runs. A COPY ... FROM STDIN in that
	// text reads its rows from the standard input, as in psql.
	command bool
	// hl draws the input in color, and is nil unless the handler is interactive
	hl *highlight.Highlighter
	// iactive is set when src is the line editor at a terminal.
	iactive bool
	// historyWarned is set once the handler has said that the history file
	// cannot be read or written.
	historyWarned bool
	// reading is set while the handler reads a line that is not an entry,
	// such as the answer to \prompt or a row of a copy.
	reading bool
	// promptWidth is the number of columns of the last row of the last
	// prompt1 that the handler drew. %w writes that many spaces.
	promptWidth int
	// lines is how many lines of the current statement the handler has
	// read, for %l. Like psql's stmt_lineno, it starts again when the
	// statement is sent or dropped, after a meta command, and after an
	// interrupt. The lines that the source holds and has not fed yet are
	// not in it.
	lines int
	// user is the user.
	user *user.User
	// wd is the working directory.
	wd string
	// charts is the charts filesystem.
	charts billy.Filesystem
	// nopw indicates not asking for password.
	nopw bool
	// pwTimeout is how long a password command can run.
	pwTimeout time.Duration
	// timing of every command executed.
	timing bool
	// singleLineMode is single line mode.
	singleLineMode bool
	// aliasDepth is the number of aliases that are running, one inside the
	// other.
	aliasDepth int
	// quit is set when \q ran inside an alias, so that the handler stops.
	quit bool
	// buf is psql's query buffer.
	buf feed.Buffer
	// cond is the stack of \if blocks of src. A branch that does not run
	// sends no statement, and runs no meta command other than \if, \elif,
	// \else and \endif.
	cond conds
	// lastExec is the last executed query statement.
	lastExec string
	// lastRaw is the last executed raw query statement.
	lastRaw string
	// restrictKey is the key of \restrict. While it is set, no meta command
	// runs but \unrestrict with the same key.
	restrictKey string
	// lastErr is the error of the last statement that failed, and
	// lastErrQuery the statement, which \errverbose shows.
	lastErr      error
	lastErrQuery string
	// database is the current database that dbmeta reports, which the
	// prompt's %/ shows, and which USE changes.
	database sql.Null[string]
	// superuser is set when the user of the session is a superuser, for the
	// prompt escape %#. readSuperuser sets it when the handler connects.
	superuser bool
	// quoting is the state of the session that decides how :'name' writes a
	// value with a backslash, such as sql_mode on MySQL. readQuoting reads it
	// when the handler connects.
	quoting dbmeta.Quoting
	// bind are bound values for that will be used for statement execution.
	bind []interface{}
	// u is the active connection information. For a forward, it is the URL
	// of the local end, and it holds the password.
	u *dburl.URL
	// fwd is the forward that dbfwd runs for the connection, or nil.
	fwd *dbfwd.Forward
	// fwdURL is the URL that fwd resolved, such as k+cnpg://pg.prod/app. It
	// holds no password.
	fwdURL *dburl.URL
	// fwdDSN is the text of fwdURL, which \c with no argument opens again.
	fwdDSN string
	// db is the pool of the active database connection.
	db *sql.DB
	// conn is the one connection of db that the statements of the session
	// run on, taken when the session starts and again after it is lost.
	conn *drivers.Session
	// meta reads the structure of the database, and is built the first time
	// it is needed.
	meta *dbmeta.Meta
	// tx is the active transaction, if any.
	tx *sql.Tx
	// out file or pipe
	out io.WriteCloser
	// include is set on the handler of a file of \i. It shares out with the
	// handler that runs the file, so a \q in the file does not close out.
	include bool
	// page is where the entry that runs now writes its output. Stdout makes it
	// the first time an entry writes, and endPage closes it when the entry
	// ends.
	page *pager.Writer
}

// New returns a handler that reads its input from r, and talks to the user
// through l. When r is l and l is a terminal, the handler is interactive: it
// shows a prompt, completes, and reads whole entries.
func New(l *rline.Prompt, r feed.LineReader, user *user.User, wd string, charts billy.Filesystem, nopw bool) (*Handler, error) {
	h := &Handler{
		l:         l,
		stdin:     r == feed.LineReader(l),
		iactive:   l.Interactive() && r == feed.LineReader(l),
		user:      user,
		wd:        wd,
		charts:    charts,
		nopw:      nopw,
		pwTimeout: passwordSeconds * time.Second,
	}
	var prompt func() string
	if h.iactive {
		prompt = h.prompt
		l.SetCompleter(complete.New(complete.WithCommands(metacmd.Completions()), complete.WithConnStrings(h.connStrings()), complete.WithKeywords(h.keywords)))
		var err error
		if h.hl, err = highlight.New(l); err != nil {
			return nil, err
		}
		l.SetHighlighter(h.hl)
	}
	var err error
	if h.src, err = feed.NewSource(r, drivers.Language(nil), prompt); err != nil {
		return nil, err
	}
	h.input = h.src
	// at a terminal, help, quit and exit typed alone need no ';'
	if h.iactive {
		h.src.SetAlone(isHelpQuitExit)
	} else {
		h.src.SetEcho(h.echoLine)
	}
	return h, nil
}

// echoLine writes a line of input that is not typed at a terminal, when the
// setting echo is all, as psql's ECHO all does. It goes to the standard
// output, and not to the output of \o.
func (h *Handler) echoLine(line string) {
	if env.Setting("echo") == "all" {
		fmt.Fprintln(h.l, line)
	}
}

// setLanguage sets the grammar of the dialect of the connection on the source of
// the input, and on the highlighter, which reads the same statements.
func (h *Handler) setLanguage() error {
	lang := drivers.Language(h.u)
	if err := h.src.SetLanguage(lang); err != nil {
		return err
	}
	if h.hl == nil {
		return nil
	}
	var dialect string
	if h.u != nil {
		dialect = h.u.Dialect
	}
	return h.hl.SetDialect(dialect, lang)
}

// prompt returns the prompt for the next entry, and sets the marker that the
// line editor draws on a row that only wraps. RowPrompt gives each row after
// a line end its own prompt2. A row that wraps continues the row above it and
// has no state of its own, so its marker is prompt2 with - for %R and the
// number of the second row for %l. prompt1 is rendered first, so that %w in
// prompt2 has its width.
func (h *Handler) prompt() string {
	p := h.render(env.Setting("prompt1"), 1)
	h.promptWidth = shownWidth(p)
	h.l.SetPrompt("", h.render(env.Setting("prompt2"), 2))
	return p
}

// Continue reports whether an entry typed at the terminal needs more input. It
// is the function that the line editor's WithContinue calls, with the whole
// entry typed so far.
func (h *Handler) Continue(text string) bool {
	if h.reading {
		return false
	}
	if h.buf.Empty() && isHelpQuitExit(text) {
		return false
	}
	items, err := h.src.Parser().Parse(text)
	if err != nil {
		return false
	}
	return !feed.Finished(items)
}

// isHelpQuitExit reports whether s is only help, quit or exit, which may end
// with a ';', as psql reads them.
func isHelpQuitExit(s string) bool {
	switch strings.ToLower(strings.TrimSuffix(strings.TrimSpace(s), ";")) {
	case text.HelpPrefix, text.QuitPrefix, text.ExitPrefix:
		return true
	}
	return false
}

// GetTiming gets the timing toggle.
func (h *Handler) GetTiming() bool {
	return h.timing
}

// SetTiming sets the timing toggle.
func (h *Handler) SetTiming(timing bool) {
	h.timing = timing
}

// Run reads the input, and runs each statement and meta command in turn, until
// the input ends. As in psql, an entry that fails does not make Run fail. Run
// returns an error only when the input stops on it: on_error_stop stops input
// that is not typed at the first entry that fails, and an error of reading
// stops any input.
func (h *Handler) Run() error {
	// display welcome info
	if h.iactive && env.Setting("quiet") == "off" {
		// logo
		if enc := env.TermGraphics().Encoder(); enc != nil {
			if err := enc.Encode(h.l, text.Logo); err != nil {
				return err
			}
		}
		// welcome text
		fmt.Fprintln(h.l, text.WelcomeDesc)
		fmt.Fprintln(h.l)
	}
	if stopped, err := h.loop(); stopped {
		return err
	}
	return nil
}

// loop reads the input, and runs each statement and meta command in turn,
// until the input ends. It returns the error of the last entry that failed,
// and reports whether the input stopped on it. A failed entry does not reset
// the error. The error of an entry is a *Error, which loop has written out.
// Any other error stopped the input, and is not written out.
func (h *Handler) loop() (bool, error) {
	stderr := h.l.Stderr()
	// the output of the last entry goes to the pager or the terminal before
	// the handler stops
	defer h.endPage()
	var failed error
	for {
		// the pager of the last entry must exit before the next line is read
		h.endPage()
		h.checkHistory(stderr)
		it, err := h.src.Next()
		switch {
		case errors.Is(err, rline.ErrInterrupted):
			h.buf.Reset()
			h.src.Reset()
			h.lines = 0
			// Ctrl-C also leaves the innermost \if block, as in psql
			if len(h.cond) != 0 {
				h.cond = h.cond[:len(h.cond)-1]
				fmt.Fprintln(stderr, "error:", text.ErrIfEscaped)
			}
			continue
		case errors.Is(err, io.EOF):
			// at the end of typed input, psql writes \q and the line end,
			// unless quiet is on. rline moves below the prompt first only
			// when bracketed paste is on, so usql writes the line end in
			// both cases.
			if h.iactive {
				if env.Setting("quiet") == "off" {
					fmt.Fprint(h.l, `\q`)
				}
				fmt.Fprintln(h.l)
			}
			// input that is not typed, from -c, -f, a pipe or \i, sends what
			// is left in the buffer at its end, as psql does, unless the
			// input ends in a branch that does not run
			// The end of an alias sends nothing, so that an alias can
			// add to the query buffer, as typed text does.
			if (h.singleLineMode || !h.iactive) && h.aliasDepth == 0 && !h.buf.Empty() && h.cond.active() {
				stop, err := h.send(h.Stdout(), stderr, metacmd.Option{})
				if err != nil {
					failed = err
				}
				if stop {
					return true, err
				}
			}
			// each input closes its own \if blocks. psql reports the error
			// and keeps its exit status, unless on_error_stop is on.
			if len(h.cond) != 0 {
				fmt.Fprintln(stderr, "error:", text.ErrUnclosedIf)
				if env.Setting("on_error_stop") == "on" && !h.iactive {
					return true, WrapErr("", text.ErrUnclosedIf)
				}
			}
			return false, failed
		case err != nil:
			return true, err
		}
		var opt metacmd.Option
		switch it.Kind {
		case feed.Statement:
			if h.iactive && h.buf.Empty() && isHelpQuitExit(it.Text) {
				if strings.EqualFold(strings.TrimSuffix(strings.TrimSpace(it.Text), ";"), text.HelpPrefix) {
					fmt.Fprintln(h.Stdout(), text.HelpDesc)
					continue
				}
				return false, failed
			}
			h.countLines(it)
			// a branch that does not run drops its statements, so they do
			// not join the query buffer, and their variables are not
			// expanded
			if !h.cond.active() {
				if it.Terminated {
					if h.iactive {
						fmt.Fprintln(stderr, text.QueryIgnoredUseEndIf)
					}
					h.lines = 0
				}
				continue
			}
			h.buf.Add(it)
			if !it.Terminated {
				continue
			}
		case feed.Command:
			var cont bool
			opt, cont, err = h.apply(h.Stdout(), stderr, it)
			// the next line is the first of a statement after any meta
			// command, as psql counts for %l
			h.lines = 0
			if err != nil {
				failed = err
				// psql drops the rest of the line after a meta command
				// that fails, with any meta command or statement on it
				h.src.DropLine()
				// on_error_stop stops at a meta command that fails, as it
				// stops at a statement, as in psql
				if env.Setting("on_error_stop") == "on" && !h.iactive {
					return true, err
				}
			}
			switch {
			case cont:
				continue
			case opt.Quit:
				if h.aliasDepth != 0 {
					h.quit = true
					return false, failed
				}
				// \q in a file of \i ends only the file, and the output of
				// \o stays open, as in psql
				if h.out != nil && !h.include {
					h.out.Close()
				}
				return false, failed
			case opt.Exec == metacmd.ExecNone:
				continue
			}
		}
		stop, err := h.send(h.Stdout(), stderr, opt)
		if err != nil {
			failed = err
		}
		if stop {
			return true, err
		}
	}
}

// send sends the query buffer, or the last query when the buffer is empty, as
// \g does. It returns the error of the statement, which it has already
// written out, and reports whether the handler must stop, as on_error_stop
// asks outside a terminal.
func (h *Handler) send(stdout, stderr io.Writer, opt metacmd.Option) (bool, error) {
	// prompt3 of a COPY ... FROM STDIN shows the line count of the
	// statement in %l, so the count starts again after the statement runs
	defer func() { h.lines = 0 }()
	exp, err := h.buf.Expand(h.Lookup, h.Quote)
	// psql reports a variable that it cannot quote, and sends the statement
	// with the variable as it is written
	writeErrs(stderr, err)
	raw := h.buf.Raw()
	if !h.buf.Empty() {
		h.lastExec, h.lastRaw = exp, raw
		h.buf.Reset()
	}
	if h.lastExec == "" || h.lastExec == ";" {
		return false, nil
	}
	out := stdout
	switch {
	case h.out != nil:
		out = h.out
	case opt.Exec == metacmd.ExecWatch:
		// \watch writes until it is interrupted, so a pager would never see
		// the end of its output
		out = h.l
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	err = h.Execute(ctx, out, opt, h.lastExec, h.unbind()...)
	if err == nil {
		return false, nil
	}
	// the error goes after the output, not into the middle of it
	h.endPage()
	fmt.Fprintln(stderr, "error:", err)
	// the statement that failed follows its error, as psql's ECHO errors
	// writes it
	if env.Setting("echo") == "errors" {
		fmt.Fprintln(stderr, "STATEMENT:  "+h.lastExec)
	}
	err = WrapErr(h.lastExec, err)
	if env.Setting("on_error_stop") == "on" {
		if h.iactive {
			// empty the input, so that no other statement runs
			h.buf.Reset()
			h.src.Reset()
			return false, err
		}
		return true, err
	}
	return false, err
}

// apply runs the meta command it. It reports whether the command failed, so
// that the handler goes on to the next item.
func (h *Handler) apply(stdout, stderr io.Writer, it feed.Item) (metacmd.Option, bool, error) {
	cmd := it.Name
	// \\ ends the arguments of the meta command before it, so that a meta
	// command or a statement can follow on the same line. It does nothing
	// itself, as in psql, where it is not a command.
	if cmd == `\` && it.Separator {
		return metacmd.Option{}, true, nil
	}
	// pg_dump writes \restrict on the first line of a dump, so that a meta
	// command in the data of the dump cannot run, as in psql
	if h.restrictKey != "" && cmd != "unrestrict" {
		fmt.Fprintln(stderr, "error:", text.ErrRestricted)
		return metacmd.Option{}, true, WrapErr(cmd, text.ErrRestricted)
	}
	// psql reads any other \\ as a meta command with no name, which is
	// invalid
	if cmd == `\` {
		fmt.Fprintln(stderr, fmt.Sprintf(text.InvalidCommand, ""))
		return metacmd.Option{}, true, WrapErr("", text.ErrUnknownCommand)
	}
	f, err := metacmd.Decode(it)
	// an alias of the configuration file has a name that no command has
	if body, ok := env.Vars().Alias(cmd); ok && errors.Is(err, text.ErrUnknownCommand) {
		if !h.cond.active() {
			if h.iactive {
				fmt.Fprintf(stderr, text.CommandIgnoredUseEndIf+"\n", cmd)
			}
			return metacmd.Option{}, true, nil
		}
		err := h.runAlias(stderr, body, it)
		if h.quit {
			h.quit = false
			return metacmd.Option{Quit: true}, false, err
		}
		return metacmd.Option{}, true, WrapErr(cmd, err)
	}
	if err != nil {
		switch err = WrapErr(cmd, err); {
		case errors.Is(err, text.ErrUnknownCommand):
			fmt.Fprintln(stderr, fmt.Sprintf(text.InvalidCommand, cmd))
		case errors.Is(err, text.ErrMissingRequiredArgument):
			fmt.Fprintln(stderr, fmt.Sprintf(text.MissingRequiredArg, cmd))
		default:
			fmt.Fprintln(stderr, "error:", err)
		}
		return metacmd.Option{}, true, err
	}
	// a branch that does not run runs no meta command but \if, \elif, \else
	// and \endif. psql reports an unknown command there too.
	if !h.cond.active() && !isConditional(cmd) {
		if h.iactive {
			fmt.Fprintf(stderr, text.CommandIgnoredUseEndIf+"\n", cmd)
		}
		return metacmd.Option{}, true, nil
	}
	opt, unread, err := f(h)
	var written *Error
	switch {
	case err == nil, errors.Is(err, rline.ErrInterrupted):
	case errors.As(err, &written):
		// on_error_stop stopped the file of \i, which wrote the error where
		// it happened. A file that runs to its end does not fail, as in
		// psql.
		return metacmd.Option{}, true, err
	default:
		// the error goes after the output, not into the middle of it
		h.endPage()
		fmt.Fprintln(stderr, "error:", err)
		return metacmd.Option{}, true, WrapErr(cmd, err)
	}
	for _, arg := range unread {
		fmt.Fprintln(stdout, fmt.Sprintf(text.ExtraArgumentIgnored, cmd, arg))
	}
	return opt, false, nil
}

// Execute executes a query against the connected database. When the setting
// echo is queries, it writes the query first, as psql's ECHO queries does.
// After the query, it sets ERROR, SQLSTATE, and for an error
// LAST_ERROR_MESSAGE and LAST_ERROR_SQLSTATE, as psql does.
func (h *Handler) Execute(ctx context.Context, w io.Writer, opt metacmd.Option, sqlstr string, bind ...interface{}) error {
	if h.db == nil {
		return text.ErrNotConnected
	}
	if env.Setting("echo") == "queries" {
		// \watch writes to the terminal and not to the pager, which would
		// show the query only when \watch ends
		out := h.Stdout()
		if opt.Exec == metacmd.ExecWatch {
			out = h.l
		}
		fmt.Fprintln(out, sqlstr)
	}
	err := h.execute(ctx, w, opt, sqlstr, bind...)
	setResultVars(err)
	return err
}

// setResultVars sets the variables of the result of a query, as psql sets
// them after each query. A query that fails sets ERROR to true, SQLSTATE and
// LAST_ERROR_SQLSTATE to the SQLSTATE of the error, or to nothing when the
// driver gives none, and LAST_ERROR_MESSAGE to the message of the error.
func setResultVars(err error) {
	v := env.Vars()
	if err == nil {
		_ = v.Set("ERROR", "false")
		_ = v.Set("SQLSTATE", "00000")
		return
	}
	code := drivers.SQLState(err)
	_ = v.Set("ERROR", "true")
	_ = v.Set("SQLSTATE", code)
	_ = v.Set("LAST_ERROR_SQLSTATE", code)
	_ = v.Set("LAST_ERROR_MESSAGE", drivers.Message(err))
}

// execute executes a query against the connected database, for Execute.
func (h *Handler) execute(ctx context.Context, w io.Writer, opt metacmd.Option, sqlstr string, bind ...interface{}) error {
	// no statement reaches a database whose forward is lost
	if err := h.forwardLost(); err != nil {
		return err
	}
	// the command tag, the statement to send, and whether it returns rows,
	// from dbmeta
	prefix, sqlstr, qtyp := drivers.Process(h.u, sqlstr)
	f := h.doExecSingle
	switch opt.Exec {
	case metacmd.ExecExec:
		f = h.doExecExec
	case metacmd.ExecSet:
		f = h.doExecSet
	case metacmd.ExecWatch:
		f = h.doExecWatch
	case metacmd.ExecChart:
		f = h.doExecChart
	case metacmd.ExecDescribe:
		f = h.doExecDescribe
	}
	var copied bool
	var err error
	if opt.Exec != metacmd.ExecDescribe {
		copied, err = h.copyFromStdin(ctx, w, prefix, sqlstr)
	}
	if copied {
		// the rows of the copy are read, so the copy does not run again on
		// a new connection
		h.lost(err)
	} else {
		err = f(ctx, w, opt, prefix, sqlstr, qtyp, bind)
		// a driver says that the connection is bad only before the
		// statement ran, so it runs once more on a new connection, as
		// database/sql runs a statement of its pool
		if h.lost(err) {
			fmt.Fprintln(h.l.Stderr(), text.ConnectionReset)
			err = f(ctx, w, opt, prefix, sqlstr, qtyp, bind)
			h.lost(err)
		}
	}
	// USE chooses another database, which the prompt shows
	if err == nil && strings.EqualFold(prefix, "USE") {
		h.readDatabase(ctx)
	}
	// a forward that is lost explains the error of the driver
	if lost := h.forwardLost(); err != nil && lost != nil {
		return lost
	}
	// an error of the meta command itself, such as an argument of \chart
	// that is not valid, does not come from the driver, so it does not carry
	// the name of the driver, as in psql
	var ce *cmdError
	if !errors.As(err, &ce) {
		err = drivers.WrapErr(h.u.SchemeName, err)
	}
	if err != nil {
		h.lastErr, h.lastErrQuery = err, sqlstr
	}
	return err
}

// Restrict enters restricted mode, as \restrict does: no meta command runs
// until \unrestrict gives the same key.
func (h *Handler) Restrict(key string) error {
	if key == "" {
		return text.ErrMissingRequiredArgument
	}
	h.restrictKey = key
	return nil
}

// Unrestrict leaves restricted mode when key is the key of \restrict.
func (h *Handler) Unrestrict(key string) error {
	switch {
	case h.restrictKey == "":
		return text.ErrNotRestricted
	case key == "":
		return text.ErrMissingRequiredArgument
	case key != h.restrictKey:
		return text.ErrWrongRestrictKey
	}
	h.restrictKey = ""
	return nil
}

// LastError returns the error of the last statement that failed, and the
// statement, or nil when none failed.
func (h *Handler) LastError() (error, string) {
	return h.lastErr, h.lastErrQuery
}

// checkHistory says once, at a terminal, that the history file could not be
// read or written, as the line editor goes on without it and says nothing.
func (h *Handler) checkHistory(w io.Writer) {
	if !h.iactive || h.historyWarned {
		return
	}
	if err := h.l.HistoryErr(); err != nil {
		h.historyWarned = true
		fmt.Fprintf(w, text.HistoryNotSaved+"\n", err)
	}
}

// readDatabase reads the current database from dbmeta, for the prompt. A
// database that dbmeta cannot ask leaves it unknown, and the prompt shows the
// database of the URL.
func (h *Handler) readDatabase(ctx context.Context) {
	h.database = sql.Null[string]{}
	if !h.iactive {
		return
	}
	m, err := h.metadata(ctx)
	if err != nil {
		return
	}
	if d, ok, err := dbmeta.First(dbmeta.CurrentDatabase.All(ctx, m, h.DB(), nil)); err == nil && ok {
		h.database = sql.Null[string]{V: d.Name.V, Valid: true}
	}
}

// readSuperuser reads whether the user of the session is a superuser, for the
// prompt escape %#, with the statement that dbmeta has for the database. It
// runs once for each connection, and not for each prompt. A database that
// dbmeta has no statement for, an error and an answer that dbmeta cannot read
// all leave it unknown, and the prompt shows >, as for a user that is not a
// superuser. The error is not shown, because the prompt is all that needs it.
func (h *Handler) readSuperuser(ctx context.Context) {
	h.superuser = false
	if !h.iactive || h.db == nil {
		return
	}
	d := dbmeta.Dialect(h.u.Dialect)
	query, ok := d.SuperuserQuery()
	if !ok {
		return
	}
	var col string
	if err := h.DB().QueryRowContext(ctx, query).Scan(&col); err != nil {
		return
	}
	if super, err := d.ParseSuperuser(col); err == nil {
		h.superuser = super
	}
}

// readQuoting reads the state of the session that decides how :'name' writes
// a value, with [dbmeta.Dialect.Quoting]. It runs once for each connection.
// A database that needs no such state, such as SQL Server, runs no statement.
// An error leaves the state unknown, and is not shown: on MySQL and MariaDB,
// :'name' then reports that it cannot quote a value with a backslash.
func (h *Handler) readQuoting(ctx context.Context) {
	h.quoting = dbmeta.Quoting{}
	if h.db == nil {
		return
	}
	if q, err := dbmeta.Dialect(h.u.Dialect).Quoting(ctx, h.DB()); err == nil {
		h.quoting = q
	}
}

// Quote returns v as a string literal, for :'name', or as a quoted name, for
// :"name" when ident is set, as the database of the connection reads it back.
// dbmeta writes both, as psql writes them with PQescapeLiteral and
// PQescapeIdentifier. A PostgreSQL literal with a backslash, in the form
// E'...', gets a space before it, as psql writes it.
//
// When the handler is not connected, or dbmeta cannot write statements for
// the database, Quote doubles the quote in v, which is what usql did before.
// psql refuses :'name' and :"name" without a connection.
func (h *Handler) Quote(v string, ident bool) (string, error) {
	if h.db == nil || h.u == nil {
		return feed.Double(v, ident)
	}
	d := dbmeta.Dialect(h.u.Dialect)
	var s string
	var err error
	if ident {
		s, err = dbdump.QuoteIdentifier(d, v)
	} else {
		s, err = dbdump.QuoteLiteral(d, v, h.quoting)
	}
	switch {
	case errors.Is(err, dbdump.ErrNoStyle):
		return feed.Double(v, ident)
	case errors.Is(err, dbmeta.ErrQuotingUnknown):
		return "", fmt.Errorf("quoting a value with a backslash for %s, which needs a setting of the session that usql could not read: %w", d, err)
	case err != nil:
		return "", err
	case !ident && strings.HasPrefix(s, "E'"):
		return " " + s, nil
	}
	return s, nil
}

// writeErrs writes each error of err to w on a line of its own. A joined
// error has several.
func writeErrs(w io.Writer, err error) {
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		for _, e := range j.Unwrap() {
			writeErrs(w, e)
		}
		return
	}
	if err != nil {
		fmt.Fprintln(w, "error:", err)
	}
}

// Reset empties the query buffer and forgets the last query.
func (h *Handler) Reset() {
	h.buf.Reset()
	h.lastExec, h.lastRaw = "", ""
}

// Push puts text in front of the input, as \e does with the edited query.
func (h *Handler) Push(text string) {
	h.src.Push(text)
}

// Buffer returns the query buffer.
func (h *Handler) Buffer() *feed.Buffer {
	return &h.buf
}

// Lookup returns the value of a variable, for expanding a statement.
func (h *Handler) Lookup(name string) (string, bool) {
	return env.Vars().Get(name)
}

// RunCommand runs the text of -c, as its own input. A statement left in the
// buffer at the end of the text is sent. The text fails when any of its
// entries fails, as a -c of psql fails when its statement fails. The rows of
// a COPY ... FROM STDIN in the text come from the standard input, and not
// from the text, as psql reads them.
func (h *Handler) RunCommand(text string) error {
	single, command := h.singleLineMode, h.command
	h.singleLineMode, h.command = true, true
	defer func() { h.singleLineMode, h.command = single, command }()
	return h.runText(text, true)
}

// maxAliasDepth is the number of aliases that can run one inside the other.
const maxAliasDepth = 16

// runAlias runs the text of an alias, as its own input. The words after the
// name of the alias are the variables arg1, arg2 and on while the text runs,
// and the variables return to their earlier values after it. A statement left
// in the buffer at its end stays there. Each error is written out once, where
// it happens.
func (h *Handler) runAlias(stderr io.Writer, body string, it feed.Item) error {
	if h.aliasDepth >= maxAliasDepth {
		fmt.Fprintln(stderr, "error:", text.ErrAliasTooDeep)
		return text.ErrAliasTooDeep
	}
	words, err := metacmd.Words(it, h.Quote, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return err
	}
	restore, err := setAliasArgs(words)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return err
	}
	h.aliasDepth++
	defer func() { h.aliasDepth-- }()
	err = h.runText(body, false)
	if rerr := restore(); rerr != nil {
		fmt.Fprintln(stderr, "error:", rerr)
		err = errors.Join(err, rerr)
	}
	return err
}

// setAliasArgs sets the variables arg1, arg2 and on to the words of an
// alias. It first unsets every variable that is named arg and a number, so
// that the text of the alias sees only its own words. A variable for a word
// that was not given is not set, and :name keeps its text, as psql keeps it.
// The function that setAliasArgs returns sets the variables back to the
// values they had before, and unsets the ones that were not set.
func setAliasArgs(words []string) (func() error, error) {
	vars := env.Vars()
	saved := make(map[string]string)
	for name, value := range vars.Vars() {
		if isAliasArg(name) {
			saved[name] = value
		}
	}
	restore := func() error {
		for name := range vars.Vars() {
			if isAliasArg(name) {
				if err := vars.Unset(name); err != nil {
					return err
				}
			}
		}
		for name, value := range saved {
			if err := vars.Set(name, value); err != nil {
				return err
			}
		}
		return nil
	}
	for name := range saved {
		if err := vars.Unset(name); err != nil {
			return nil, errors.Join(err, restore())
		}
	}
	for i, word := range words {
		if err := vars.Set("arg"+strconv.Itoa(i+1), word); err != nil {
			return nil, errors.Join(err, restore())
		}
	}
	return restore, nil
}

// isAliasArg reports whether name is the name of a word of an alias: arg and
// a number that does not start with 0, such as arg1 or arg12.
func isAliasArg(name string) bool {
	n, ok := strings.CutPrefix(name, "arg")
	if !ok || n == "" || n[0] == '0' {
		return false
	}
	for _, c := range n {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// runText runs s as its own input, which has \if blocks of its own, as a
// file has. It returns the error of the last entry that failed. When echo is
// set, the lines of s are echoed as the lines of a file are, as psql echoes
// the text of -c.
func (h *Handler) runText(s string, echo bool) error {
	src, cond := h.src, h.cond
	defer func() { h.src, h.cond = src, cond }()
	h.cond = nil
	var err error
	if h.src, err = feed.NewSource(feed.NewLines(strings.NewReader(s)), drivers.Language(h.u), nil); err != nil {
		return err
	}
	if echo {
		h.src.SetEcho(h.echoLine)
	}
	_, err = h.loop()
	return err
}

// Bind sets the bind parameters for the next query execution.
func (h *Handler) Bind(bind []interface{}) {
	h.bind = bind
}

// unbind returns the bind parameters.
func (h *Handler) unbind() []interface{} {
	v := h.bind
	h.bind = nil
	return v
}

// Prompt renders prompt as the handler renders prompt1. These escapes work:
//
//	%%       A percent sign.
//	%S       The short name of the driver and a colon, such as pg:, or
//	         (not connected).
//	%u       The short form of the URL, or (not connected).
//	%M       The host name of the database server.
//	%m       The host name of the database server, up to the first dot.
//	%>       A colon and the port of the database server, when the URL has a
//	         port.
//	%N       The user name and an @, when the URL has a user.
//	%n       The user name.
//	%/       A / and the name of the database in use, or the opaque part of
//	         the URL, such as the file of a SQLite database.
//	%~       As %/, but ~ for the name of the default database. As in psql,
//	         that is the database with the name of the user, or the database
//	         that PGDATABASE names.
//	%O       The opaque part of the URL.
//	%o       The base name of the opaque part of the URL.
//	%P       The path of the URL.
//	%p       The base name of the path of the URL. psql shows the process ID
//	         of the server here, and usql does not.
//	%#       # when the user of the session is a superuser, and > otherwise,
//	         as in psql. usql asks the database once, when it connects, with
//	         the statement that dbmeta has for it. A database that dbmeta
//	         has no statement for, or that cannot answer, shows >.
//	%R       In prompt1, = for a new statement, @ in a branch of \if that
//	         does not run, and - while the query buffer holds a statement.
//	         In prompt2, the state of the text before the row, as in psql:
//	         ' in a string, " in a quoted name, $ in a dollar quote, * in a
//	         block comment, ( in parentheses that are not closed, and -
//	         otherwise. In prompt3, nothing.
//	%l       The number of the line in the current statement, from 1, as in
//	         psql. In prompt1, it is the number of the first row of the
//	         entry, which is 1 for a new statement. In prompt2, it is the
//	         number of the row. In prompt3, it is the number of the last
//	         line of the COPY statement.
//	%x       The state of the transaction: nothing outside a transaction, *
//	         in a transaction, ! in a failed transaction, and ? when the
//	         state is not known.
//	%digits  The byte with the decimal code digits. A 0 before the digits
//	         makes the code octal, as %033 for the escape character, and 0x
//	         makes it hexadecimal.
//	%:name:  The value of the variable name, or nothing when it is not set.
//	%`cmd`   The output of the shell command cmd, without the line end at
//	         its end.
//	%[ %]    The text between them takes no columns on the terminal. Put
//	         escape sequences, such as colors, between them, so that the
//	         line editor knows how wide the prompt is. For example:
//	         '%[%033[1;33m%]%/%R%[%033[0m%]%# '.
//	%w       Spaces as wide as the last row of the last prompt1. The text
//	         between %[ and %], and escape sequences, are not counted. Use it
//	         in prompt2 or prompt3, so that the rows line up with the first.
func (h *Handler) Prompt(prompt string) string {
	return h.render(prompt, 1)
}

// RowPrompt returns the prompt of a row of an entry that starts after a line
// end. It is the function that the line editor's WithRowPrompt calls, with
// all the text of the entry before the row. It is prompt2, with %R and %l
// for that row.
//
// The line editor calls it on the goroutine that called ReadLine, which is
// the goroutine of the handler's loop, so it reads the handler with no lock.
// While the handler reads a line of raw input, as for \prompt or the rows of
// a COPY, it returns nothing, and the line editor draws the marker that
// prompt sets.
func (h *Handler) RowPrompt(before string) string {
	if h.reading {
		return ""
	}
	return h.expand(env.Setting("prompt2"), 2, &before)
}

// render expands the escapes of prompt, which is prompt1, prompt2 or prompt3
// as n is 1, 2 or 3. %R differs in each.
func (h *Handler) render(prompt string, n int) string {
	return h.expand(prompt, n, nil)
}

// expand is render, for the row of an entry after the text before. before is
// nil for every prompt but the prompt2 of a row after a line end.
func (h *Handler) expand(prompt string, n int, before *string) string {
	r, connected := []rune(prompt), h.db != nil
	end := len(r)
	var buf []byte
	for i := 0; i < end; i++ {
		if r[i] != '%' {
			buf = append(buf, string(r[i])...)
			continue
		}
		switch c := grab(r, i+1, end); c {
		case '%': // literal
			buf = append(buf, '%')
		case 'S': // short driver name
			if connected {
				s := dburl.ShortAlias(h.u.Scheme)
				if s == "" {
					s = dburl.ShortAlias(h.u.SchemeName)
				}
				if s == "" {
					s = text.UnknownShortAlias
				}
				buf = append(buf, s+":"...)
			} else {
				buf = append(buf, text.NotConnected...)
			}
		case 'u': // dburl short
			if connected {
				buf = append(buf, h.u.Short()...)
			} else {
				buf = append(buf, text.NotConnected...)
			}
		case 'M': // full host name with domain
			if connected {
				buf = append(buf, h.host().Hostname()...)
			}
		case 'm': // host name truncated at first dot, or [local] if it's a domain socket
			if connected {
				s := h.host().Hostname()
				if i := strings.Index(s, "."); i != -1 {
					s = s[:i]
				}
				buf = append(buf, s...)
			}
		case '>': // the port number
			if connected {
				s := h.host().Port()
				if s != "" {
					s = ":" + s
				}
				buf = append(buf, s...)
			}
		case 'N': // database user
			if connected && h.u.User != nil {
				s := h.u.User.Username()
				if s != "" {
					buf = append(buf, s+"@"...)
				}
			}
		case 'n': // database user
			if connected && h.u.User != nil {
				buf = append(buf, h.u.User.Username()...)
			}
		case '/', '~': // database name, and ~ for the default database
			s, name := h.databaseText()
			if c == '~' && name != "" && h.defaultDatabase(name) {
				s = strings.TrimSuffix(s, name) + "~"
			}
			buf = append(buf, s...)
		case 'O':
			if connected {
				buf = append(buf, h.u.Opaque...)
			}
		case 'o':
			if connected {
				buf = append(buf, filepath.Base(h.u.Opaque)...)
			}
		case 'P':
			if connected {
				buf = append(buf, h.u.Path...)
			}
		case 'p':
			if connected {
				buf = append(buf, path.Base(h.u.Path)...)
			}
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			// a byte by its code: decimal, octal after a 0, or hexadecimal
			// after 0x
			j, base := i+1, 10
			switch {
			case c == '0' && grab(r, j+1, end) == 'x':
				j, base = j+2, 16
			case c == '0':
				j, base = j+1, 8
			}
			k := j
			for k < end && isDigit(r[k], base) {
				k++
			}
			if b, err := strconv.ParseUint(string(r[j:k]), base, 8); err == nil {
				buf = append(buf, byte(b))
			}
			// the i++ below and the i++ of the loop move i to k
			i = k - 2
		case '#': // # for a superuser, and > otherwise, as in psql
			if h.superuser {
				buf = append(buf, '#')
			} else {
				buf = append(buf, '>')
			}
		case 'R': // statement state
			// = for a new statement, @ for a new statement in a branch of
			// \if that does not run, and - while the buffer holds a
			// statement. A row after a line end shows the state of the
			// text before it, such as ' in a string. psql shows @ only in
			// prompt1, and prompt3 shows nothing.
			switch {
			case n == 3:
			case n == 2 && before != nil:
				buf = append(buf, feed.State(h.src.Parser(), h.src.Pending()+*before))
			case n == 2 || !h.buf.Empty():
				buf = append(buf, '-')
			case !h.cond.active():
				buf = append(buf, '@')
			default:
				buf = append(buf, '=')
			}
		case 'l': // the number of the line in the statement
			var l int
			if n == 2 && before != nil {
				l = h.rowNumber(*before)
			} else {
				l = h.lineNumber(n)
			}
			buf = strconv.AppendInt(buf, int64(l), 10)
		case 'x': // empty when not in a transaction block, * in transaction block, ! in failed transaction block, or ? when indeterminate
			buf = append(buf, h.txStatus().String()...)
		case ':', '`':
			// the value of a variable, or the output of a shell command,
			// up to the next : or `, or to the end of the prompt
			j := i + 2
			k := j
			for k < end && r[k] != c {
				k++
			}
			s := string(r[j:k])
			if c == ':' {
				v, _ := h.Lookup(s)
				buf = append(buf, v...)
			} else if out, err := env.Exec(s); err == nil {
				buf = append(buf, out...)
			}
			// the i++ below and the i++ of the loop move i past the : or `
			i = k - 1
		case '[':
			// the line editor gives no columns to the text between the
			// bytes 1 and 2, as readline does
			buf = append(buf, '\x01')
		case ']':
			buf = append(buf, '\x02')
		case 'w':
			buf = append(buf, strings.Repeat(" ", h.promptWidth)...)
		}
		i++
	}
	return string(buf)
}

// countLines adds the lines of the statement it to the lines of the current
// statement, for %l. A statement with no ';' goes on, so the next line is the
// line after its last. The line of the ';' of a statement stays the current
// line while the statement runs, so that prompt3 of a COPY shows it.
func (h *Handler) countLines(it feed.Item) {
	n := statementLines(it.Text)
	if it.Terminated {
		n--
	}
	h.lines += max(n, 0)
}

// lineNumber returns the number of the line in the current statement that
// prompt n is drawn for, from 1, for %l. At a terminal, the line editor
// draws prompt1 on the first row of an entry. The marker of prompt2, which
// the line editor draws on a row that only wraps, shows the number of the
// second row. rowNumber gives the number of each row after a line end. The
// source can hold the first lines of a statement that it has not fed yet,
// such as the text of \e with no ';', and they count. prompt3 is drawn while
// a statement runs, and the text that the source holds then is not part of
// that statement.
//
// psql does not count a line that ends inside parentheses, a string or a
// comment, so its %l stays the same on the rows of a statement in
// parentheses. usql counts each line that is not empty, which is what the
// documentation of psql says that %l shows.
func (h *Handler) lineNumber(n int) int {
	l := h.lines + 1
	if n != 3 {
		// a comment before a statement is not part of it
		if items, err := h.src.Parser().Parse(h.src.Pending()); err == nil {
			for _, it := range items {
				if it.Kind == feed.Statement {
					l += statementLines(it.Text)
				}
			}
		}
	}
	if n == 2 {
		l++
	}
	return l
}

// rowNumber returns the number of the line in the current statement of the
// row of an entry that starts after before, from 1, for %l in prompt2. The
// source reads the entry after the text that it holds and has not fed, so
// the two are parsed together. The statement still open at their end is the
// current statement. When a ';' or a meta command comes before it, it starts
// in that text, and its lines there are all that count. Otherwise it goes on
// from the statement of the lines that the handler has already counted. As
// in lineNumber, a comment before a statement and an empty line do not
// count.
func (h *Handler) rowNumber(before string) int {
	items, err := h.src.Parser().Parse(h.src.Pending() + before)
	if err != nil {
		return h.lineNumber(2)
	}
	l := h.lines + 1
	for _, it := range items {
		switch {
		case it.Kind == feed.Command, it.Terminated:
			// the next statement starts after it
			l = 1
		default:
			l += statementLines(it.Text)
		}
	}
	return l
}

// statementLines returns how many lines the text of a statement takes. As in
// psql, an empty line is not counted.
func statementLines(s string) int {
	n := 0
	for line := range strings.Lines(s) {
		if strings.TrimRight(line, "\r\n") != "" {
			n++
		}
	}
	return n
}

// databaseText returns what %/ shows, and the name of the database in it.
func (h *Handler) databaseText() (string, string) {
	switch {
	case h.db == nil:
	case h.u.Opaque != "":
		return h.u.Opaque, h.u.Opaque
	case h.database.Valid:
		// the current database, which follows USE, after the / that the
		// path of a URL has
		if h.database.V != "" {
			return "/" + h.database.V, h.database.V
		}
	case h.u.Path != "" && h.u.Path != "/":
		return h.u.Path, strings.TrimPrefix(h.u.Path, "/")
	}
	return "", ""
}

// defaultDatabase reports whether name is the default database, which %~
// shows as ~. As in psql, that is the database with the name of the user, or
// the database that PGDATABASE names. The user is the user of the URL, or the
// user of the system when the URL has none.
func (h *Handler) defaultDatabase(name string) bool {
	var user string
	if h.u != nil && h.u.User != nil {
		user = h.u.User.Username()
	}
	if user == "" && h.user != nil {
		user = h.user.Username
	}
	if name == user {
		return true
	}
	db, ok := os.LookupEnv("PGDATABASE")
	return ok && db == name
}

// isDigit reports whether c is a digit of base, which is 8, 10 or 16.
func isDigit(c rune, base int) bool {
	switch base {
	case 8:
		return '0' <= c && c <= '7'
	case 16:
		return unicode.Is(unicode.ASCII_Hex_Digit, c)
	}
	return '0' <= c && c <= '9'
}

// shownWidth returns the number of columns that the last row of the prompt s
// takes on the terminal, for %w. As in psql, the text between the bytes 1
// and 2, which %[ and %] write, takes no columns. An escape sequence takes
// none either, so that a color counts as nothing when it is not between %[
// and %].
func shownWidth(s string) int {
	w, shown := 0, true
	for i := 0; i < len(s); {
		switch c := s[i]; {
		case c == '\x01':
			shown = false
			i++
		case c == '\x02':
			shown = true
			i++
		case !shown:
			i++
		case c == '\n':
			w = 0
			i++
		case c == '\x1b':
			i += escapeLen(s[i:])
		default:
			r, n := utf8.DecodeRuneInString(s[i:])
			w += runewidth.RuneWidth(r)
			i += n
		}
	}
	return w
}

// escapeLen returns the length of the escape sequence at the start of s. It
// is a control sequence, such as a color, or an operating system command,
// such as the title of the window, or else the escape and one byte.
func escapeLen(s string) int {
	if len(s) < 2 {
		return len(s)
	}
	switch s[1] {
	case '[':
		// the final byte is in @ to ~
		for i := 2; i < len(s); i++ {
			if '@' <= s[i] && s[i] <= '~' {
				return i + 1
			}
		}
		return len(s)
	case ']':
		// the command ends with BEL, or with ESC and a backslash
		for i := 2; i < len(s); i++ {
			switch {
			case s[i] == '\a':
				return i + 1
			case s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '\\':
				return i + 2
			}
		}
		return len(s)
	}
	return 2
}

// txStatus returns the state of the transaction of the session, for the %x
// of the prompt. When the driver cannot read it, a transaction of \begin is
// the only one that usql knows of.
func (h *Handler) txStatus() drivers.TxStatus {
	if h.db == nil {
		return drivers.TxUnknown
	}
	if status := drivers.Transaction(h.u, h.conn); status != drivers.TxUnknown {
		return status
	}
	if h.tx != nil {
		return drivers.TxActive
	}
	return drivers.TxIdle
}

// host returns the URL whose host and port the prompt shows. For a forward,
// it is the URL that the forward resolved, such as pg.prod in
// k+cnpg://pg.prod/app, because the local port changes on each connection.
func (h *Handler) host() *dburl.URL {
	if h.fwd != nil {
		return h.fwdURL
	}
	return h.u
}

// Interactive reports whether the handler reads entries from the line editor
// at a terminal.
func (h *Handler) Interactive() bool {
	return h.iactive
}

// IO returns the session of the line editor.
func (h *Handler) IO() *rline.Prompt {
	return h.l
}

// User returns the user for the handler.
func (h *Handler) User() *user.User {
	return h.user
}

// URL returns the URL for the handler.
func (h *Handler) URL() *dburl.URL {
	return h.u
}

// DB returns where the statements of the session run: the transaction when
// one is open, and otherwise the connection of the session. When the session
// has no connection, and one cannot be taken, it returns the pool.
func (h *Handler) DB() drivers.DB {
	switch {
	case h.tx != nil:
		return h.tx
	case h.db == nil:
		return nil
	case h.conn == nil:
		conn, err := drivers.NewSession(context.Background(), h.db)
		if err != nil {
			return h.db
		}
		h.conn = conn
	}
	return h.conn
}

// completionDB returns where completion reads the names of the database: the
// pool, so that a completion that reaches its limit of time cannot end the
// connection of the session. Each connection to a SQLite database in memory
// is a database of its own, so there it is the connection of the session
// (W97).
func (h *Handler) completionDB() dbmeta.Queryer {
	if inMemory(h.u) {
		return sessionQueryer{h}
	}
	return h.db
}

// inMemory reports whether u opens a SQLite database in memory. An empty name
// is a temporary database, which each connection has its own of too.
func inMemory(u *dburl.URL) bool {
	if u == nil || u.Dialect != "sqlite3" {
		return false
	}
	dsn, uri := strings.CutPrefix(u.DSN, "file:")
	name, query, _ := strings.Cut(dsn, "?")
	return name == "" || name == ":memory:" || uri && strings.Contains(query, "mode=memory")
}

// sessionQueryer runs a query where the statements of the session run at the
// time of the query, which can be a transaction.
type sessionQueryer struct {
	h *Handler
}

// QueryContext satisfies dbmeta.Queryer.
func (q sessionQueryer) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	db := q.h.DB()
	if db == nil {
		return nil, text.ErrNotConnected
	}
	return db.QueryContext(ctx, query, args...)
}

// lost drops the connection of the session when err says that it is gone, so
// that the next statement takes a new one, and reports whether it did. The
// state of the old session, such as a SET, is gone with it.
func (h *Handler) lost(err error) bool {
	if h.conn == nil || h.tx != nil || !drivers.IsConnLost(err) {
		return false
	}
	_ = h.conn.Close()
	h.conn = nil
	return true
}

// LastExec returns the last executed statement.
func (h *Handler) LastExec() string {
	return h.lastExec
}

// LastRaw returns the last raw (non-interpolated) executed statement.
func (h *Handler) LastRaw() string {
	return h.lastRaw
}

// Open handles opening a specified database URL, passing either a single
// string in the form of a URL, or more than one string, in which case the
// first string is treated as a driver name, and the remaining strings are
// joined (with a space) and passed as a DSN to sql.Open.
//
// If there is only one parameter, and it is not a well formatted URL, but
// appears to be a file on disk, then an attempt will be made to open it with
// an appropriate driver (mysql, postgres, sqlite3) depending on the type (unix
// domain socket, directory, or regular file, respectively).
func (h *Handler) Open(ctx context.Context, params ...string) error {
	if len(params) == 0 || params[0] == "" {
		// with no argument, \c opens a forward again, as after it was lost
		if h.fwdDSN == "" {
			return nil
		}
		params = []string{h.fwdDSN}
	}
	if h.tx != nil {
		return text.ErrPreviousTransactionExists
	}
	// name is the name of a named connection, or the URL
	name := params[0]
	if len(params) == 1 {
		if v, ok := env.Vars().GetConn(params[0]); ok {
			params = v
		}
	}
	u, err := drivers.URL(params...)
	if err != nil {
		return err
	}
	var fwdURL *dburl.URL
	var fwd *dbfwd.Forward
	if len(params) < 2 {
		// a URL with no password takes the password that the password
		// command gives
		h.CommandPassword(ctx, name, u)
		// a URL such as k+cnpg://pg.prod/app opens through a forward. The
		// current connection stays when the forward cannot start.
		if dbfwd.Handles(u) {
			if fwd, err = h.forward(ctx, u); err != nil {
				return err
			}
			fwdURL = u
			if u, err = fwd.URL(ctx); err != nil {
				_ = fwd.Close()
				return err
			}
		}
		// the URL of the forward gets the parameters of every URL
		h.reparseURL(u)
	}
	// the new connection replaces the current one
	h.drop()
	h.u, h.fwd, h.fwdURL, h.fwdDSN = u, fwd, fwdURL, ""
	if fwd != nil {
		h.fwdDSN = params[0]
	}
	// open connection
	h.db, err = drivers.Open(ctx, h.u, h.GetOutput, h.l.Stderr)
	if err != nil && !drivers.IsPasswordErr(h.u, err) {
		defer h.Close()
		return err
	}
	// read what follows in the grammar of the dialect
	if err := h.setLanguage(); err != nil {
		return err
	}
	// force error/check connection
	if err == nil {
		if err = drivers.Ping(ctx, h.u, h.db); err == nil {
			if h.l.Interactive() {
				c := complete.New(complete.WithCommands(metacmd.Completions()), complete.WithConnStrings(h.connStrings()), complete.WithKeywords(h.keywords))
				if m, err := h.metadata(ctx); err == nil {
					c = complete.New(
						complete.WithCommands(metacmd.Completions()),
						complete.WithSource(describe.Source(m, h.completionDB())),
						complete.WithConnStrings(h.connStrings()),
						complete.WithKeywords(h.keywords),
					)
				}
				h.l.SetCompleter(c)
			}
			h.readDatabase(ctx)
			h.readSuperuser(ctx)
			h.readQuoting(ctx)
			h.setConnVars(ctx)
			return h.Version(ctx)
		}
	}
	// bail without getting password. A forward reads its password where the
	// database runs, so a prompt cannot help.
	if h.nopw || h.fwd != nil || !drivers.IsPasswordErr(h.u, err) || len(params) > 1 || !h.l.Interactive() {
		defer h.Close()
		return err
	}
	// print the error
	fmt.Fprintln(h.l.Stderr(), "error:", err)
	// otherwise, try to collect a password ...
	dsn, err := h.Password(params[0])
	if err != nil {
		// close connection
		defer h.Close()
		return err
	}
	// reconnect
	return h.Open(ctx, dsn)
}

func (h *Handler) connStrings() []string {
	available := drivers.Available()
	names := make([]string, 0, len(available))
	for schema := range available {
		_, aliases := dburl.SchemeNameAndAliases(schema)
		// TODO should we create all combinations of space, :, :// and +transport ?
		names = append(names, schema)
		names = append(names, aliases...)
	}
	// the schemes that dbfwd opens through a forward
	if name, aliases := dburl.SchemeNameAndAliases("k8s"); name != "" && dbfwd.Handles(&dburl.URL{SchemeName: name}) {
		names = append(names, name)
		names = append(names, aliases...)
	}
	return append(names, slices.Sorted(maps.Keys(env.Vars().Conn()))...)
}

// reparseURL parses the URL of a forward again, so that it gets the
// parameters that usql adds to each URL, such as the application name.
func (h *Handler) reparseURL(u *dburl.URL) {
	if z, err := drivers.ParseURL(u.String()); err == nil {
		*u = *z
	}
}

// Password collects a password from input, and returns a modified DSN
// including the collected password.
func (h *Handler) Password(dsn string) (string, error) {
	u, err := passwordURL(dsn)
	if err != nil {
		return "", err
	}
	return h.askPassword(u)
}

// ForcePassword returns dsn with a password, as -W asks for one. A URL with no
// password takes the password that the password command gives. When the
// command gives none, or the URL has a password, it asks for the password.
func (h *Handler) ForcePassword(ctx context.Context, dsn string) (string, error) {
	u, err := passwordURL(dsn)
	if err != nil {
		return "", err
	}
	if !hasPassword(u) {
		if h.CommandPassword(ctx, dsn, u); hasPassword(u) {
			return u.String(), nil
		}
	}
	return h.askPassword(u)
}

// askPassword asks for a password, and returns u with it as the text of a
// URL. The user is the user of u, or else the user of the system.
func (h *Handler) askPassword(u *dburl.URL) (string, error) {
	// the output so far goes out before the question
	h.endPage()
	pass, err := h.readPassword(text.EnterPassword)
	if err != nil {
		return "", err
	}
	u.User = url.UserPassword(h.urlUser(u), pass)
	return u.String(), nil
}

// urlUser returns the user of u, or else the user of the system, which a
// password goes with.
func (h *Handler) urlUser(u *dburl.URL) string {
	switch {
	case u.User != nil:
		return u.User.Username()
	case h.user != nil:
		return h.user.Username
	}
	return ""
}

// passwordSeconds is the number of seconds that a password command can run
// before usql stops it. The README states it, and TestDocNumbers checks it.
const passwordSeconds = 10

// CommandPassword adds to u the password that the password command of the
// connection gives, when u has no password. name is the name of the named
// connection that u comes from, or the text of the URL. The command of a
// named connection wins over the setting password_command.
//
// No command runs for a URL that cannot hold a password, such as the path of
// a SQLite file, or for a URL that dbfwd opens, which reads its password
// where the database runs. An error of the command goes to standard error,
// and u stays as it is. The password is never printed.
func (h *Handler) CommandPassword(ctx context.Context, name string, u *dburl.URL) {
	command := env.Vars().PasswordCommand(name)
	switch conn, ok := env.Vars().GetConn(name); {
	case command == "", hasPassword(u), u.Opaque != "", dbfwd.Handles(u):
		return
	case ok && len(conn) != 1:
		// a driver and its parameters hold no URL to add a password to
		return
	}
	user := h.urlUser(u)
	// the output so far goes out before the command, which can ask
	// questions on the terminal
	h.endPage()
	pass, err := env.ReadPassword(ctx, command, passwordInput(u, user), h.l.Stderr(), h.pwTimeout)
	switch {
	case err != nil:
		fmt.Fprintln(h.l.Stderr(), "error:", err)
		return
	case pass == "":
		return
	}
	// dburl builds the DSN of the driver again, with the password. The
	// error of the parse can hold the URL, and so the password, and is not
	// shown.
	prev := u.User
	u.User = url.UserPassword(user, pass)
	z, err := drivers.ParseURL(u.String())
	if err != nil {
		u.User = prev
		fmt.Fprintln(h.l.Stderr(), "error:", fmt.Sprintf(text.PasswordCommandUnusable, command))
		return
	}
	*u = *z
}

// hasPassword reports whether u has a password.
func hasPassword(u *dburl.URL) bool {
	if u.User == nil {
		return false
	}
	_, ok := u.User.Password()
	return ok
}

// passwordInput returns the standard input of a password command for u. It
// has one line of KEY=VALUE for each of protocol, host, port, database and
// username, as git gives its credential helpers. The values are those that
// dburl normalizes from u, so the protocol is the full name of the scheme.
// The username is user. A key whose value is empty, or that holds a line
// break, is left out.
func passwordInput(u *dburl.URL, user string) []byte {
	values := strings.Split(u.Normalize("\x00", "", 0), "\x00")
	if len(values) != 5 {
		return nil
	}
	values[4] = user
	var b bytes.Buffer
	for i, key := range []string{"protocol", "host", "port", "database", "username"} {
		if values[i] == "" || strings.ContainsAny(values[i], "\r\n") {
			continue
		}
		b.WriteString(key + "=" + values[i] + "\n")
	}
	return b.Bytes()
}

// passwordURL returns the URL that a password is asked for: dsn, or the URL
// of the named connection dsn.
func passwordURL(dsn string) (*dburl.URL, error) {
	dsn, err := passwordDSN(dsn)
	if err != nil {
		return nil, err
	}
	u, err := drivers.ParseURL(dsn)
	if err != nil {
		return nil, err
	}
	if dbfwd.Handles(u) {
		return nil, text.ErrPasswordForward
	}
	return u, nil
}

// readPassword asks for a password with the prompt. The end of the input
// before an answer is an error, and not the end of the session, so that -W
// with no input fails and does not exit with the status 0.
func (h *Handler) readPassword(prompt string) (string, error) {
	pass, err := h.l.Password(prompt)
	if errors.Is(err, io.EOF) {
		return "", text.ErrNoPasswordEntered
	}
	return pass, err
}

// passwordDSN returns the URL that a password is asked for: dsn, or the URL
// of the named connection dsn. A named connection of a driver and its
// parameters holds no URL to add a password to.
func passwordDSN(dsn string) (string, error) {
	switch conn, ok := env.Vars().GetConn(dsn); {
	case dsn == "":
		return "", text.ErrMissingDSN
	case ok && len(conn) != 1:
		return "", text.ErrNamedConnectionIsNotAURL
	case ok:
		return conn[0], nil
	}
	return dsn, nil
}

// Close closes the database connection if it is open, and stops its forward.
func (h *Handler) Close() error {
	if h.tx != nil {
		return text.ErrPreviousTransactionExists
	}
	var drv string
	if h.u != nil {
		drv = h.u.SchemeName
	}
	err := h.drop()
	h.u, h.fwdURL, h.fwdDSN = nil, nil, ""
	return drivers.WrapErr(drv, err)
}

// drop closes the connection of the session, the pool and the forward, and
// returns the error of closing the pool.
func (h *Handler) drop() error {
	var err error
	if h.conn != nil {
		_ = h.conn.Close()
	}
	if h.db != nil {
		err = h.db.Close()
	}
	if h.fwd != nil {
		_ = h.fwd.Close()
	}
	h.db, h.conn, h.fwd, h.meta, h.database, h.superuser = nil, nil, nil, nil, sql.Null[string]{}, false
	h.quoting = dbmeta.Quoting{}
	for _, name := range connVars {
		_ = env.Vars().Unset(name)
	}
	return err
}

// connVars are the variables of the connection, which psql sets when it
// connects, and unsets when it disconnects.
var connVars = []string{"DBNAME", "HOST", "PORT", "USER", "SERVER_VERSION_NAME", "SERVER_VERSION_NUM"}

// setConnVars sets the variables of the connection, as psql sets them after
// it connects. DBNAME, HOST, PORT and USER come from the URL, as dburl reads
// it, so a field that the URL does not give is empty. For a forward, HOST and
// PORT come from the URL that the forward resolved, as the prompt shows them.
// SERVER_VERSION_NAME is the version that dbmeta reads, and is not set for a
// database that dbmeta has no model for, or whose version it cannot read.
// SERVER_VERSION_NUM is the same version as one number, such as 180006 for
// PostgreSQL 18.6, and dbmeta builds it. It is not set for a database that
// has no such number, such as SQLite.
func (h *Handler) setConnVars(ctx context.Context) {
	_, _, dbname, user := urlFields(h.u)
	host, port, _, _ := urlFields(h.host())
	v := env.Vars()
	_ = v.Set("DBNAME", dbname)
	_ = v.Set("HOST", host)
	_ = v.Set("PORT", port)
	_ = v.Set("USER", user)
	if _, ok := dbmeta.Dialect(h.u.Dialect).Info(); !ok {
		return
	}
	m, err := h.metadata(ctx)
	if err != nil {
		return
	}
	if ver := m.Version().Main(); !ver.Unknown && len(ver.Parts) != 0 {
		_ = v.Set("SERVER_VERSION_NAME", ver.String())
	}
	if num, ok := m.Dialect().VersionNum(m.Version()); ok {
		_ = v.Set("SERVER_VERSION_NUM", strconv.Itoa(num))
	}
}

// urlFields returns the host, the port, the database and the user of u, as
// dburl reads them. The path of an opaque URL, such as sq:file.db, is the
// database.
func urlFields(u *dburl.URL) (string, string, string, string) {
	var user string
	if u.User != nil {
		user = u.User.Username()
	}
	if u.Opaque != "" {
		return "", "", u.Opaque, user
	}
	// Normalize joins the driver, the host, the port, the database and the
	// user with the separator, and no field of a URL holds a NUL
	f := strings.Split(u.Normalize("\x00", "", 0), "\x00")
	if len(f) != 5 {
		return "", "", "", user
	}
	return f[1], f[2], f[3], user
}

// forward starts the forward for u. At a terminal, kubectl and the other
// tools that dbfwd runs get the terminal, so that a login can prompt.
func (h *Handler) forward(ctx context.Context, u *dburl.URL) (*dbfwd.Forward, error) {
	var opts []dbfwd.Option
	if h.l.Interactive() {
		opts = append(opts, dbfwd.WithInteractive(h.l.Release))
	}
	return dbfwd.Resolve(ctx, u, opts...)
}

// Forward returns the URL that the forward of the connection resolved, and
// the forward. Both are nil when the connection has no forward.
func (h *Handler) Forward() (*dburl.URL, *dbfwd.Forward) {
	if h.fwd == nil {
		return nil, nil
	}
	return h.fwdURL, h.fwd
}

// forwardLost returns why the forward of the connection was lost, and nil
// while it runs or when there is none.
func (h *Handler) forwardLost() error {
	if h.fwd == nil {
		return nil
	}
	select {
	case <-h.fwd.Done():
	default:
		return nil
	}
	if err := h.fwd.Err(); err != nil {
		return fmt.Errorf(text.ForwardLost, err)
	}
	return nil
}

// ReadVar reads a variable from the interactive prompt, saving it to
// environment variables.
func (h *Handler) ReadVar(typ, prompt string) (string, error) {
	var masked bool
	// check type
	switch typ {
	case "password":
		masked = true
	case "string", "int", "uint", "float", "bool":
	default:
		return "", text.ErrInvalidType
	}
	// the output so far goes out before the question
	h.endPage()
	var v string
	var err error
	if masked {
		if prompt == "" {
			prompt = text.EnterPassword
		}
		v, err = h.l.Password(prompt)
	} else {
		v, err = h.readAnswer(prompt)
	}
	// Ctrl-C leaves the variable as it was, and is no error, as in psql
	if errors.Is(err, rline.ErrInterrupted) {
		return "", err
	}
	switch typ {
	case "int":
		_, err = strconv.ParseInt(v, 10, 64)
	case "uint":
		_, err = strconv.ParseUint(v, 10, 64)
	case "float":
		_, err = strconv.ParseFloat(v, 64)
	case "bool":
		var b bool
		if b, err = strconv.ParseBool(v); err == nil {
			v = fmt.Sprintf("%t", b)
		}
	}
	if err != nil {
		errstr := err.Error()
		if i := strings.LastIndex(errstr, ":"); i != -1 {
			errstr = strings.TrimSpace(errstr[i+1:])
		}
		return "", fmt.Errorf(text.InvalidValue, typ, v, errstr)
	}
	return v, nil
}

// readAnswer reads the answer to \prompt. A file of \i, -f or init.sql does
// not hold the answers to its \prompt. The handler that runs the file reads
// them, as psql reads them from the terminal, or from the standard input with
// -f. A pipe holds the answer on its next line. Otherwise, the line editor
// reads the answer from the terminal or from the standard input.
func (h *Handler) readAnswer(prompt string) (string, error) {
	switch {
	case h.outer != nil:
		return h.outer.readAnswer(prompt)
	case h.stdin && !h.iactive:
		// the input that New was given, and not the text of -c or of an
		// alias that runs now
		return h.input.ReadLine(prompt)
	}
	// the answer is not an entry, so it is always finished, and it stays
	// out of the history
	return h.readUnrecorded(prompt)
}

// ChangePassword changes a password for the user.
func (h *Handler) ChangePassword(user string) (string, error) {
	if h.db == nil {
		return "", text.ErrNotConnected
	}
	if !h.l.Interactive() {
		return "", text.ErrNotInteractive
	}
	// the output so far goes out before the question
	h.endPage()
	var err error
	if err = drivers.CanChangePassword(h.u); err != nil {
		return "", err
	}
	var newpw, newpw2, oldpw string
	// ask for previous password
	if user == "" && drivers.RequirePreviousPassword(h.u) {
		oldpw, err = h.readPassword(text.EnterPreviousPassword)
		if err != nil {
			return "", err
		}
	}
	// attempt to get passwords
	for i := 0; i < 3; i++ {
		if newpw, err = h.readPassword(text.NewPassword); err != nil {
			return "", err
		}
		if newpw2, err = h.readPassword(text.ConfirmPassword); err != nil {
			return "", err
		}
		if newpw == newpw2 {
			break
		}
		fmt.Fprintln(h.l.Stderr(), text.PasswordsDoNotMatch)
	}
	// verify passwords match
	if newpw != newpw2 {
		return "", text.ErrPasswordAttemptsExhausted
	}
	return drivers.ChangePassword(h.u, h.DB(), user, newpw, oldpw)
}

// Version prints the database version information after a successful
// connection. It prints only when the handler reads from the terminal and the
// output is a terminal too, as psql prints its banner. So -c, -f, --dump and
// output to a file or a pipe get no line that is not their output.
func (h *Handler) Version(ctx context.Context) error {
	if env.Setting("show_host_information") != "true" || !h.iactive || !stdoutIsTerminal() {
		return nil
	}
	if h.db == nil {
		return text.ErrNotConnected
	}
	var ver string
	var err error
	if _, ok := dbmeta.Dialect(h.u.Dialect).Info(); ok && !drivers.OwnVersion(h.u) {
		var m *dbmeta.Meta
		if m, err = h.metadata(ctx); err == nil {
			ver = m.String()
		}
	} else {
		ver, err = drivers.Version(ctx, h.u, h.DB())
	}
	switch {
	case err != nil:
		ver = fmt.Sprintf("<unknown, error: %v>", err)
	case ver == "":
		ver = "<unknown>"
	}
	// the message goes to the terminal and not to the pager, as in psql, so
	// that a long version does not open the pager
	if env.Setting("quiet") != "on" {
		fmt.Fprintln(h.l, fmt.Sprintf(text.ConnInfo, h.u.SchemeName, ver))
		if h.fwd != nil {
			fmt.Fprintln(h.l, fmt.Sprintf(text.ForwardInfo, h.fwd))
		}
	}
	return nil
}

// stdoutIsTerminal reports whether the standard output of the process is a
// terminal. The line editor writes to it.
func stdoutIsTerminal() bool {
	fd := os.Stdout.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

// Print formats according to a format specifier and writes to handler's standard output.
func (h *Handler) Print(s string, v ...interface{}) {
	if env.Setting("quiet") == "on" {
		return
	}
	fmt.Fprintln(h.Stdout(), fmt.Sprintf(s, v...))
}

// doExecDescribe writes the name and the type of each column of the result of
// the query, without running it, as psql's \gdesc does.
func (h *Handler) doExecDescribe(ctx context.Context, w io.Writer, _ metacmd.Option, _, sqlstr string, _ bool, _ []interface{}) error {
	// DB takes the connection of the session when there is none yet, and a
	// driver describes the query on that connection
	db := h.DB()
	var conn drivers.DB
	if h.conn != nil {
		conn = h.conn
	}
	cols, err := drivers.Describe(ctx, h.u, db, conn, sqlstr)
	switch {
	case errors.Is(err, drivers.ErrDescribeNotSupported):
		return &cmdError{fmt.Errorf(`\gdesc: %w`, err)}
	case err != nil:
		return err
	case len(cols) == 0:
		fmt.Fprintln(w, text.GdescNoColumns)
		return nil
	}
	values := make([][]any, len(cols))
	for i, c := range cols {
		values[i] = []any{c.Name, c.Type}
	}
	return describe.Table(w, "", []string{"Column", "Type"}, values)
}

// doExecWatch repeatedly executes a query against the database.
func (h *Handler) doExecWatch(ctx context.Context, w io.Writer, opt metacmd.Option, prefix, sqlstr string, qtyp bool, bind []interface{}) error {
	for {
		// the actual output that psql has: "Mon Jan 2006 3:04:05 PM MST" -- which is _slightly_ different than RFC1123
		// fmt.Fprintf(w, "%s (every %fs)\n\n", time.Now().Format("Mon Jan 2006 3:04:05 PM MST"), float64(opt.Watch)/float64(time.Second))
		fmt.Fprintf(w, "%s (every %v)\n", time.Now().Format(time.RFC1123), opt.Watch)
		fmt.Fprintln(w)
		if err := h.doExecSingle(ctx, w, opt, prefix, sqlstr, qtyp, bind); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			if err := ctx.Err(); err != nil && !errors.Is(err, context.Canceled) {
				return err
			}
			return nil
		case <-time.After(opt.Watch):
		}
	}
}

// doExecChart executes a single query against the database, displaying its output as a chart.
func (h *Handler) doExecChart(ctx context.Context, w io.Writer, opt metacmd.Option, prefix, sqlstr string, qtyp bool, bind []interface{}) error {
	stdout := h.l
	// Report a missing renderer before anything else. Without one no terminal
	// and no argument can draw a chart, and reporting the terminal first would
	// name the wrong cause. The source of a chart needs no renderer.
	if _, ok := opt.Params["source"]; !ok && !charts.Available() {
		return &cmdError{text.ErrChartsNotSupported}
	}
	cfg, err := charts.ParseArgs(opt.Params)
	if err != nil {
		return &cmdError{err}
	}
	// a chart written to a file is not drawn in the terminal, so only a
	// chart for the terminal needs its graphics
	enc := env.TermGraphics().Encoder()
	if cfg.File == "" && !cfg.Source && enc == nil {
		return &cmdError{text.ErrGraphicsNotSupported}
	}
	// a spec is read before the query, so that a spec that cannot be read
	// does not run the query
	var specFile string
	var specSrc []byte
	if cfg.Spec != "" {
		if specFile, specSrc, err = charts.ReadSpec(h.charts, cfg.Spec); err != nil {
			return &cmdError{err}
		}
	}
	start := time.Now()
	// query
	ctx, done := h.messages(ctx, prefix)
	defer done()
	rows, err := h.DB().QueryContext(ctx, sqlstr, bind...)
	if err != nil {
		return err
	}
	defer rows.Close()
	// get cols
	cols, err := drivers.Columns(h.u, rows)
	if err != nil {
		return err
	}
	// process row(s)
	transposed := make([][]string, len(cols))
	// a chart reads each date and time in RFC 3339, unless the time setting
	// gives a layout
	clen, tfmt := len(cols), cmp.Or(env.Vars().PrintTimeFormat(), time.RFC3339Nano)
	for rows.Next() {
		row, err := h.scan(rows, clen, tfmt, nil, nil)
		if err != nil {
			return err
		}
		for i := range row {
			transposed[i] = append(transposed[i], row[i])
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	// display
	var spec []byte
	drawError := chartError
	if specSrc != nil {
		if spec, err = charts.FillSpec(specFile, specSrc, cfg, cols, transposed); err != nil {
			return &cmdError{err}
		}
		// an error of the renderer names the file of the spec
		drawError = func(err error) error {
			return chartError(fmt.Errorf("spec %s: %w", specFile, err))
		}
	} else {
		c, err := charts.Build(cfg, cols, transposed)
		if err != nil {
			return &cmdError{err}
		}
		if cfg.Source {
			spec = c.Spec
		} else if spec, err = c.Filled(); err != nil {
			return &cmdError{err}
		}
	}
	if cfg.Source && cfg.File == "" {
		if _, err := w.Write(spec); err != nil {
			return chartError(err)
		}
	} else if cfg.File != "" {
		res := spec
		if !cfg.Source {
			if res, err = charts.SVG(ctx, spec); err != nil {
				return drawError(err)
			}
		}
		if err := env.WriteFile(cfg.File, res, 0o644); err != nil {
			return chartError(err)
		}
		// the message comes after the file is written, so that it never
		// stands before an error
		h.Print(text.ChartWritten, cfg.File)
	} else {
		img, err := charts.Image(ctx, spec)
		if err != nil {
			return drawError(err)
		}
		// the chart is drawn over the background
		bg := image.NewRGBA(img.Bounds())
		draw.Draw(bg, bg.Bounds(), image.NewUniform(cfg.Background), image.Point{}, draw.Src)
		draw.Draw(bg, bg.Bounds(), img, img.Bounds().Min, draw.Over)
		if err := enc.Encode(stdout, bg); err != nil {
			return chartError(err)
		}
	}
	if h.timing {
		d := time.Since(start)
		s := text.TimingDesc
		v := []interface{}{float64(d.Microseconds()) / 1000}
		if d > 1*time.Second {
			s += " (%v)"
			v = append(v, d.Round(1*time.Millisecond))
		}
		// as psql does, the time goes to the terminal after the pager exits
		h.endPage()
		fmt.Fprintln(h.l, fmt.Sprintf(s, v...))
	}
	return nil
}

// chartError returns err as an error of \chart itself, with the name of the
// command before it.
func chartError(err error) error {
	return &cmdError{fmt.Errorf(`\chart: %w`, err)}
}

// doExecSingle executes a single query against the database based on its query type.
func (h *Handler) doExecSingle(ctx context.Context, w io.Writer, opt metacmd.Option, prefix, sqlstr string, qtyp bool, bind []interface{}) error {
	// exec or query
	f := h.doExec
	if qtyp {
		f = h.doQuery
	}
	// exec
	start := time.Now()
	if err := f(ctx, w, opt, prefix, sqlstr, bind); err != nil {
		return err
	}
	h.writeTiming(start)
	return nil
}

// writeTiming writes the time since start, when \timing is on.
func (h *Handler) writeTiming(start time.Time) {
	if !h.timing {
		return
	}
	d := time.Since(start)
	s := text.TimingDesc
	v := []interface{}{float64(d.Microseconds()) / 1000}
	if d > 1*time.Second {
		s += " (%v)"
		v = append(v, d.Round(1*time.Millisecond))
	}
	// as psql does, the time goes to the terminal after the pager exits
	h.endPage()
	fmt.Fprintln(h.l, fmt.Sprintf(s, v...))
}

// copyFromStdin runs sqlstr when the driver says that it reads its rows from
// the client, as COPY ... FROM STDIN does in PostgreSQL, and reports whether
// it did. The rows are the lines that follow the statement in the input, up
// to a line that holds only \., as psql reads them. In the text of -c, the
// rows are the lines of the standard input instead, up to a line that holds
// only \. or its end. They are never parsed as statements: when the copy
// fails, the rows that the driver did not read are read and dropped, unless
// they are typed at a terminal. On success it writes the command tag and the
// count, as doExec does.
func (h *Handler) copyFromStdin(ctx context.Context, w io.Writer, prefix, sqlstr string) (bool, error) {
	// a transaction of \begin runs on the connection of the session, which
	// the driver copies through
	conn := h.DB()
	if h.tx != nil && h.conn != nil {
		conn = h.conn
	}
	var data *feed.CopyData
	typed := h.iactive
	switch {
	case h.command && h.l.Interactive():
		// psql asks for the rows of a COPY in -c at a terminal, as it asks
		// for the rows of a COPY typed there
		data, typed = feed.NewCopyData(h.readCopyRow), true
	case h.command:
		data = feed.NewCopyData(func() (string, error) {
			return h.l.ReadLine("")
		})
	case h.iactive:
		data = h.src.CopyData(h.readCopyRow)
	default:
		data = h.src.CopyData(nil)
	}
	var rows io.Reader = data
	if typed {
		rows = &typedRows{data: data, w: h.l}
	}
	defer data.Close()
	start := time.Now()
	n, ok, err := drivers.CopyFromStdin(ctx, h.u, conn, sqlstr, rows)
	if !ok {
		return false, nil
	}
	if !typed {
		if derr := data.Drain(); err == nil {
			err = derr
		}
	}
	if err != nil {
		_ = env.Vars().Set("ROW_COUNT", "0")
		return true, err
	}
	if env.Setting("quiet") == "off" {
		fmt.Fprintln(w, prefix, n)
	}
	h.writeTiming(start)
	return true, env.Vars().Set("ROW_COUNT", strconv.FormatInt(n, 10))
}

// readCopyRow reads a row of a COPY ... FROM STDIN typed at a terminal, after
// the prompt of the setting prompt3. The row stays out of the history.
func (h *Handler) readCopyRow() (string, error) {
	return h.readUnrecorded(h.render(env.Setting("prompt3"), 3))
}

// readUnrecorded reads a line from the line editor that is not an entry, such
// as the answer to \prompt or a row of a copy. The line is always finished,
// and the history after the read is the history before it. With manual
// history, the line editor puts the line neither in the history nor in the
// history file. usql never gives manual history otherwise, so the read turns
// it off again. Do not write the history back with SaveHistory: it replaces
// the file, and takes away the lines that another usql appended to it.
func (h *Handler) readUnrecorded(prompt string) (string, error) {
	if err := h.l.Set(rline.WithManualHistory(true)); err != nil {
		return "", err
	}
	defer func() { _ = h.l.Set(rline.WithManualHistory(false)) }()
	h.reading = true
	defer func() { h.reading = false }()
	return h.l.ReadLine(prompt)
}

// typedRows reads the rows of a COPY ... FROM STDIN typed at a terminal. At
// the first Read it writes psql's words that ask for the rows, and reads
// every row up to the line \., so that the copy starts after the user typed
// them all. A copy that fails then fails after the last row, and no row that
// is typed after the error is read as a statement.
type typedRows struct {
	data *feed.CopyData
	w    io.Writer

	// r holds the rows once they are read, and err the error of the read.
	r   io.Reader
	err error
}

// Read satisfies the [io.Reader] interface.
func (t *typedRows) Read(p []byte) (int, error) {
	if t.r == nil && t.err == nil {
		if env.Setting("quiet") == "off" {
			fmt.Fprintln(t.w, text.CopyIntro)
		}
		var b []byte
		if b, t.err = io.ReadAll(t.data); t.err == nil {
			t.r = bytes.NewReader(b)
		}
	}
	if t.err != nil {
		return 0, t.err
	}
	return t.r.Read(p)
}

// doExecSet executes a SQL query, setting all returned columns as variables.
func (h *Handler) doExecSet(ctx context.Context, w io.Writer, opt metacmd.Option, prefix, sqlstr string, _ bool, bind []interface{}) (err error) {
	// ROW_COUNT is the number of rows, or 0 when the query fails, as psql
	// sets it
	var i int
	defer func() {
		if err != nil {
			i = 0
		}
		_ = env.Vars().Set("ROW_COUNT", strconv.Itoa(i))
	}()
	// query
	ctx, done := h.messages(ctx, prefix)
	defer done()
	rows, err := h.DB().QueryContext(ctx, sqlstr, bind...)
	if err != nil {
		return err
	}
	defer rows.Close()
	// get cols
	cols, err := drivers.Columns(h.u, rows)
	if err != nil {
		return err
	}
	// process row(s)
	var row []string
	tfmt, kinds, loc, err := h.scanTimes(rows)
	if err != nil {
		return err
	}
	clen := len(cols)
	for rows.Next() {
		if i == 0 {
			row, err = h.scan(rows, clen, tfmt, kinds, loc)
			if err != nil {
				return err
			}
		}
		i++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	switch {
	case i == 0:
		return &cmdError{text.ErrNoRowsGset}
	case i > 1:
		return &cmdError{text.ErrTooManyRows}
	}
	// set vars
	for i, c := range cols {
		n := opt.Params["prefix"] + c
		if err = env.ValidIdentifier(n); err != nil {
			return &cmdError{fmt.Errorf(text.CouldNotSetVariable, n)}
		}
		// a setting of usql, such as pager, is not a variable, and \gset
		// fails on it as psql fails on a variable it cannot set
		if err = env.Vars().Set(n, row[i]); err != nil {
			return &cmdError{err}
		}
	}
	return nil
}

// doExecExec executes a query and re-executes all columns of all rows as if they
// were their own queries.
func (h *Handler) doExecExec(ctx context.Context, w io.Writer, _ metacmd.Option, prefix, sqlstr string, qtyp bool, bind []interface{}) error {
	stmts, err := h.execStatements(ctx, prefix, sqlstr, bind)
	if err != nil {
		return err
	}
	res := metacmd.Option{
		Exec: metacmd.ExecOnly,
	}
	for _, stmt := range stmts {
		if err := h.Execute(ctx, w, res, stmt); err != nil {
			return err
		}
	}
	return nil
}

// execStatements runs the query of \gexec, and returns the value of each
// column of each row of each result set, in order. It reads every row and
// closes the rows before \gexec runs any statement, as psql does. The
// statements run on the same connection, and a driver such as go-mssqldb
// cannot start a query on it while the rows of another are still open.
func (h *Handler) execStatements(ctx context.Context, prefix, sqlstr string, bind []interface{}) ([]string, error) {
	ctx, done := h.messages(ctx, prefix)
	defer done()
	rows, err := h.DB().QueryContext(ctx, sqlstr, bind...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stmts []string
	for {
		s, err := h.execRows(rows)
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, s...)
		if !rows.NextResultSet() {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	return stmts, nil
}

// doQuery executes a query against the database, and writes its result. It
// sets ROW_COUNT to the number of rows of the last result set, or to 0 when the
// query fails, as psql does.
func (h *Handler) doQuery(ctx context.Context, w io.Writer, opt metacmd.Option, typ, sqlstr string, bind []interface{}) (err error) {
	// the messages of the server print after the rows are read and closed
	ctx, done := h.messages(ctx, typ)
	defer done()
	// run query
	sqlRows, err := h.DB().QueryContext(ctx, sqlstr, bind...)
	if err != nil {
		_ = env.Vars().Set("ROW_COUNT", "0")
		return err
	}
	rows := &countedRows{Rows: sqlRows, dialect: dbmeta.Dialect(h.u.Dialect)}
	defer rows.Close()
	defer func() {
		n := rows.n
		if err != nil {
			n = 0
		}
		_ = env.Vars().Set("ROW_COUNT", strconv.FormatInt(n, 10))
	}()
	params := env.Vars().Print()
	for k, v := range opt.Params {
		params[k] = v
	}
	// the rows write each date and time in the form of psql for its type,
	// unless the time setting gives a layout. tblfmt writes a value that the
	// rows leave as a time in RFC 3339.
	rows.layout = env.TimeLayout(params["time"])
	params["time"] = cmp.Or(rows.layout, time.RFC3339Nano)
	// the rows move each instant to the time zone, and tblfmt moves no value,
	// so that a date stays on its day
	if rows.loc, err = h.timeZone(params["timezone"]); err != nil {
		return err
	}
	delete(params, "timezone")
	var pipe io.WriteCloser
	var cmd env.Waiter
	if pipeName := params["pipe"]; pipeName != "" || h.out != nil {
		if params["expanded"] == "auto" && params["columns"] == "" {
			// don't rely on terminal size when piping output to a file or cmd
			params["expanded"] = "off"
		}
		if pipeName != "" {
			if pipeName[0] == '|' {
				pipe, cmd, err = env.Pipe(h.l, h.l.Stderr(), pipeName[1:])
			} else {
				pipe, err = env.Create(pipeName)
			}
			if err != nil {
				return err
			}
			w = pipe
		}
	}
	// set up column type config
	var extra []tblfmt.Option
	// a date or a time scans into a *any, where the rows can write its text
	switch f := drivers.ColumnTypes(h.u); {
	case f != nil:
		extra = append(extra, tblfmt.WithColumnTypesFunc(timeDest(rows.dialect, f)))
	case drivers.UseColumnTypes(h.u):
		// Not tblfmt.WithUseColumnTypes, which scans straight into the type
		// the driver names and so fails on a NULL in a column the driver
		// described as not nullable. See drivers.NullSafeColumnType.
		extra = append(extra, tblfmt.WithColumnTypesFunc(timeDest(rows.dialect, drivers.NullSafeColumnType)))
	}
	resultSet := tblfmt.ResultSet(rows)
	// wrap query with crosstab
	if opt.Exec == metacmd.ExecCrosstab {
		var err error
		if resultSet, err = tblfmt.NewCrosstabView(rows, append(extra, tblfmt.WithParams(opt.Crosstab...))...); err != nil {
			return err
		}
		extra = nil
	}
	if drivers.LowerColumnNames(h.u) {
		params["lower_column_names"] = "true"
	}
	// a sqlserver EXEC can return a result set with no columns and nothing
	// after it, and so do CALL and EXPLAIN PLAN of Oracle. Report each as an
	// exec rather than as an empty result set
	if noColumnsTag(h.u.SchemeName, typ) && opt.Exec != metacmd.ExecCrosstab {
		cols, err := rows.Columns()
		if err != nil {
			return err
		}
		if len(cols) == 0 && !rows.NextResultSet() {
			if err := cmp.Or(rows.Err(), rows.Close()); err != nil {
				return err
			}
			done()
			fmt.Fprintln(w, typ)
			return nil
		}
	}
	// align each column by its type, as the model of the dialect records it
	extra = append(extra, tblfmt.WithColumnAlign(columnAlign(dbmeta.Dialect(h.u.Dialect))))
	// show the rows in groups, so that a large result does not have to fit
	// in memory, as psql's FETCH_COUNT does
	if n, _ := strconv.Atoi(env.Setting("fetch_count")); n > 0 {
		extra = append(extra, tblfmt.WithCount(n))
	}
	// print a binary value as psql prints a bytea, on every database
	extra = append(extra, tblfmt.WithBytesFormat(dbmeta.Dialect(h.u.Dialect).FormatBinary))
	// encode and handle error conditions
	if indent := env.JSONIndent(params); indent != "" {
		extra = append(extra, tblfmt.WithIndent(indent))
	}
	switch err = tblfmt.EncodeAll(w, resultSet, params, extra...); {
	case err != nil && cmd != nil && errors.Is(err, syscall.EPIPE):
		// the command of \g |command quit before it read all the output, as
		// head does
		err = nil
	case err == nil && env.BlankLineAfter(params):
		fmt.Fprintln(w)
	}
	if pipe != nil {
		pipe.Close()
		if cmd != nil {
			cmd.Wait()
		}
	}
	return err
}

// timeZone returns the zone that an instant prints in. It is the zone of tz,
// the value of the timezone setting, or the zone of the session when tz is
// empty, as the driver reads it after each statement. psql prints in the zone
// of the session, which SET TIME ZONE changes. It returns nil when the driver
// cannot read the zone of the session, and an instant then keeps the zone
// that the driver gives it.
func (h *Handler) timeZone(tz string) (*time.Location, error) {
	if tz != "" {
		return time.LoadLocation(tz)
	}
	return drivers.SessionZone(h.u, h.conn), nil
}

// countedRows counts the rows that are read from the last result set, for
// ROW_COUNT. It keeps the ColumnTypes method of sql.Rows, which tblfmt uses.
//
// It also prepares each date and time that it scans. When layout is empty, it
// puts the text of a value in its place, in the form of psql for the kind of
// its column. When loc is set, it moves each instant to loc first, as the
// timezone setting or the zone of the session asks.
type countedRows struct {
	*sql.Rows
	n int64
	// dialect gives the kind of the type of each column.
	dialect dbmeta.Dialect
	// layout is the layout of the time setting, or empty.
	layout string
	// loc is the zone that each instant moves to, or nil. See timeZone.
	loc *time.Location
	// cols holds how each column of the result set prints a date or a time.
	// It is read with the first row of the result set.
	cols []timeColumn
}

// Scan satisfies the tblfmt.ResultSet interface.
func (r *countedRows) Scan(dest ...any) error {
	if err := r.Rows.Scan(dest...); err != nil || (r.layout != "" && r.loc == nil) {
		return err
	}
	if r.cols == nil {
		cols, err := r.Rows.ColumnTypes()
		if err != nil {
			return err
		}
		r.cols = timeColumns(r.dialect, cols)
	}
	for i, d := range dest {
		if i >= len(r.cols) {
			break
		}
		col := r.cols[i]
		switch v := d.(type) {
		case *any:
			if t, ok := (*v).(time.Time); ok {
				*v = r.time(col, t)
			}
		case *time.Time:
			if col.moves && r.loc != nil {
				*v = v.In(r.loc)
			}
		case *sql.NullTime:
			if col.moves && r.loc != nil {
				v.Time = v.Time.In(r.loc)
			}
		}
	}
	return nil
}

// time returns t, moved to loc when col moves. When the time
// setting is not set and dbmeta gives col a kind, it returns the text of t
// in the form of psql for the kind.
func (r *countedRows) time(col timeColumn, t time.Time) any {
	if col.moves && r.loc != nil {
		t = t.In(r.loc)
	}
	if r.layout == "" && col.kind != 0 {
		return formatTime(col.kind, t)
	}
	return t
}

// Next satisfies the tblfmt.ResultSet interface.
func (r *countedRows) Next() bool {
	ok := r.Rows.Next()
	if ok {
		r.n++
	}
	return ok
}

// NextResultSet satisfies the tblfmt.ResultSet interface.
func (r *countedRows) NextResultSet() bool {
	ok := r.Rows.NextResultSet()
	if ok {
		r.n, r.cols = 0, nil
	}
	return ok
}

// execRows reads the rows of one result set of \gexec, and returns the value
// of each column of each row, in order.
func (h *Handler) execRows(rows *sql.Rows) ([]string, error) {
	cols, err := drivers.Columns(h.u, rows)
	if err != nil {
		return nil, err
	}
	tfmt, kinds, loc, err := h.scanTimes(rows)
	if err != nil {
		return nil, err
	}
	clen := len(cols)
	var stmts []string
	for rows.Next() {
		if clen != 0 {
			row, err := h.scan(rows, clen, tfmt, kinds, loc)
			if err != nil {
				return nil, err
			}
			stmts = append(stmts, row...)
		}
	}
	return stmts, rows.Err()
}

// scanTimes returns how h.scan writes a date or a time of rows. When the time
// setting gives a layout, it returns the layout. Otherwise it returns RFC 3339,
// the kind of each column and the zone of an instant, so that a value prints
// as the table prints it, in the form of psql for its kind, as \gset and
// \gexec in psql give it.
func (h *Handler) scanTimes(rows *sql.Rows) (string, []dbmeta.TimeKind, *time.Location, error) {
	if tfmt := env.Vars().PrintTimeFormat(); tfmt != "" {
		return tfmt, nil, nil, nil
	}
	loc, err := h.timeZone(env.Vars().Print()["timezone"])
	if err != nil {
		return "", nil, nil, err
	}
	kinds, err := timeKinds(dbmeta.Dialect(h.u.Dialect), rows)
	return time.RFC3339Nano, kinds, loc, err
}

// scan scans a row. A time prints in the form of psql for its kind in kinds,
// and a time of a column with no kind prints with the layout tfmt. A
// timestamp with a time zone moves to loc first, when loc is not nil.
func (h *Handler) scan(rows *sql.Rows, clen int, tfmt string, kinds []dbmeta.TimeKind, loc *time.Location) ([]string, error) {
	// scan to []interface{}
	r := make([]interface{}, clen)
	for i := range r {
		r[i] = new(interface{})
	}
	if err := rows.Scan(r...); err != nil {
		return nil, err
	}
	// get conversion funcs
	cb := drivers.ConvertBytes(h.u)
	row := make([]string, clen)
	for n, z := range r {
		j := z.(*interface{})
		switch x := (*j).(type) {
		case []byte:
			if x != nil {
				var err error
				if row[n], err = cb(x, tfmt); err != nil {
					return nil, err
				}
			}
		case string:
			row[n] = x
		case time.Time:
			if n < len(kinds) && kinds[n] != 0 {
				if kinds[n] == dbmeta.TimeStampZone && loc != nil {
					x = x.In(loc)
				}
				row[n] = formatTime(kinds[n], x)
			} else {
				row[n] = x.Format(tfmt)
			}
		case fmt.Stringer:
			row[n] = x.String()
		case map[string]interface{}:
			if x != nil {
				var err error
				if row[n], err = jsonString(x); err != nil {
					return nil, err
				}
			}
		case []interface{}:
			if x != nil {
				var err error
				if row[n], err = jsonString(x); err != nil {
					return nil, err
				}
			}
		default:
			if x != nil {
				row[n] = fmt.Sprintf("%v", x)
			}
		}
	}
	return row, nil
}

// noColumnsTag reports whether usql prints the tag typ alone when a statement
// that can return rows returns no column.
func noColumnsTag(scheme, typ string) bool {
	switch {
	case strings.HasPrefix(typ, "EXEC"):
		return scheme == "sqlserver"
	case scheme == "oracle":
		return typ == "CALL" || strings.HasPrefix(typ, "EXPLAIN")
	}
	return false
}

// messages returns the context to run a statement with, and a function that
// prints the messages that the server sent beside the result of the statement,
// such as the text of PRINT in SQL Server. typ is the command tag of the
// statement. A second call of the function does nothing.
func (h *Handler) messages(ctx context.Context, typ string) (context.Context, func()) {
	conn := h.DB()
	if conn == nil {
		return ctx, func() {}
	}
	ctx, read := drivers.Messages(ctx, h.u, conn, typ)
	return ctx, sync.OnceFunc(func() {
		for _, msg := range read() {
			fmt.Fprintln(h.l.Stderr(), msg)
		}
	})
}

// doExec does a database exec.
func (h *Handler) doExec(ctx context.Context, w io.Writer, _ metacmd.Option, typ, sqlstr string, bind []interface{}) error {
	// a message prints before the tag, as a notice of PostgreSQL does
	ctx, done := h.messages(ctx, typ)
	res, err := h.DB().ExecContext(ctx, sqlstr, bind...)
	done()
	if err != nil {
		_ = env.Vars().Set("ROW_COUNT", "0")
		return err
	}
	// get affected
	count, err := drivers.RowsAffected(h.u, res)
	if err != nil {
		_ = env.Vars().Set("ROW_COUNT", "0")
		return err
	}
	// only a statement that changes rows has a count. SQLite gives the count
	// of the last INSERT, UPDATE or DELETE after any other statement, such as
	// 3 after CREATE INDEX.
	if !countTags[typ] {
		count = 0
	}
	// print name
	if env.Setting("quiet") == "off" {
		fmt.Fprint(w, typ)
		// print count
		if count > 0 {
			fmt.Fprint(w, " ", count)
		}
		fmt.Fprintln(w)
	}
	return env.Vars().Set("ROW_COUNT", strconv.FormatInt(count, 10))
}

// countTags are the command tags of the statements that change rows, which
// usql prints with the number of rows, as psql prints INSERT 0 1 and UPDATE 3.
// Each other statement, such as CREATE INDEX or BEGIN, prints its tag alone.
var countTags = map[string]bool{
	"COPY":        true,
	"DELETE":      true,
	"INSERT":      true,
	"LOAD":        true,
	"MERGE":       true,
	"REPLACE":     true,
	"SELECT INTO": true,
	"UPDATE":      true,
	"UPSERT":      true,
}

// Begin begins a transaction.
func (h *Handler) Begin(txOpts *sql.TxOptions) error {
	return h.BeginTx(context.Background(), txOpts)
}

// BeginTx begins a transaction in a context.
func (h *Handler) BeginTx(ctx context.Context, txOpts *sql.TxOptions) error {
	if h.db == nil {
		return text.ErrNotConnected
	}
	if h.tx != nil {
		return text.ErrPreviousTransactionExists
	}
	// a driver that ignores ReadOnly would begin a transaction that writes
	if txOpts != nil && txOpts.ReadOnly && drivers.IgnoresReadOnly(h.u) {
		return drivers.WrapErr(h.u.SchemeName, text.ErrReadOnlyNotSupported)
	}
	// the transaction runs on the connection of the session
	db, ok := h.DB().(interface {
		BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
	})
	if !ok {
		return text.ErrNotConnected
	}
	var err error
	h.tx, err = db.BeginTx(ctx, txOpts)
	if err != nil {
		h.lost(err)
		return drivers.WrapErr(h.u.SchemeName, err)
	}
	return nil
}

// Commit commits a transaction.
func (h *Handler) Commit() error {
	if h.db == nil {
		return text.ErrNotConnected
	}
	if h.tx == nil {
		return text.ErrNoPreviousTransactionExists
	}
	tx := h.tx
	h.tx = nil
	if err := tx.Commit(); err != nil {
		return drivers.WrapErr(h.u.SchemeName, err)
	}
	return nil
}

// Rollback rollbacks a transaction.
func (h *Handler) Rollback() error {
	if h.db == nil {
		return text.ErrNotConnected
	}
	if h.tx == nil {
		return text.ErrNoPreviousTransactionExists
	}
	tx := h.tx
	h.tx = nil
	if err := tx.Rollback(); err != nil {
		return drivers.WrapErr(h.u.SchemeName, err)
	}
	return nil
}

// If starts a conditional block, as \if does. It calls eval for the value of
// the expression only when the block starts in a branch that runs.
func (h *Handler) If(eval func() (bool, error)) error {
	return h.cond.begin(eval)
}

// ElseIf starts the next branch of the conditional block, as \elif does. It
// calls eval only when no branch of the block ran yet.
func (h *Handler) ElseIf(eval func() (bool, error)) error {
	return h.cond.elif(eval)
}

// Else starts the last branch of the conditional block, as \else does.
func (h *Handler) Else() error {
	return h.cond.els()
}

// EndIf ends the conditional block, as \endif does.
func (h *Handler) EndIf() error {
	return h.cond.end()
}

// IncludeReader includes the content of rdr, as \i does. A handler of its
// own reads rdr, on the same connection, and the connection it ends with is
// kept, so that a \c in the file applies after it. \timing and the output of
// \o are kept the same way, so that a \timing or a \o in init.sql or in a
// file of \i applies after it.
//
// As in psql, IncludeReader does not fail when an entry of the file fails. It
// returns the *Error of the entry that on_error_stop stopped the file at, or
// an error that stopped the file before its end, such as an error of
// reading.
//
// rdr is decoded from the encoding setting, or from the byte order mark at
// its start (see feed.Decode).
func (h *Handler) IncludeReader(rdr io.Reader, path string) error {
	rdr, err := feed.Decode(rdr, env.Setting("encoding"))
	if err != nil {
		return err
	}
	p, err := New(h.l, feed.NewLines(rdr), h.user, filepath.Dir(path), h.charts, h.nopw)
	if err != nil {
		return err
	}
	p.db, p.conn, p.tx, p.u, p.meta, p.quoting = h.db, h.conn, h.tx, h.u, h.meta, h.quoting
	p.fwd, p.fwdURL, p.fwdDSN = h.fwd, h.fwdURL, h.fwdDSN
	// h reads the answers to \prompt in the file
	p.outer = h
	p.restrictKey, p.timing = h.restrictKey, h.timing
	// the file writes to the output of \o, and a \o in the file stays after
	// it, as in psql
	p.out, p.include = h.out, true
	if err := p.src.SetLanguage(drivers.Language(p.u)); err != nil {
		return err
	}
	err = p.Run()
	if errors.Is(err, feed.ErrInvalidUTF8) {
		err = fmt.Errorf("%s: %w", path, err)
	}
	h.db, h.conn, h.tx, h.u, h.meta, h.quoting = p.db, p.conn, p.tx, p.u, p.meta, p.quoting
	h.fwd, h.fwdURL, h.fwdDSN = p.fwd, p.fwdURL, p.fwdDSN
	h.restrictKey, h.timing = p.restrictKey, p.timing
	h.out = p.out
	if lerr := h.setLanguage(); err == nil {
		err = lerr
	}
	return err
}

// Include includes the specified path.
func (h *Handler) Include(path string, relative bool) error {
	if relative && !filepath.IsAbs(path) {
		path = filepath.Join(h.wd, path)
	}
	// fmt.Fprintf(os.Stderr, "include: %s relative: %t\n", path, relative)
	// open
	path, f, err := env.OpenFile(h.user, path)
	if err != nil {
		return err
	}
	defer f.Close()
	return h.IncludeReader(f, path)
}

// Formatter returns the formatter of the describe commands, such as \d, with
// the options of the session, such as echo_hidden, applied. It writes to the
// output of the session, so \o redirects it, as it does in psql.
func (h *Handler) Formatter(ctx context.Context) (*describe.Formatter, error) {
	m, err := h.metadata(ctx)
	if err != nil {
		return nil, err
	}
	opts := append(formatterOpts(), describe.WithHighlight(h.Highlight))
	return describe.NewFormatter(m, h.DB(), h.GetOutput(), h.u.SchemeName, opts...), nil
}

// Highlight returns s in the colors of syntax highlighting, as the escape
// sequences of a terminal, when the input is highlighted and the output goes
// to the terminal. Otherwise, such as with \o or when the output is not a
// terminal, it returns s as it is.
func (h *Handler) Highlight(s string) string {
	if h.hl == nil || h.out != nil {
		return s
	}
	if width, _ := h.l.Size(); width <= 0 {
		return s
	}
	return h.hl.Text(s, h.l.Palette())
}

// metadata returns dbmeta's model of the database. It is read once for each
// connection.
func (h *Handler) metadata(ctx context.Context) (*dbmeta.Meta, error) {
	if h.db == nil {
		return nil, text.ErrNotConnected
	}
	if h.meta == nil {
		m, err := drivers.Meta(ctx, h.u, h.DB())
		if err != nil {
			return nil, err
		}
		h.meta = m
	}
	return h.meta, nil
}

// GetOutput gets the output writer.
func (h *Handler) GetOutput() io.Writer {
	if h.out == nil {
		return h.Stdout()
	}
	return h.out
}

// Stdout returns where the entry that runs now writes its output. When the
// output is taller or wider than the terminal, it goes to the pager, as \pset
// pager and \pset pager_min_lines say.
func (h *Handler) Stdout() io.Writer {
	if h.page == nil {
		h.page = pager.New(h.l, h.pagerConfig())
	}
	return h.page
}

// endPage writes the output of the entry that ran to the terminal, or waits for
// its pager to exit.
func (h *Handler) endPage() {
	if h.page == nil {
		return
	}
	page := h.page
	h.page = nil
	if err := page.Close(); err != nil {
		fmt.Fprintln(h.l.Stderr(), "error:", err)
	}
}

// pagerConfig returns the configuration of the pager from the settings. The
// pager runs only when the line editor writes to a terminal, which has a size.
func (h *Handler) pagerConfig() pager.Config {
	params := env.Vars().Print()
	mode, command := params["pager"], env.Setting("pager")
	width, height := h.l.Size()
	if mode == "off" || command == "" || width <= 0 || height <= 0 {
		return pager.Config{}
	}
	if c, _ := strconv.Atoi(params["columns"]); c > 0 {
		width = c
	}
	minLines, _ := strconv.Atoi(params["pager_min_lines"])
	if shell, _ := env.Getshell(); shell == "" {
		return pager.Config{}
	}
	return pager.Config{
		Command:  command,
		Always:   mode == "always",
		Width:    width,
		Height:   height,
		MinLines: minLines,
		Terminal: h.lendTerminal,
	}
}

// lendTerminal calls fn with the terminal, for as long as a program such as
// the pager uses it. A terminal of the caller of usql is not a file, and a
// program gets the standard output and the standard error of usql there, as
// the shell of \! does.
func (h *Handler) lendTerminal(fn func(stdout, stderr io.Writer) error) error {
	err := h.l.Release(func(tty *os.File) error {
		return fn(tty, tty)
	})
	if errors.Is(err, rline.ErrNotAFile) {
		return fn(env.Stdio())
	}
	return err
}

// SetOutput sets the output writer.
func (h *Handler) SetOutput(o io.WriteCloser) {
	if h.out != nil {
		h.out.Close()
	}
	h.out = o
}

// FS is the filesystem interface.
type FS interface{}

// cmdError is an error of a meta command itself, not of the database, such as
// an argument of \chart that is not valid. Execute does not put the name of
// the driver before it.
type cmdError struct {
	err error
}

// Error satisfies the [error] interface.
func (e *cmdError) Error() string {
	return e.err.Error()
}

// Unwrap returns the original error.
func (e *cmdError) Unwrap() error {
	return e.err
}

// Error wraps handler errors.
type Error struct {
	Buf string
	Err error
}

// WrapErr wraps an [error] using the specified driver when err is not nil.
func WrapErr(buf string, err error) error {
	if err == nil {
		return nil
	}
	// avoid double wrapping error
	if _, ok := err.(*Error); ok {
		return err
	}
	return &Error{buf, err}
}

// Error satisfies the [error] interface, returning the original error message.
func (e *Error) Error() string {
	return e.Err.Error()
}

// Unwrap returns the original error.
func (e *Error) Unwrap() error {
	return e.Err
}

// formatterOpts returns the options of the describe commands that
// echo_hidden sets.
func formatterOpts() []describe.Option {
	var opts []describe.Option
	if env.Setting("echo_hidden") == "on" || env.Setting("echo_hidden") == "noexec" {
		if env.Setting("echo_hidden") == "noexec" {
			opts = append(opts, describe.WithDryRun(true))
		}
		opts = append(
			opts,
			describe.WithLogger(log.New(os.Stdout, "DEBUG: ", log.LstdFlags)),
			describe.WithTimeout(30*time.Second),
		)
	}
	return opts
}

// grab returns the i'th rune from r when i < end, otherwise 0.
func grab(r []rune, i, end int) rune {
	if i < end {
		return r[i]
	}
	return 0
}

// keywords returns the keywords that the grammar of the database accepts
// after stmt, for the completer. Before a connection, the grammar is the one
// of PostgreSQL, as in psql.
func (h *Handler) keywords(stmt string) []string {
	var dialect string
	if h.u != nil {
		dialect = h.u.Dialect
	}
	words, _ := highlight.Keywords(context.Background(), dialect, []byte(stmt))
	return words
}

// columnAlign returns the alignment of a column of d, from its type. It
// returns false when the model of d records no alignment for the type, and the
// encoder then aligns the column by its values.
func columnAlign(d dbmeta.Dialect) func(*sql.ColumnType) (tblfmt.Align, bool) {
	return func(col *sql.ColumnType) (tblfmt.Align, bool) {
		switch align, ok := d.ColumnAlign(col); {
		case !ok:
			return 0, false
		case align == dbmeta.AlignRight:
			return tblfmt.AlignRight, true
		}
		return tblfmt.AlignLeft, true
	}
}

// jsonString returns v as JSON, for a map or a slice that a driver gives as
// the value of a column.
func jsonString(v any) (string, error) {
	buf, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(buf), nil
}
