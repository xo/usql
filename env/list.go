package env

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/xo/usql/text"
	"github.com/yookoala/realpath"
)

// Entry is a name that the help of the variables lists, with its
// description. It is a setting, a print option, a variable, a setting of
// \chart or a variable of the environment.
type Entry struct {
	Name string
	Desc string
}

// Section is a section of the configuration, as the help of the variables
// shows it.
type Section struct {
	// Name is the name of the section in the configuration file, such as
	// print.
	Name string
	// Title is the heading of the section in the help.
	Title string
	// Usage holds the ways to set a name of the section, one on each line.
	Usage []string
	// Entries are the names that the section knows. A section whose names
	// the user picks, such as connections, has none.
	Entries []Entry
}

// HelpSections returns the sections of the configuration, in the order that
// the help of the variables lists them. A usage that names the configuration
// file names it as config.yaml.
func HelpSections() []Section {
	return helpSections("config.yaml")
}

// HelpEnviron returns the variables of the environment that usql reads.
func HelpEnviron() []Entry {
	return helpEnviron("config.yaml in the configuration directory")
}

// helpSections returns the sections of the configuration. configFile is the
// path of the configuration file that a usage names.
func helpSections(configFile string) []Section {
	name := text.CommandName
	return []Section{
		{
			Name:  SectionVars,
			Title: name + " script variables",
			Usage: []string{
				name + " --set=NAME=VALUE",
				`\set NAME VALUE inside ` + name,
			},
			Entries: slices.Clone(varNames),
		},
		{
			Name:  SectionUsql,
			Title: "Settings of " + name,
			Usage: []string{
				name + " --uset=NAME=VALUE",
				`\uset NAME VALUE inside ` + name,
			},
			Entries: slices.Clone(settingNames),
		},
		{
			Name:  SectionPrint,
			Title: "Display settings",
			Usage: []string{
				name + " --pset=NAME[=VALUE]",
				`\pset NAME [VALUE] inside ` + name,
			},
			Entries: slices.Clone(pvarNames),
		},
		{
			Name:  SectionCharts,
			Title: "Chart settings",
			Usage: []string{
				name + " --option=charts.NAME=VALUE",
				`\config charts.NAME VALUE inside ` + name,
			},
			Entries: slices.Clone(chartNames),
		},
		{
			Name:  SectionEnv,
			Title: "Environment of the commands that " + name + ` runs, such as \!, the pager and the editor`,
			Usage: []string{
				name + " --option=env.NAME=VALUE",
				`\setenv NAME [VALUE] inside ` + name,
			},
		},
		{
			Name:  SectionConnections,
			Title: "Named connections",
			Usage: []string{
				name + " --cset=NAME=DSN",
				`\cset NAME [DSN] inside ` + name,
				`\cset NAME DRIVER PARAMS... inside ` + name,
			},
		},
		{
			Name:  SectionHistory,
			Title: "History of the input",
			Usage: []string{
				name + " --option=history.NAME=VALUE",
				`NAME: VALUE under history: in ` + configFile,
			},
			Entries: slices.Clone(historyNames),
		},
		{
			Name:  SectionEditor,
			Title: "Line editor",
			Usage: []string{
				name + " --option=editor.NAME=VALUE",
				`\config editor.NAME VALUE inside ` + name,
			},
			Entries: slices.Clone(editorNames),
		},
		{
			Name:  SectionAliases,
			Title: "Aliases, the meta commands of the user",
			Usage: []string{
				`NAME: TEXT under aliases: in ` + configFile + `, which \NAME runs`,
			},
		},
	}
}

// helpEnviron returns the variables of the environment. configDefault is the
// default of the configuration file that the description of USQL_CONFIG
// names.
func helpEnviron(configDefault string) []Entry {
	return append([]Entry{
		{
			text.CommandUpper() + "_CONFIG",
			`config file path (default ` + configDefault + `)`,
		},
	}, envVarNames...)
}

