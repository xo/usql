package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/memfs"
	"github.com/mattn/go-isatty"
	"github.com/xo/dburl/passfile"
	"github.com/xo/rline"
	"github.com/xo/rline/config"
	"github.com/xo/usql/dump"
	"github.com/xo/usql/env"
	"github.com/xo/usql/feed"
	"github.com/xo/usql/handler"
	"github.com/xo/usql/metacmd"
	"github.com/xo/usql/text"
)

// run runs usql with the command line args, and takes the rest from cfg.
func run(ctx context.Context, cfg Config, args *arguments) error {
	// get user
	u, err := currentUser()
	if err != nil {
		return err
	}
	// get working directory
	wd := cfg.Dir
	if wd == "" {
		if wd, err = env.Getwd(); err != nil {
			return err
		}
	}

	// determine if interactive
	interactive := cfg.Terminal != nil || isTerminal(cfg.Stdout, false) && isTerminal(cfg.Stdin, false)
	forceNonInteractive := len(args.CommandOrFiles) != 0 || args.Dump
	if args.Dump {
		switch {
		case len(args.CommandOrFiles) != 0:
			return text.ErrDumpWithCommands
		case args.SingleTransaction:
			return text.ErrDumpWithSingleTransaction
		}
	} else if args.DumpOptionSet {
		return text.ErrDumpOptionWithoutDump
	}

	// at the first start at a terminal, make the configuration directory,
	// with a config.yaml and an init.sql to fill in. A directory that exists
	// stays as it is.
	if interactive && !forceNonInteractive && hasFiles() {
		if dir, err := env.CreateConfigDir(); err != nil {
			fmt.Fprintf(cfg.Stderr, text.ConfigDirNotCreated+"\n", dir, err)
		}
	}
	// the settings apply from the first source to the last, so that the
	// last wins: the defaults, the configuration file, the variables of
	// usql's environment, then the command line
	configFile, err := applyConfig(args.ConfigFile, !forceNonInteractive && interactive, cfg.Stderr)
	if err != nil {
		return err
	}
	for _, opt := range args.Options {
		if err := env.Vars().SetOption(opt); err != nil {
			return fmt.Errorf("%s: %w", opt, err)
		}
	}
	if args.Charts, err = chartsFS(configFile, cfg.Stderr); err != nil {
		return err
	}
	// at a terminal, ask once which graphics it draws, before the line
	// editor reads it. The keys typed during the query go to the line editor.
	// The query reaches the terminal of the process, so a Terminal of the
	// caller is not asked.
	var pending []byte
	if interactive && !forceNonInteractive && cfg.Terminal == nil {
		if pending, err = env.DetectTerminal(ctx); err != nil {
			fmt.Fprintln(cfg.Stderr, "error: finding out the terminal graphics:", err)
		}
	}
	// the sections history and editor give options of rline, which come
	// after usql's own, so that they win
	line := lineOptions(u, interactive && !forceNonInteractive, cfg.Stderr)
	// create the line editor, which asks the handler whether an entry needs
	// more input
	var h *handler.Handler
	opts := []rline.Option{
		rline.WithContinue(func(text string) bool {
			return h != nil && h.Continue(text)
		}),
		// each row after a line end has its own prompt2, so that %R and %l
		// show the state and the number of that row
		rline.WithRowPrompt(func(before string) string {
			if h == nil {
				return ""
			}
			return h.RowPrompt(before)
		}),
		// a hint runs the completer as keys are typed, and the completer can
		// query the database
		rline.WithHints(false),
		// the prompt text is the whole prompt, so the editor adds no marker
		rline.WithPrompt("", ""),
		// no escape codes reach a pipe or a file
		rline.WithColor(interactive),
		// Tab opens a numbered menu of the completions
		rline.WithCompletionMenu(true),
		// the user's inputrc applies, and its $if tests the name of usql
		rline.WithUserInputrc(true),
		rline.WithAppName(text.CommandName),
	}
	// a Terminal of the caller takes the place of standard input and
	// output. Input from a pipe or a file is decoded as a script given with
	// -f is.
	switch {
	case cfg.Terminal != nil:
		opts = append(opts, rline.WithTerminal(cfg.Terminal))
	case isTerminal(cfg.Stdin, true):
		opts = append(opts, rline.WithStdin(cfg.Stdin), rline.WithStdout(cfg.Stdout))
	default:
		opts = append(opts, rline.WithStdin(&decodedStdin{in: cfg.Stdin}), rline.WithStdout(cfg.Stdout))
	}
	opts = append(opts, rline.WithStderr(cfg.Stderr))
	l, err := rline.New(append(opts, line...)...)
	if err != nil {
		return err
	}
	defer l.Close()
	// a line of editor.bindings that rline cannot read is a warning, as
	// readline writes one for a line of an inputrc file
	if interactive && !forceNonInteractive {
		for _, n := range l.Notices() {
			if s, ok := strings.CutPrefix(n, rlineLinesName); ok {
				fmt.Fprintln(cfg.Stderr, "warning: "+config.FileName+": editor.bindings"+s)
			}
		}
	}
	// a change of history or editor in the session reaches the line editor
	env.Vars().SetLineHook(func(name string, c config.Config) error {
		return applyLine(l, u, interactive && !forceNonInteractive, name, c, cfg.Stderr)
	})
	defer env.Vars().SetLineHook(nil)
	if len(pending) != 0 {
		l.PushInput(pending)
	}
	// with -c or -f the commands and files are the input, and the terminal
	// is not read
	var r feed.LineReader = l
	if forceNonInteractive {
		r = feed.NewLines(strings.NewReader(""))
	}
	if h, err = handler.New(l, r, u, wd, args.Charts, args.NoPassword); err != nil {
		return err
	}
	// closing the connection at exit stops the forward that dbfwd runs for
	// it. An open transaction is rolled back, as the server does when psql
	// exits.
	defer func() {
		if h.Close() == text.ErrPreviousTransactionExists {
			_ = h.Rollback()
			_ = h.Close()
		}
	}()
	// -o sends the results to a file, as \o does
	if args.Out != "" && !args.Dump {
		f, err := env.Create(args.Out)
		if err != nil {
			return err
		}
		h.SetOutput(f)
	}
	// -W asks for the password, unless the password command gives one
	dsn := args.DSN
	if args.ForcePassword {
		if dsn, err = h.ForcePassword(ctx, dsn); err != nil {
			return err
		}
	}
	// open dsn
	if err = h.Open(ctx, dsn); err != nil {
		return err
	}
	// start transaction
	if args.SingleTransaction {
		if h.Interactive() {
			return text.ErrSingleTransactionCannotBeUsedWithInteractiveMode
		}
		if err = h.BeginTx(ctx, nil); err != nil {
			return err
		}
	}
	// a dump runs no script, as pg_dump reads no psqlrc
	if args.Dump {
		return dumpTo(ctx, h, args.Out, args.DumpOptions, cfg.Stdout)
	}
	// init.sql. Where usql reaches no files, there is no init.sql to read.
	if !args.NoInit && hasFiles() {
		if name := env.InitFile(u); name != "" {
			// a statement of init.sql that fails writes its error where it
			// runs, and usql goes on. The file fails only when on_error_stop
			// stops it, or when it cannot be read.
			switch err = h.Include(name, false); {
			case err == nil, errors.Is(err, text.ErrNoSuchFileOrDirectory):
			default:
				return err
			}
		}
	}
	// setup runner. Input from a pipe stops only when on_error_stop stops
	// it, and then usql exits as it does for a file of -f.
	f := func() error {
		return stopped(h.Run())
	}
	if len(args.CommandOrFiles) != 0 {
		f = runCommandOrFiles(h, args.CommandOrFiles, cfg.Stdin)
	}
	// run. With -1, a statement that fails without on_error_stop does not
	// stop the commit, as psql sends COMMIT after the last -c or -f in any
	// case. The status of usql is still that of the last -c or -f.
	err = f()
	switch {
	case !args.SingleTransaction:
		return err
	case err != nil && env.Setting("on_error_stop") == "on":
		return err
	}
	if cerr := h.Commit(); cerr != nil {
		return cerr
	}
	return err
}

