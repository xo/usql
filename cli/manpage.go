package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xo/ox"
	"github.com/xo/ox/metadoc"
	"github.com/xo/usql/env"
	"github.com/xo/usql/metacmd/help"
	"github.com/xo/usql/text"
)

// docPage is a man page that usql writes beside usql(1), which metadoc
// writes.
type docPage struct {
	// name is the name of the page, such as usqlrc. It is also the name of
	// the sub command of __docs that writes the page.
	name string
	// section is the section of the manual, such as 5.
	section int
	// usage is the usage of the sub command.
	usage string
	// write writes the page to w, after its .TH line.
	write func(p *roff) error
}

// docPages returns the man pages that usql writes beside usql(1):
// usql-commands(1), the meta commands and the variables, and usqlrc(5), the
// configuration files.
func docPages() []docPage {
	return []docPage{
		{
			name:    text.CommandName + "-commands",
			section: 1,
			usage:   "write the man page of the meta commands and the variables",
			write:   writeCommandsPage,
		},
		{
			name:    text.CommandName + "rc",
			section: 5,
			usage:   "write the man page of the configuration files",
			write:   writeRCPage,
		},
	}
}

// addDocPages is a root option that adds a sub command to the hidden command
// __docs of metadoc for each page of docPages, such as usql __docs usqlrc.
// metadoc writes only the page of the command line, and has no way to add a
// page. The sub commands are below __docs, so they take no word of the
// command line from a DSN. It must follow metadoc.Command in the options.
func addDocPages() ox.CommandOption {
	return ox.Extend("addDocPages", func(root *ox.Command) error {
		docs := root.Command(metadoc.DefaultName)
		if docs == nil {
			return fmt.Errorf("command %s: %w", metadoc.DefaultName, ox.ErrUnknownCommand)
		}
		for _, page := range docPages() {
			sub, err := ox.NewCommand(
				ox.Parent(docs),
				ox.Usage(page.name, page.usage),
				ox.Exec(func(ctx context.Context) error {
					c, _ := ox.Ctx(ctx)
					return page.writeTo(c.Stdout)
				}),
			)
			if err != nil {
				return err
			}
			docs.Commands = append(docs.Commands, sub)
		}
		return nil
	})
}

// manDescription is the description of usql(1), one paragraph for each item.
// Each %[1]s is the name of the program.
var manDescription = []string{
	`%[1]s is a terminal client for SQL databases, such as PostgreSQL, MySQL,
SQLite, SQL Server, Oracle Database, DuckDB and ClickHouse, and for many other
databases. It works as psql does, and it works the same way on each database.
You type queries at a prompt, and %[1]s sends them to the database and prints the
results. The input can also come from a file, from a pipe or from the command
line.`,
	`DSN is the database to open. It is a URL, such as
postgres://user@localhost/dbname, the path of a file of SQLite or DuckDB, or
the name of a connection in config.yaml. Without it, %[1]s opens the URL in the
environment variable USQL_DSN. If that is not set, %[1]s starts with no
connection, and the meta command \connect opens one.`,
	`A meta command starts with a backslash, and %[1]s runs it itself. The meta
commands describe the objects of a database, change the format of the output,
copy rows from one database to another, dump a database and draw charts.
Variables, conditions and commands of the shell help you to write scripts and
to automate tasks.`,
	`At a terminal, %[1]s completes names, colors the SQL that you type and keeps
a history of it.`,
	`%[1]s-commands(1) describes the meta commands and the variables, and
%[1]src(5) describes the configuration files.`,
}

// describeManPage is a root option that gives usql(1) the description of
// manDescription. metadoc writes the banner of the help as the description, and
// the banner of --help is one line, so the banner changes only while
// usql __docs man runs. It must follow metadoc.Command in the options.
func describeManPage() ox.CommandOption {
	return ox.Extend("describeManPage", func(root *ox.Command) error {
		docs := root.Command(metadoc.DefaultName)
		if docs == nil {
			return fmt.Errorf("command %s: %w", metadoc.DefaultName, ox.ErrUnknownCommand)
		}
		man := docs.Command("man")
		if man == nil {
			return fmt.Errorf("command %s man: %w", metadoc.DefaultName, ox.ErrUnknownCommand)
		}
		write := man.Exec
		man.Exec = func(ctx context.Context, args []string) error {
			help, ok := root.Help.(*ox.CommandHelp)
			if !ok {
				return fmt.Errorf("the help of %s is a %T", root.Name, root.Help)
			}
			banner := help.Banner
			defer func() { help.Banner = banner }()
			help.Banner = fmt.Sprintf(strings.Join(manDescription, "\n\n"), text.CommandName)
			return write(ctx, args)
		}
		return nil
	})
}