// Listing writes the settings of the configuration to w, by their full
// names, one section at a time, and then the variables of the environment.
func Listing(w io.Writer) error {
	// determine config dir name
	configDir, configExtra := buildConfigDir("config.yaml")
	configDesc := configDir
	if configExtra != "" {
		configDesc = configExtra
	}
	if configExtra != "" {
		configExtra = " (" + configExtra + ")"
	}
	var b strings.Builder
	for _, s := range helpSections(configDir) {
		fmt.Fprintf(&b, "%s (section %s):\nUsage:\n", s.Title, s.Name)
		for i, u := range s.Usage {
			if i != 0 {
				u = "or " + u
			}
			fmt.Fprintf(&b, "  %s\n", u)
		}
		b.WriteString("\n")
		if len(s.Entries) != 0 {
			b.WriteString(names(s.Entries) + "\n\n")
		}
	}
	fmt.Fprintf(
		w,
		variableTpl,
		text.CommandName,
		configDir,
		configExtra,
		b.String(),
		names(helpEnviron(strconv.Quote(configDesc))),
	)
	return nil
}

// names returns the names and the descriptions of a section, without the
// section, as psql lists its variables.
func names(v []Entry) string {
	var b strings.Builder
	for _, n := range v {
		fmt.Fprintf(&b, "  %s\n    %s\n", n.Name, n.Desc)
	}
	return strings.TrimRightFunc(b.String(), unicode.IsSpace)
}

func buildConfigDir(configName string) (string, string) {
	dir := `$HOME/.config/usql`
	switch runtime.GOOS {
	case "darwin":
		dir = `$HOME/Library/Application Support/usql`
	case "windows":
		dir = `%AppData%\usql`
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return filepath.Join(dir, configName), ""
	}
	if configDir, err = realpath.Realpath(configDir); err != nil {
		return filepath.Join(dir, configName), ""
	}
	return filepath.Join(dir, configName), filepath.Join(configDir, "usql", configName)
}

// varNames are the variables that usql sets, as psql sets them. The user can
// change or unset each of them, as in psql.
var varNames = []Entry{
	{
		`DBNAME`,
		`name of the database of the connection, set at each connection`,
	},
	{
		`ERROR`,
		`true if the last query failed, false if it succeeded`,
	},
	{
		`HOST`,
		`host of the database server of the connection, set at each connection`,
	},
	{
		`LAST_ERROR_MESSAGE`,
		`message of the error of the last query that failed, or empty if none failed`,
	},
	{
		`LAST_ERROR_SQLSTATE`,
		`SQLSTATE of the error of the last query that failed, empty if the driver gives none, or 00000 if none failed`,
	},
	{
		`PORT`,
		`port of the database server of the connection, set at each connection`,
	},
	{
		`ROW_COUNT`,
		`number of rows returned or affected by the last query, or 0 if it failed`,
	},
	{
		`SERVER_VERSION_NAME`,
		`version of the database server, such as 16.2, set at each connection`,
	},
	{
		`SERVER_VERSION_NUM`,
		`version of the database server as a number, such as 180006 for 18.6, set at each connection to a database that has one`,
	},
	{
		`SHELL_ERROR`,
		"true if the last command of \\! or of a backtick failed, false if it succeeded",
	},
	{
		`SHELL_EXIT_CODE`,
		"exit status of the last command of \\! or of a backtick, 128 plus the signal that ended it, or -1 if it did not start",
	},
	{
		`SQLSTATE`,
		`SQLSTATE of the error of the last query, empty if the driver gives none, or 00000 if it succeeded`,
	},
	{
		`USER`,
		`user of the connection, set at each connection`,
	},
	{
		`VERSION`,
		`version of ` + text.CommandName + `, with the system and the version of Go that built it`,
	},
	{
		`VERSION_NAME`,
		`version of ` + text.CommandName + `, such as 0.21.3`,
	},
	{
		`VERSION_NUM`,
		`version of ` + text.CommandName + ` as a number, such as 2103 for 0.21.3`,
	},
}

// chartNames are the settings of \chart.
var chartNames = []Entry{
	{
		`path`,
		`directory of the chart files, relative to the directory of the configuration file (default "charts")`,
	},
}