// decodedStdin is the standard input in as UTF-8. It is decoded on its first
// read, so that the encoding setting of the command line or of init.sql
// applies.
type decodedStdin struct {
	in io.Reader
	r  io.Reader
}

// Read satisfies io.Reader.
func (s *decodedStdin) Read(p []byte) (int, error) {
	if s.r == nil {
		r, err := feed.Decode(s.in, env.Setting("encoding"))
		if err != nil {
			return 0, err
		}
		s.r = r
	}
	return s.r.Read(p)
}

// arguments are the command line arguments.
type arguments struct {
	DSN               string
	CommandOrFiles    []commandOrFile
	Out               string
	ForcePassword     bool
	NoPassword        bool
	NoInit            bool
	SingleTransaction bool
	// Options are the settings of the command line, as SECTION.NAME=VALUE,
	// in the order that they were given.
	Options []string
	// ConfigFile is the configuration file that --config or USQL_CONFIG
	// names.
	ConfigFile string
	Charts     billy.Filesystem
	// Dump writes the database as a script, with the options of DumpOptions.
	// DumpOptionSet is set when the command line gives an option of a dump.
	Dump          bool
	DumpOptions   dump.Options
	DumpOptionSet bool
}

// dumpTo writes the dump of the database to the file name, or to the standard
// output stdout when name is empty or -. A file is written whole or not at
// all (see [dump.WriteFile]).
func dumpTo(ctx context.Context, h *handler.Handler, name string, opts dump.Options, stdout io.Writer) error {
	write := func(out io.Writer) error {
		w := bufio.NewWriter(out)
		if err := h.Dump(ctx, w, opts); err != nil {
			_ = w.Flush()
			return err
		}
		return w.Flush()
	}
	if name == "" || name == "-" {
		return write(stdout)
	}
	return dump.WriteFile(name, write)
}