// writeTo writes the page to w.
func (d docPage) writeTo(w io.Writer) error {
	date, err := manDate()
	if err != nil {
		return err
	}
	p := new(roff)
	p.request("TH", strings.ToUpper(d.name), strconv.Itoa(d.section), date, text.CommandName+" "+text.CommandVersion)
	if err := d.write(p); err != nil {
		return err
	}
	_, err = io.WriteString(w, p.String())
	return err
}

// manDate returns the date of a page, as metadoc dates usql(1): the time of
// SOURCE_DATE_EPOCH, in seconds since 1970, or else today, in UTC. build.sh
// sets SOURCE_DATE_EPOCH from the release tag, so each build of a version
// writes the same page.
func manDate() (string, error) {
	s := os.Getenv("SOURCE_DATE_EPOCH")
	if s == "" {
		return time.Now().UTC().Format(time.DateOnly), nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return "", fmt.Errorf("SOURCE_DATE_EPOCH %q: %w", s, err)
	}
	return time.Unix(n, 0).UTC().Format(time.DateOnly), nil
}

// writeCommandsPage writes usql-commands(1): the meta commands, in the
// sections of \?, and the variables and the settings, in the sections of
// \? variables.
func writeCommandsPage(p *roff) error {
	name := text.CommandName
	p.section("NAME")
	p.line(roffEscape(name+"-commands") + ` \- ` + roffEscape("the meta commands and the variables of "+name))
	p.section("SYNOPSIS")
	p.request("PP")
	p.line(`\fB\e\fR\fICOMMAND\fR [\fIARGUMENT\fR]...`)
	p.section("DESCRIPTION")
	p.para(`A meta command is a line of input to ` + name + ` that starts with a
backslash. ` + name + ` runs a meta command itself, and does not send it to the
database. The words after the name of the command are its arguments.`)
	p.para(`\? lists the meta commands, and \? variables lists the variables and
the settings. This page lists the same, in the same sections. \? commands also
lists each alias of a command, and this page lists them too.`)
	p.para(`A name with letters between brackets stands for each combination of
the letters, in their order. So \d[S+] stands for \d, \dS, \d+ and \dS+.`)
	p.section("META COMMANDS")
	for _, s := range help.Sections() {
		p.subsection(s.Name)
		if s.Note != "" {
			p.para(s.Note)
		}
		for _, c := range s.Commands {
			tag := `\fB\e` + roffEscape(c.Name) + `\fR`
			if c.Params != "" {
				tag += " " + roffEscape(c.Params)
			}
			desc := c.Desc
			if c.Deprecated {
				desc += " (deprecated)"
			}
			p.tagged(tag, desc)
		}
	}
	p.section("VARIABLES")
	p.para(`Each setting belongs to a section. \config and the option -O name a
setting by its full name, SECTION.NAME, as in print.border. The configuration
file config.yaml holds each section as a map of names and values. ` + name + `rc(5)
describes the file and the default of each setting.`)
	for _, s := range env.HelpSections() {
		p.subsection(s.Title)
		p.para("The section " + s.Name + ". Set a name of it with one of these:")
		p.example(strings.Join(s.Usage, "\n"))
		for _, e := range s.Entries {
			p.tagged(roffBold(e.Name), e.Desc)
		}
	}
	p.section("ENVIRONMENT")
	for _, e := range env.HelpEnviron() {
		p.tagged(roffBold(e.Name), e.Desc)
	}
	p.section("SEE ALSO")
	p.seeAlso(name+"(1)", name+"rc(5)")
	return nil
}