// historyNames are the keys of the section history, which have the meanings
// of bash's history variables.
var historyNames = []Entry{
	{
		`file`,
		`the history file, as HISTFILE. A path that starts with ~/ is in the home directory, and the variable ` + text.CommandUpper() + `_HISTORY wins over it`,
	},
	{
		`size`,
		`the lines that the history holds, as HISTSIZE. A negative number holds all of them, and 0 holds none`,
	},
	{
		`file_size`,
		`the lines that the history file holds, as HISTFILESIZE, with the same meanings as size`,
	},
	{
		`control`,
		`a list of ignorespace, ignoredups, ignoreboth and erasedups, as HISTCONTROL. With none, every line goes into the history`,
	},
	{
		`ignore`,
		`a list of patterns, as HISTIGNORE. A line that one of them matches stays out of the history`,
	},
	{
		`extglob`,
		`read the forms of extglob in history.ignore, such as @(a|b)`,
	},
}

// editorNames are the keys of the section editor.
var editorNames = []Entry{
	{
		`vi`,
		`edit in vi mode`,
	},
	{
		`color`,
		`color the input as it is typed, and the text of \p, \sv and \sf`,
	},
	{
		`style`,
		`the style of the colors: the name of a style, as \? styles lists them, or the path of a style file of transit. A relative path is relative to the directory of the configuration file`,
	},
	{
		`styles`,
		`the style of one kind of word, by the capture name of the grammar, over editor.style. Set one with editor.styles.NAME`,
	},
	{
		`bindings`,
		`key bindings, as the lines of an inputrc file, read after the inputrc file of the user`,
	},
}

// settingNames are the settings of the application, which \uset sets.
var settingNames = []Entry{
	{
		`echo`,
		`what to echo, as psql's ECHO: none, errors (a query that fails, to standard error), queries (each query sent to the database) or all (each line of a script) (default none)`,
	},
	{
		`echo_hidden`,
		`if set, display internal queries executed by backslash commands; if set to "noexec", shows queries without execution`,
	},
	{
		`editor`,
		`editor used by the \e, \ef, and \ev commands`,
	},
	{
		`fetch_count`,
		`the number of result rows to read and show at a time, 0 for all of them at once, as psql's FETCH_COUNT (default 0)`,
	},
	{
		`on_error_stop`,
		`stop batch execution after error`,
	},
	{
		`pager`,
		`name of external pager program`,
	},
	{
		`password_command`,
		`command whose first line of output is the password of a connection that has none`,
	},
	{
		`prompt1`,
		`specifies the standard ` + text.CommandName + ` prompt`,
	},
	{
		`prompt2`,
		`specifies the prompt used when a statement continues on another row`,
	},
	{
		`prompt3`,
		`specifies the prompt for each row of COPY ... FROM STDIN typed at a terminal (default ">> ")`,
	},
	{
		`quiet`,
		`run quietly (same as -q option)`,
	},
	{
		`show_host_information`,
		`display host information when connecting to a database`,
	},
	{
		`encoding`,
		`encoding of a script read with -f, \i or from a pipe, such as windows-1252 or shift_jis (default utf-8)`,
	},
	{
		`sslmode`,
		`when set to 'retry', allows connections to attempt to reconnect when no ?sslmode= was specified on the url`,
	},
	{
		`term_graphics`,
		`use the specified terminal graphics`,
	},
}

// formats are the values of \pset format. text.ErrInvalidFormatType names
// each of them.
var formats = []string{"unaligned", "aligned", "wrapped", "html", "asciidoc", "latex", "latex-longtable", "troff-ms", "json", "csv", "vertical", "markdown"}

var (
	linestlyeRE = regexp.MustCompile(`^(ascii|old-ascii|unicode)$`)
	borderRE    = regexp.MustCompile(`^(single|double)$`)
)