// commandOrFile is a special type to deal with interspersed -c, -f,
// command-line options, to ensure proper order execution.
type commandOrFile struct {
	Command bool
	Value   string
}

// applyConfig applies the configuration file, then the variables of usql's
// environment, such as USQL_PAGER, over the defaults. It reads the file that
// name names, or else config.yaml or config.yml in the configuration
// directory. The errors of the file and of the variables are written out, and
// do not stop usql, but a file that name names must exist. It returns the
// file that it read.
//
// The terminal graphics are off unless the output is a terminal, so that no
// control characters reach a pipe or a file. Only the command line turns them
// on there. The errors go to stderr.
func applyConfig(name string, interactive bool, stderr io.Writer) (string, error) {
	// at a terminal, the terminal graphics are found out, unless
	// TERM_GRAPHICS names them
	if interactive {
		s, _ := env.Getenv("TERM_GRAPHICS")
		if err := env.Vars().SetSetting("term_graphics", s); err != nil {
			fmt.Fprintln(stderr, "error: TERM_GRAPHICS:", err)
		}
	}
	if name == "" {
		name = defaultConfigFile()
	} else if _, err := env.Stat(name); err != nil {
		return "", err
	}
	if name != "" {
		for _, err := range env.Vars().LoadConfig(name, metacmd.Has) {
			fmt.Fprintln(stderr, "error:", err)
		}
	}
	if err := env.Vars().ApplyEnviron(); err != nil {
		fmt.Fprintln(stderr, "error:", err)
	}
	if s, ok := env.Getenv(text.CommandUpper() + "_TERM_GRAPHICS"); ok && interactive {
		if err := env.Vars().SetSetting("term_graphics", s); err != nil {
			fmt.Fprintf(stderr, "error: %s_TERM_GRAPHICS: %v\n", text.CommandUpper(), err)
		}
	}
	if !interactive {
		_ = env.Vars().SetSetting("term_graphics", "none")
	}
	return name, nil
}

// lineOptions returns the options of rline that the sections history and
// editor give, and writes their warnings to stderr.
func lineOptions(u *user.User, interactive bool, stderr io.Writer) []rline.Option {
	c, p := lineConfig(u, env.Vars().Line(), interactive, stderr)
	r := config.Options(c, p)
	for _, w := range r.Warnings {
		fmt.Fprintln(stderr, "warning:", w)
	}
	return r.Options
}