// rcSectionProse is the prose of usqlrc(5) for each section of config.yaml.
// The page writes the names and the defaults of a section from the code.
var rcSectionProse = map[string]string{
	env.SectionUsql: `The settings of usql itself, such as the pager and the
prompts. \uset sets one of them in a session.`,
	env.SectionPrint: `The settings of the display of a result. \pset sets
one of them in a session.`,
	env.SectionVars: `The script variables. A name is a name that \set
takes, and keeps its case. usql also sets the variables that usql-commands(1)
lists, such as DBNAME and ROW_COUNT.`,
	env.SectionCharts: `The settings of \chart. charts.path names the
directory of the chart files. A relative path is relative to the directory of
config.yaml.`,
	env.SectionEnv: `Variables of the environment of each command that usql
runs: a shell command of \!, a command between backticks, \g |command,
\o |command, the pager and the editor. They do not change the environment of
usql itself, so env.USQL_PAGER does not set the pager. \setenv NAME VALUE sets
env.NAME, and \setenv NAME removes NAME from the environment of the commands.`,
	env.SectionConnections: `The named connections. A named connection is a
URL, a list of a driver and its parameters, or a map of the parts of a URL. The
command line, \connect, \c and \copy open a named connection by its name.

A map can also hold password_command, a command that writes the password of
the connection, such as a command of a password manager. usql runs the command
when it opens the connection and the URL has no password. The setting
usql.password_command is the command of each connection that has no command of
its own. usql runs the command through the shell, as it runs \!.

The command reads the parts of the URL on its standard input, one KEY=VALUE
line for each part: protocol, host, port, database and username. The first
line of the standard output of the command is the password. When the command
fails or writes nothing, usql connects with no password. usql runs no command
for a URL that has a password, for a database file, or for a connection of a
driver and its parameters.`,
	env.SectionHistory: `The history of the input, which the arrow keys walk
through. The keys have the meanings of the history variables of bash, and hail
reads the same keys. \config changes a key of history in a session, and a
new history.file reads that file. psql's variables HISTFILE, HISTSIZE and
HISTCONTROL are plain variables, and do not set the history.

history.control and history.ignore are lists. A value of the list can hold
several values, joined with a colon, as HISTCONTROL and HISTIGNORE hold them.
With no history.control, every line goes into the history, as in bash with
HISTCONTROL unset.`,
	env.SectionEditor: `The line editor, which hail shares. editor.style
names the style that colors the input, and the text that \p, \sv and \sf
print. \? styles lists the styles. The line editor finds the depth of the
colors of the terminal, and NO_COLOR turns them off.

editor.styles holds the style of one kind of word, by the capture name of the
grammar, such as keyword or string. A value is a style of transit, such as
'bold #c678dd', or a style of rline, such as 'bold ansi-fuchsia'. An empty value
takes the color off. \config editor.styles.NAME VALUE sets one of them.

editor.bindings holds lines of an inputrc file. They apply after the inputrc
file of the user, and editor.vi applies after them. Each of these keys wins
over the inputrc file of the user.

editor.vi and editor.bindings are not usql.editor, which names the external
editor of \e.`,
	env.SectionAliases: `The meta commands of the user. With the alias
tables: '\dt+', the input \tables runs \dt+. The text of an alias can be meta
commands, SQL, or several lines, and runs as the text of -c does. An alias
cannot take the name of a meta command of usql. Only config.yaml sets an
alias.

The words after the name of an alias are its arguments. While the alias runs,
the first word is the variable arg1, the second is arg2, and so on. When the
alias ends, each of these variables gets back the value that it had before.`,
}

// rcSectionExample is the example of usqlrc(5) for a section of config.yaml
// that has one.
var rcSectionExample = map[string]string{
	env.SectionConnections: `connections:
  pg: postgres://postgres:P4ssw0rd@localhost
  ora-prod:
    protocol: oracle
    username: system
    hostname: ora-prod.example.com
    port: 1521
    database: free
    password_command: op read op://Databases/ora-prod/password`,
	env.SectionHistory: `history:
  size: 10000
  control: [ignoreboth, erasedups]
  ignore: ['\\q', '\\x']`,
	env.SectionEditor: `editor:
  vi: true
  style: dracula
  styles:
    keyword: 'bold #ff79c6'
  bindings:
    - '"\C-o": "\\x on\n"'`,
	env.SectionAliases: `aliases:
  tables: '\dt+'
  rows: 'select count(*) from :"arg1";'`,
}