// pvarNames are the print options, which \pset sets.
var pvarNames = []Entry{
	{
		`border`,
		`border style (number)`,
	},
	{
		`columns`,
		`target width for the wrapped format`,
	},
	{
		`csv_fieldsep`,
		`field separator for CSV output (default ",")`,
	},
	{
		`expanded`,
		`expanded output [on, off, auto]`,
	},
	{
		`fieldsep`,
		`field separator for unaligned output (default "|")`,
	},
	{
		`fieldsep_zero`,
		`set field separator for unaligned output to a zero byte`,
	},
	{
		`footer`,
		`enable or disable display of the table footer [on, off]`,
	},
	{
		`format`,
		`set output format [unaligned, aligned, wrapped, vertical, html, asciidoc, csv, json, markdown, ...]`,
	},
	{
		`header_align`,
		`alignment of the column names in aligned, wrapped and markdown output [center, left, right, column] (default center)`,
	},
	{
		`linestyle`,
		`set the border line drawing style [ascii, old-ascii, unicode]`,
	},
	{
		`json_indent`,
		`number of spaces to indent JSON output, 0 for compact output [N, on, off] (default 0)`,
	},
	{
		`locale`,
		`the locale whose digit group separator numericlocale uses, such as en-US (default the locale of the system)`,
	},
	{
		`null`,
		`set the string to be printed in place of a null value`,
	},
	{
		`numericlocale`,
		`enable display of a locale-specific character to separate groups of digits`,
	},
	{
		`pager_min_lines`,
		`number of lines the output must have before the pager starts, 0 for no minimum (default 0)`,
	},
	{
		`pager`,
		`control when an external pager is used [on, off, always]`,
	},
	{
		`recordsep`,
		`record (line) separator for unaligned output`,
	},
	{
		`recordsep_zero`,
		`set record separator for unaligned output to a zero byte`,
	},
	{
		`tableattr`,
		`specify attributes for table tag in html format, or proportional column widths for left-aligned data types in latex-longtable format`,
	},
	{
		`time`,
		`the Go time layout, or the name of a Go time constant, for every time/date column value (default "": each type as psql prints it)`,
	},
	{
		`timezone`,
		`the time zone to display a timestamp with a time zone in (default "")`,
	},
	{
		`title`,
		`set the table title for subsequently printed tables`,
	},
	{
		`tuples_only`,
		`if set, only actual table data is shown`,
	},
	{
		`unicode_border_linestyle`,
		`set the style of Unicode line drawing [single, double]`,
	},
	{
		`unicode_column_linestyle`,
		`set the style of Unicode line drawing [single, double]`,
	},
	{
		`unicode_header_linestyle`,
		`set the style of Unicode line drawing [single, double]`,
	},
	{
		`xheader_width`,
		`maximum width of the header of a record in expanded output [full, column, page, N] (default full)`,
	},
}

// envVarNames are the variables of the environment that usql reads, after
// USQL_CONFIG.
var envVarNames = []Entry{
	{
		text.CommandUpper() + `_DSN`,
		`DSN to open when the command line names none, removed from the environment after it is read`,
	},
	{
		text.CommandUpper() + `_EDITOR, EDITOR, VISUAL`,
		`editor used by the \e, \ef, and \ev commands`,
	},
	{
		text.CommandUpper() + `_EDITOR_LINENUMBER_ARG`,
		`how to specify a line number when invoking the editor`,
	},
	{
		text.CommandUpper() + `_HISTORY`,
		`path of the history file (default the history file in the state directory)`,
	},
	{
		text.CommandUpper() + `_PAGER, PAGER`,
		`name of external pager program`,
	},
	{
		text.CommandUpper() + `_SHOW_HOST_INFORMATION`,
		`display host information when connecting to a database`,
	},
	{
		text.CommandUpper() + `RC`,
		`path of the file that runs at start (default init.sql in the config directory)`,
	},
	{
		text.CommandUpper() + `_SSLMODE, SSLMODE`,
		`when set to 'retry', allows connections to attempt to reconnect when no ?sslmode= was specified on the url`,
	},
	{
		text.CommandUpper() + `_TERM_GRAPHICS, TERM_GRAPHICS`,
		`use the specified terminal graphics`,
	},
	{
		text.CommandUpper() + `_SHELL, SHELL`,
		`shell that runs the \! command, a backtick, \g |command, \o |command, the pager and the editor`,
	},
}

// variableTpl is the help of the variables. The sections of the
// configuration come at %[4]s, and the variables of the environment at %[5]s.
const variableTpl = `List of specially treated variables

Each setting belongs to a section. \config and -O name a setting as
SECTION.NAME, as in print.border. The configuration file holds each section
as a map of names and values:
  %[2]s%[3]s

%[4]sEnvironment variables:
Usage:
  NAME=VALUE [NAME=VALUE] %[1]s ...

%[5]s
`