// lineConfig returns the sections history and editor c, with the history
// file in place, and what rline/config needs to know about usql.
// USQL_HISTORY wins over history.file. At a terminal, it makes the directory
// of the history file, which may not be there yet. When it cannot, it
// writes a warning to stderr, and the history stays in memory. Where the os
// package reaches no files, the history stays in memory with no warning.
func lineConfig(u *user.User, c config.Config, interactive bool, stderr io.Writer) (config.Config, config.Program) {
	p := env.Vars().LineProgram()
	p.HistoryFile = env.HistoryFile(u)
	if _, ok := env.Getenv(text.CommandUpper() + "_HISTORY"); ok {
		c.History.File = ""
	}
	if c.History.File == "" {
		c.History.File = p.HistoryFile
	}
	c.History.File = passfile.Expand(u.HomeDir, c.History.File)
	if !osFiles || !env.ProcessFiles() {
		c.History.File, p.HistoryFile = "", ""
	}
	if c.History.File != "" && interactive {
		if err := env.MkdirAll(filepath.Dir(c.History.File), 0o700); err != nil {
			fmt.Fprintf(stderr, text.HistoryNotSaved+"\n", err)
			c.History.File, p.HistoryFile = "", ""
		}
	}
	return c, p
}

// rlineLinesName is the name that a notice of rline gives the lines of
// rline.WithInputrcLines, which come from editor.vi and editor.bindings.
const rlineLinesName = "the inputrc lines of the program"

// applyLine applies a change of the key name of history or editor to the line
// editor l. c holds the sections after the change. The history takes all the
// keys of history again, as at the start. The highlighter reads the colors of
// editor each time that it draws, so they need nothing here. A binding adds
// to those of l, and a binding that editor.bindings no longer holds stays.
//
// The handler runs \config between two reads of l, so the change is safe.
// A warning goes to stderr.
func applyLine(l *rline.Prompt, u *user.User, interactive bool, name string, c config.Config, stderr io.Writer) error {
	switch section, _, _ := strings.Cut(name, "."); {
	case section == env.SectionHistory:
		c, p := lineConfig(u, c, interactive, stderr)
		// env checks the key before the change, so a warning is of no key
		// that changed
		opts, _ := config.HistoryOptions(c.History, p)
		return l.Set(opts...)
	case name == "editor.vi":
		mode := "emacs"
		if c.Editor.Vi {
			mode = "vi"
		}
		return l.ParseAndBind("set editing-mode " + mode)
	case name == "editor.bindings":
		for _, b := range c.Editor.Bindings {
			if err := l.ParseAndBind(b); err != nil {
				return fmt.Errorf("%s: %w", b, err)
			}
		}
	}
	return nil
}

// defaultConfigFile returns config.yaml or config.yml in the configuration
// directory, whichever exists first, or an empty string.
func defaultConfigFile() string {
	dir, err := env.ConfigDir()
	if err != nil {
		return ""
	}
	for _, ext := range []string{".yaml", ".yml"} {
		name := filepath.Join(dir, text.ConfigName+ext)
		if _, err := env.Stat(name); err == nil {
			return name
		}
	}
	return ""
}

// chartsFS creates a filesystem for charts, in the setting charts.path, which
// is relative to the directory of the configuration file. A warning goes to
// stderr.
func chartsFS(configFile string, stderr io.Writer) (billy.Filesystem, error) {
	configDir := filepath.Dir(configFile)
	if configFile == "" {
		var err error
		if configDir, err = env.ConfigDir(); err != nil {
			return nil, err
		}
	}
	chartsPath := env.Vars().Chart("path")
	if chartsPath == "" {
		chartsPath = "charts"
	}
	fs := configFS(configDir)
	if !env.ProcessFiles() {
		fs = newEnvFS(configDir)
	}
	switch fi, err := fs.Stat(chartsPath); {
	case err != nil && os.IsNotExist(err) && chartsPath == "charts":
		return memfs.New(), nil
	case err != nil && os.IsNotExist(err):
		fmt.Fprintln(stderr, fmt.Sprintf(text.ChartsPathDoesNotExist, chartsPath))
		return memfs.New(), nil
	case err != nil:
		return nil, err
	case !fi.IsDir():
		fmt.Fprintln(stderr, fmt.Sprintf(text.ChartsPathIsNotADirectory, chartsPath))
		return memfs.New(), nil
	}
	return fs.Chroot(chartsPath)
}