// writeRCPage writes usqlrc(5): the formats of config.yaml, of the startup
// script init.sql, and of the password file .usqlpass, which usql no longer
// reads. The names and the defaults of the settings come from package env.
func writeRCPage(p *roff) error {
	name := text.CommandName
	upper := text.CommandUpper()
	p.section("NAME")
	p.line(roffEscape(name+"rc") + ` \- ` + roffEscape("the configuration files of "+name))
	p.section("SYNOPSIS")
	p.example(`$XDG_CONFIG_HOME/` + name + `/config.yaml
$XDG_CONFIG_HOME/` + name + `/init.sql`)
	p.section("DESCRIPTION")
	p.para(name + ` reads two files when it starts. The file config.yaml holds
the settings, the named connections and the aliases. The file init.sql is the
startup script, which ` + name + ` runs as psql runs ~/.psqlrc.`)
	p.para(`Both files are in the configuration directory of ` + name + `:`)
	p.tagged("Linux and other Unix systems", `$XDG_CONFIG_HOME/`+name+`, which is
$HOME/.config/`+name+` when XDG_CONFIG_HOME is not set.`)
	p.tagged("macOS", `$HOME/Library/Application Support/`+name+`. macOS does
not read XDG_CONFIG_HOME.`)
	p.tagged("Windows", `%AppData%\`+name)
	p.para(`When ` + name + ` starts at a terminal and the configuration directory
does not exist, it makes the directory. It writes a config.yaml in which each
key is commented out and shows its default, and an init.sql that holds only
comments. When the directory exists, ` + name + ` writes nothing, even when a
file is missing. A run that is not at a terminal, or that has -c or -f, writes
nothing.`)
	p.section("CONFIG.YAML")
	p.para(name + ` reads the first of these files:`)
	p.numbered(
		`The file that the option --config names.`,
		`The file that the environment variable `+upper+`_CONFIG names.`,
		`config.yaml, or else config.yml, in the configuration directory.`,
	)
	p.para(`The file is YAML. Each key at the top of the file is a section, and
each section is a map of names and values:`)
	p.example(`usql:
  pager: less -S
  on_error_stop: on
print:
  border: 2
  null: (null)
vars:
  SCHEMA: public
charts:
  path: charts
env:
  PGAPPNAME: usql
connections:
  pg: postgres://postgres:P4ssw0rd@localhost
aliases:
  tables: '\dt+'`)
	p.para(`A value keeps the text that it is written with, so on stays on, and
0123 keeps its zero. Loading the file prints nothing. A setting that ` + name + `
cannot set is an error that names the file, the line and the setting. ` + name + `
writes the error to standard error, and goes on with the other settings. A key
at the top of the file that is not a section is an error that names the
section where the key belongs.`)
	p.para(`The settings apply in this order, and a later one wins over an
earlier one:`)
	p.numbered(
		`The defaults of `+name+`, which read PAGER, EDITOR, VISUAL, SSLMODE and
NO_COLOR, and TERM_GRAPHICS at a terminal.`,
		`config.yaml.`,
		`The environment variables `+upper+`_PAGER, `+upper+`_EDITOR, `+upper+`_SSLMODE,
`+upper+`_SHOW_HOST_INFORMATION and `+upper+`_TERM_GRAPHICS.`,
		`The command line, in the order of its options.`,
		`init.sql.`,
		`The commands of the session.`,
	)
	p.para(`\config shows and sets a setting by its full name, SECTION.NAME, as
in print.border. The option -O NAME=VALUE sets one on the command line.
Nothing that \config sets is saved to the file.`)
	p.section("SECTIONS")
	defaults := env.DocDefaults()
	sections := env.HelpSections()
	slices.SortStableFunc(sections, func(a, b env.Section) int {
		return slices.Index(env.Sections, a.Name) - slices.Index(env.Sections, b.Name)
	})
	for _, s := range sections {
		prose, ok := rcSectionProse[s.Name]
		if !ok {
			return fmt.Errorf("section %s of the configuration has no prose in %src(5)", s.Name, name)
		}
		p.subsection(s.Name)
		for para := range strings.SplitSeq(prose, "\n\n") {
			p.para(para)
		}
		p.para(s.Title + `. Set a name of the section with one of these:`)
		p.example(strings.Join(s.Usage, "\n"))
		if example, ok := rcSectionExample[s.Name]; ok {
			p.para(`For example:`)
			p.example(example)
		}
		// the names of a section that has defaults, each with its default
		for _, e := range s.Entries {
			def, ok := defaults[s.Name+"."+e.Name]
			if !ok {
				continue
			}
			p.tagged(roffBold(e.Name), e.Desc)
			p.request("br")
			p.text("Default: " + def)
		}
	}
	p.section("INIT.SQL")
	p.para(name + ` runs init.sql in its configuration directory at start. It
runs after ` + name + ` opens the connection that the command line names, and
before the commands of -c and -f and before the first prompt. The environment
variable ` + upper + `RC names another file. The option -X, or --no-init, skips
the file.`)
	p.para(name + ` reads the file as it reads a file of -f, so the file can hold
any meta command and any SQL statement. A statement runs on the connection that
the command line names, and fails with "error: not connected" when there is
none. ` + name + ` writes the error of a failed statement and goes on, unless
the setting on_error_stop is on. For example:`)
	p.example(`\config editor.style paraiso-dark
\pset null (null)
-- a prompt in color
\uset prompt1 "\033[32m%S%m%/%R%#\033[0m"`)
	p.para(name + ` does not read $HOME/.` + name + `rc, and does not run the
init key of config.yaml. Move such a script to init.sql.`)
	p.section(".USQLPASS")
	p.para(name + ` does not read the password file $HOME/.` + name + `pass. Each
line of that file was an entry of six fields, separated by colons. A field of *
matched each value:`)
	p.example(`protocol:host:port:dbname:user:pass
postgres:*:*:*:postgres:P4ssw0rd`)
	p.para(`A named connection in the section connections of config.yaml
replaces an entry. The setting usql.password_command replaces an entry with *
in a field. ` + name + ` runs the command for each connection that has no
password, and the command reads the protocol, the host, the port, the database
and the user name on its standard input:`)
	p.example(`usql:
  password_command: pass show databases/default`)
	p.section("FILES")
	p.tagged(roffEscape(`$XDG_CONFIG_HOME/`+name+`/config.yaml`), `The settings,
the named connections and the aliases.`)
	p.tagged(roffEscape(`$XDG_CONFIG_HOME/`+name+`/init.sql`), `The startup
script.`)
	p.section("ENVIRONMENT")
	for _, e := range env.HelpEnviron() {
		if e.Name == upper+"_CONFIG" || e.Name == upper+"RC" {
			p.tagged(roffBold(e.Name), e.Desc)
		}
	}
	p.section("SEE ALSO")
	p.seeAlso(name+"(1)", name+"-commands(1)")
	return nil
}

// roff builds a man page in the roff format of man(7).
type roff struct {
	strings.Builder
}

// request writes the request name, such as TH, with each argument in double
// quotes.
func (p *roff) request(name string, args ...string) {
	_, _ = p.WriteString("." + name)
	for _, arg := range args {
		_, _ = p.WriteString(" " + roffArg(arg))
	}
	_, _ = p.WriteString("\n")
}

// line writes a line of roff as it is.
func (p *roff) line(s string) {
	_, _ = p.WriteString(s + "\n")
}

// text writes the text, escaped.
func (p *roff) text(s string) {
	p.line(roffEscape(strings.TrimSpace(s)))
}

// section writes the heading of a section.
func (p *roff) section(title string) {
	p.request("SH", title)
}

// subsection writes the heading of a subsection.
func (p *roff) subsection(title string) {
	p.request("SS", title)
}

// para writes the text as a paragraph. Each line of the text is filled
// into the paragraph.
func (p *roff) para(s string) {
	p.request("PP")
	p.text(oneLine(s))
}

// tagged writes a tagged paragraph: the tag, which is roff, and the text.
func (p *roff) tagged(tag, s string) {
	p.request("TP")
	p.line(tag)
	p.text(oneLine(s))
}

// numbered writes each item as a paragraph with its number.
func (p *roff) numbered(items ...string) {
	for i, item := range items {
		p.line(".IP " + strconv.Itoa(i+1) + ". 4")
		p.text(oneLine(item))
	}
}

// example writes the text with its lines as they are, indented.
func (p *roff) example(s string) {
	p.request("PP")
	p.line(".RS 4\n.nf")
	p.line(roffEscape(s))
	p.line(".fi\n.RE")
}

// seeAlso writes each page, such as usql(1), with its name in bold.
func (p *roff) seeAlso(pages ...string) {
	refs := make([]string, len(pages))
	for i, page := range pages {
		name, section, _ := strings.Cut(page, "(")
		refs[i] = roffBold(name) + "(" + section
	}
	p.request("PP")
	p.line(strings.Join(refs, ",\n"))
}

// roffBold returns the text, escaped, in bold.
func roffBold(s string) string {
	return `\fB` + roffEscape(s) + `\fR`
}

// roffArg returns the text as an argument of a request, in double quotes. A
// backslash becomes \e, as metadoc writes it.
func roffArg(s string) string {
	return `"` + strings.NewReplacer(`\`, `\e`, `"`, `\(dq`).Replace(oneLine(s)) + `"`
}

// roffEscape escapes the text for a man page, as metadoc escapes usql(1). A
// backslash becomes \e, so that \dt prints as \dt and roff does not read \d
// as a request to move the text down. A hyphen becomes \-, so that an option
// such as --config is copied as it is. A line that starts with a . or a ',
// which roff reads as a request, starts with \&.
func roffEscape(s string) string {
	s = strings.NewReplacer(`\`, `\e`, `-`, `\-`).Replace(s)
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, ".") || strings.HasPrefix(line, "'") {
			lines[i] = `\&` + line
		}
	}
	return strings.Join(lines, "\n")
}

// oneLine returns the text with each run of white space, line breaks
// included, as one space.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