// dsnFromEnv returns the value of USQL_DSN, the DSN that usql opens when the
// command line names none. It removes the variable from the environment of
// usql, so that a password in it does not reach a shell, a pager or an editor
// that usql starts. A DSN on the command line wins, and \c never reads the
// variable.
func dsnFromEnv() string {
	name := text.CommandUpper() + "_DSN"
	dsn := strings.TrimSpace(os.Getenv(name))
	_ = os.Unsetenv(name)
	return dsn
}

// runCommandOrFiles runs each -c and -f in the order given, as psql does. One
// that fails does not stop the ones after it, unless on_error_stop is on. The
// last one sets the exit status. A -c fails when any of its entries fails. A
// file of -f fails only when on_error_stop stops it, or when it cannot be
// read.
//
// The file - is standard input, as in psql. A second - finds standard input
// at its end, and runs nothing. A -c of - runs the text -, as in psql.
func runCommandOrFiles(h *handler.Handler, commandsOrFiles []commandOrFile, stdin io.Reader) func() error {
	return func() error {
		var err error
		for _, c := range commandsOrFiles {
			switch {
			case c.Command:
				err = h.RunCommand(c.Value)
			case c.Value == "-":
				err = stopped(h.IncludeReader(stdin, stdinName))
			default:
				err = stopped(h.Include(c.Value, false))
			}
			if err == nil {
				continue
			}
			if env.Setting("on_error_stop") == "on" {
				return err
			}
			// an error that the handler did not write out, such as a file
			// that does not exist, is written now, because the next -c or -f
			// runs
			var written *handler.Error
			if !errors.As(err, &written) {
				fmt.Fprintln(h.IO().Stderr(), "error:", err)
				err = handler.WrapErr("", err)
			}
		}
		return err
	}
}

// stdinName is the name of standard input as a file of -f, which an error in
// it names.
const stdinName = "<stdin>"

// exitStopped is the exit status of usql when on_error_stop stops a file of
// -f or the input from a pipe. psql exits with the same status.
const exitStopped = 3

// exitError is an error that sets the exit status of usql.
type exitError struct {
	code int
	err  error
}

// Error satisfies the [error] interface.
func (e *exitError) Error() string {
	return e.err.Error()
}

// Unwrap returns the original error.
func (e *exitError) Unwrap() error {
	return e.err
}

// stopped returns err of a file, or of the input from a pipe, with the exit
// status of exitStopped when on_error_stop stopped the input. The input
// stopped on a *handler.Error, which it wrote out.
func stopped(err error) error {
	var written *handler.Error
	if errors.As(err, &written) {
		return &exitError{code: exitStopped, err: err}
	}
	return err
}

// isTerminal reports whether f is a file whose descriptor is a terminal. With
// cygwin, a terminal of Cygwin counts too.
func isTerminal(f any, cygwin bool) bool {
	d, ok := f.(interface{ Fd() uintptr })
	return ok && (isatty.IsTerminal(d.Fd()) || cygwin && isatty.IsCygwinTerminal(d.Fd()))
}

// currentUser returns the user that runs usql. Where the system cannot name
// the user, such as in a browser, it takes the user from USER and HOME. In a
// browser, os/user also keeps the answer of the first call in the process,
// which can come before Main puts the environment of the caller in place.
func currentUser() (*user.User, error) {
	u, err := user.Current()
	if err == nil {
		return u, nil
	}
	name, home := os.Getenv("USER"), os.Getenv("HOME")
	if name == "" || home == "" {
		return nil, err
	}
	return &user.User{Username: name, Name: name, HomeDir: home}, nil
}

// hasFiles reports whether usql reaches a file system: the files of the
// process, or the files that the caller of Main gives.
func hasFiles() bool {
	return osFiles || !env.ProcessFiles()
}
