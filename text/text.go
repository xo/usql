// Package text contains the text (and eventually translations) for the usql
// application.
package text

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"io"
	"regexp"
	"strings"

	"github.com/xo/ox"
)

// init gives CommandVersion the version of the module in the build info, when
// the build sets no version and the build info has one. So usql built with go
// install, or with go build in a checkout of git, knows its version. A version
// that -ldflags -X sets wins, and go run keeps the placeholder. It runs in
// this package, before any package that imports text reads CommandVersion,
// such as env for the variable VERSION.
func init() {
	if CommandVersion != ox.DefaultVersionPlaceholder {
		return
	}
	if v := ox.BuildVersion(); v != "(devel)" {
		CommandVersion = strings.TrimPrefix(v, "v")
	}
}

// Various usql text bits.
var (
	CommandName               = `usql`
	CommandVersion            = `0.0.0-dev`
	HistoryNotSaved           = `warning: the history is not saved: %v`
	ConfigName                = "config"
	ConfigDirNotCreated       = `warning: the configuration directory %s was not created: %v`
	ConfigInitMoved           = `the configuration file no longer runs a script: move it to %s`
	ConfigUseFullName         = `%s names no section: use %s`
	ConfigUnknownName         = `unknown configuration name: %s`
	ConfigUnknownSection      = `unknown configuration section: %s`
	ConfigNeedsName           = `%s is a section: name a setting in it, as %[1]s.NAME`
	ConfigMoveTo              = `move it to %s`
	ConfigNotSet              = `%s is not set`
	DumpOptionNeedsValue      = `-%s needs a value: %s`
	StylesTitle               = `Syntax highlighting styles:`
	StylesCurrent             = "The style in use is %s.\nChange it with \\config editor.style NAME."
	ConfigNotAList            = `%s takes one value, not a list`
	ConfigStylesNeedsName     = `%s is a map: set one style with %[1]s.NAME`
	InvalidEnvName            = `invalid name of an environment variable: %q`
	AliasRuns                 = `runs %s`
	AliasIsACommand           = `\%s is a meta command of ` + CommandName + `, so an alias cannot take the name`
	Banner                    = `the universal command-line interface for SQL databases`
	CommandHelpHint           = `hint: try "` + CommandName + ` --help" for more information.`
	GoInstallHint             = "\nthis build of usql leaves out the %s driver. try:\n\n  go install github.com/xo/usql@%s\n\n"
	GoInstallOptInHint        = "\nthe %s driver is opt-in: only a build of usql that names its tag includes it. try:\n\n  go install -tags %s github.com/xo/usql@%s\n\n"
	NotConnected              = `(not connected)`
	HelpPrefix                = `help`
	QuitPrefix                = `quit`
	ExitPrefix                = `exit`
	WelcomeDesc               = `Type "` + HelpPrefix + `" for help.`
	QueryBufferEmpty          = `Query buffer is empty.`
	QueryBufferReset          = `Query buffer reset (cleared).`
	ConnectionReset           = `The connection to the server was lost. A new connection is open, and the settings of the session are gone.`
	InvalidCommand            = `Invalid command \%s. Try \? for help.`
	ExtraArgumentIgnored      = `\%s: extra argument %q ignored`
	MissingRequiredArg        = `\%s: missing required argument`
	Copyright                 = CommandName + ", " + Banner + ".\n\n" + License
	RowCount                  = `(%d rows)`
	AvailableDrivers          = `Available Drivers:`
	ConnInfo                  = `Connected with driver %s (%s)`
	ForwardInfo               = `Forwarded to %s`
	ForwardLost               = `%w (\c starts it again)`
	GdescNoColumns            = `The command has no result, or the result has no columns.`
	WithArgumentTypes         = `with argument types`
	NoPreviousError           = `There is no previous error.`
	HistoryWritten            = `Wrote history to file "%s".`
	HistoryInvalidCount       = `\%s: %q is not a count`
	KubernetesTitle           = `List of Kubernetes databases in %s`
	KubernetesNotFound        = `Did not find any Kubernetes databases in %s.`
	KubernetesSkipped         = `note: skipped %s in %s: %s`
	KubernetesAllForbidden    = `%w (\k without -A lists the current namespace)`
	KubernetesMissingValue    = `\k: %s needs a value`
	KubernetesAllAndNamespace = `\k: -A lists every namespace, and -n names %s`
	KubernetesExtraArgument   = `\k: extra argument %q: the scope is %q`
	EnterPassword             = `Enter password: `
	EnterPreviousPassword     = `Enter previous password: `
	PasswordsDoNotMatch       = `Passwords do not match, trying again ...`
	NewPassword               = `Enter new password: `
	ConfirmPassword           = `Confirm password: `
	PasswordChangeFailed      = `\password for %q failed: %w`
	PasswordCommandTimeout    = `the password command %q did not end in %v, so it was stopped`
	PasswordCommandFailed     = `the password command %q did not run: %w`
	PasswordCommandUnusable   = `the password command %q gave a password that the URL cannot hold`
	CouldNotSetVariable       = `could not set variable %q`
	FileDoesNotExist          = `%s does not exist: to create it, name its driver, as in %s:%s`
	ChartParseFailed          = `\chart: invalid argument for %q: %v`
	ChartMissingValue         = `\chart: option %q has no value: \chart help lists the options`
	ChartUnknownOption        = `\chart: unknown option %q: \chart help lists the options`
	ChartUnknownType          = `\chart: unknown type %q: the types are %s`
	ChartOptionNotUsed        = `\chart: %q cannot be used with type=%s, which takes %s`
	ChartUnknownColumn        = `\chart: %s=%s: no column %q: the columns are %s`
	ChartNeedsColumns         = `\chart: type=%s needs %s: name them, as in x=NAME: the columns are %s`
	ChartNotNumber            = `\chart: %s needs numbers, and column %q holds %q`
	ChartDuplicateCell        = `\chart: type=heatmap needs one row for each cell, and more than one has %s %q and %s %q: group the rows in the query`
	ChartBadPrices            = `\chart: type=candlestick: the row with %s %q has a price that is not between low and high`
	ChartWritten              = `Wrote chart to file "%s".`
	ChartSpecConflict         = `\chart: %q cannot be used with "spec"`
	ChartSpecNotLocal         = `\chart: spec %q is not a file name in charts.path`
	ChartSpecNotFound         = `\chart: no spec %q in charts.path: tried %s`
	ChartSpecReadFailed       = `\chart: reading spec %s: %w`
	ChartSpecInvalid          = `\chart: spec %s is not a Vega-Lite spec: %w`
	ChartSpecFillFailed       = `\chart: filling spec %s: %w`
	ERDParseFailed            = `\erd: invalid argument for %q: %v`
	ERDUnknownOption          = `\erd: unknown option %q: \erd help lists the options`
	ERDMissingValue           = `\erd: option %q has no value: \erd help lists the options`
	ERDNoSchema               = `\erd: no schema %q`
	ERDNoTables               = `\erd: schema %q has no tables`
	ERDNoTablesInDatabase     = `\erd: the database has no tables`
	ERDWritten                = `Wrote diagram to file "%s".`
	CommandIgnoredUseEndIf    = `\%s command ignored; use \endif or Ctrl-C to exit current \if block`
	QueryIgnoredUseEndIf      = `query ignored; use \endif or Ctrl-C to exit current \if block`
	UnrecognizedValueForCond  = `unrecognized value %q for "\%s expression": Boolean expected`

	HelpDesc          string
	HelpDescShort     = `Use \? for help or press control-C to clear the input buffer.`
	HelpBanner        = `You are using ` + CommandName + ", " + Banner + `.`
	HelpCommandPrefix = `Type:  `
	HelpCommands      = [][]string{
		{`copyright`, `for distribution terms`},
		//{`h`, `for help with SQL commands`},
		{`?`, `for help with ` + CommandName + ` commands`},
		{`g`, `or terminate with semicolon to execute query`},
		{`q`, `to quit`},
	}
	QuitDesc                = `Use \q to quit.`
	UnknownFormatFieldName  = `unknown option: %s`
	UnknownSetting          = `unknown setting: %s`
	SettingIs               = `%s is %s`
	IsASetting              = `%s is a setting of %s, so it is not a variable: use \uset %s`
	FormatFieldInvalid      = `unrecognized value %q for "%s"`
	FormatFieldInvalidValue = `unrecognized value %q for "%s": %s expected`
	FormatFieldNameSetMap   = map[string]string{
		`border`:                   `Border style is %d.`,
		`columns`:                  `Target width is %d.`,
		`expanded`:                 `Expanded display is %s.`,
		`expanded_auto`:            `Expanded display is used automatically.`,
		`fieldsep`:                 `Field separator is %q.`,
		`fieldsep_zero`:            `Field separator is zero byte.`,
		`footer`:                   `Default footer is %s.`,
		`format`:                   `Output format is %s.`,
		`header_align`:             `Header alignment is %s.`,
		`json_indent`:              `JSON indent is %d.`,
		`linestyle`:                `Line style is %s.`,
		`locale`:                   `Locale is %q.`,
		`null`:                     `Null display is %q.`,
		`numericlocale`:            `Locale-adjusted numeric output is %s.`,
		`pager`:                    `Pager usage is %s.`,
		`pager_min_lines`:          `Pager won't be used for less than %d line(s).`,
		`recordsep`:                `Record separator is %q.`,
		`recordsep_zero`:           `Record separator is zero byte.`,
		`tableattr`:                `Table attributes are %q.`,
		`time`:                     `Time display is %s.`,
		`timezone`:                 `Time zone is %q.`,
		`title`:                    `Title is %q.`,
		`tuples_only`:              `Tuples only is %s.`,
		`unicode_border_linestyle`: `Unicode border line style is %q.`,
		`unicode_column_linestyle`: `Unicode column line style is %q.`,
		`unicode_header_linestyle`: `Unicode header line style is %q.`,
		`xheader_width`:            `Expanded header width is %q.`,
		`xheader_width_n`:          `Expanded header width is %d.`,
	}
	FormatFieldNameUnsetMap = map[string]string{
		`tableattr`: `Table attributes unset.`,
		`time`:      `Time display is unset. Each date and time prints as psql prints its type.`,
		`timezone`:  `Time zone is unset.`,
		`title`:     `Title is unset.`,
	}
	TimingSet                 = `Timing is %s.`
	TimingDesc                = `Time: %0.3f ms`
	InvalidValue              = `invalid -%s value %q: %s`
	NotSupportedByDriver      = `%s not supported by %s driver`
	RelationNotFound          = `Did not find any relation named "%s".`
	NoRelationsFound          = `Did not find any relations.`
	NoneFound                 = `Did not find any %s.`
	NoneFoundNamed            = `Did not find any %s named "%s".`
	NoRoleSettingsFound       = `Did not find any settings for role "%s" and database "%s".`
	NoRoleSettingsFoundRole   = `Did not find any settings for role "%s".`
	NoRoleSettingsFoundAny    = `Did not find any settings.`
	PublicationNotFound       = `Did not find any publication named "%s".`
	NoPublicationsFound       = `Did not find any publications.`
	ListOfRelations           = `List of relations`
	ListOfFunctions           = `List of functions`
	ListOfAggregates          = `List of aggregate functions`
	ListOfDatabases           = `List of databases`
	ListOfSchemas             = `List of schemas`
	ColumnStats               = `Column stats`
	AccessPrivileges          = `Access privileges`
	ListOfTypes               = `List of data types`
	ListOfDomains             = `List of domains`
	ListOfOperators           = `List of operators`
	ListOfCasts               = `List of casts`
	ListOfLanguages           = `List of languages`
	ListOfRoles               = `List of roles`
	ListOfRoleSettings        = `List of settings`
	ListOfRoleGrants          = `List of role grants`
	DefaultAccessPrivileges   = `Default access privileges`
	ListOfTablespaces         = `List of tablespaces`
	ListOfAccessMethods       = `List of access methods`
	ListOfCollations          = `List of collations`
	ListOfConversions         = `List of conversions`
	LargeObjects              = `Large objects`
	ListOfSettings            = `List of configuration parameters`
	ListOfNonDefaultSettings  = `List of non-default configuration parameters`
	TSParser                  = `Text search parser "%s"`
	TSParserTokenTypes        = `Token types for parser "%s"`
	ObjectDescriptions        = `Object descriptions`
	ListOfEventTriggers       = `List of event triggers`
	ListOfExtendedStats       = `List of extended statistics`
	ListOfForeignDataWrappers = `List of foreign-data wrappers`
	ListOfForeignServers      = `List of foreign servers`
	ListOfUserMappings        = `List of user mappings`
	ListOfForeignTables       = `List of foreign tables`
	ListOfPartitionedRels     = `List of partitioned relations`
	ListOfPartitionedTables   = `List of partitioned tables`
	ListOfPartitionedIndexes  = `List of partitioned indexes`
	ListOfPublications        = `List of publications`
	Publication               = `Publication %s`
	ListOfSubscriptions       = `List of subscriptions`
	ListOfTSConfigs           = `List of text search configurations`
	ListOfTSParsers           = `List of text search parsers`
	ListOfTSDictionaries      = `List of text search dictionaries`
	ListOfTSTemplates         = `List of text search templates`
	ListOfOperatorClasses     = `List of operator classes`
	ListOfOperatorFamilies    = `List of operator families`
	ListOfFamilyOperators     = `List of operators of operator families`
	ListOfFamilyFunctions     = `List of support functions of operator families`
	ListOfExtensions          = `List of installed extensions`
	ObjectsInExtension        = `Objects in extension %s`
	RelationDoesNotExist      = `relation "%s" does not exist`
	MoreThanOneView           = `more than one view named "%s"`
	NoChanges                 = `No changes`
	FunctionNotFound          = `function "%s" does not exist`
	MoreThanOneFunction       = `more than one function named "%s"`
	FunctionHasNoDefinition   = `function "%s" has no definition`
	TSConfig                  = `Text search configuration "%s"`
	TSConfigParser            = `Parser: "%s"`
	InvalidOption             = `invalid option %q`
	NotificationReceived      = `Asynchronous notification %q %sreceived from server process with PID %d.`
	NotificationPayload       = `with payload %q `
	UnknownShortAlias         = `(unk)`
	ChartsPathDoesNotExist    = `warning: charts.path %q does not exist`
	ChartsPathIsNotADirectory = `warning: charts.path %q is not a directory`
	ChartUsage                = `\chart: create and display charts from SQL data
usage: \chart [opts]

available options:

help
type     [name]        bar, line, area, scatter, histogram, heatmap, boxplot
                       or candlestick
title    [title]       chart title
subtitle [subtitle]    chart subtitle
size     NxN           chart size (width x height)
bg       [color]       chart background color
prec     [num]         data decimal precision
zero     [on|off]      label zero on an axis of numbers that crosses it
file     [path]        write chart to file (svg)
source                 write the Vega-Lite spec of the chart, not the image
spec     [name]        draw the Vega-Lite spec in charts.path

columns of the chart:

x        [column]      the column of the x axis
y        [column,...]  the column of the y axis. bar, line and area take more
                       than one
color    [column]      the column that gives the color
value    [column]      heatmap: the column of numbers that the color shows
open, high, low, close, volume
         [column]      candlestick: the prices, and the volume

shape of the chart:

stack    [on|off|share]         bar, area: put the series on top of each other,
                                as values or as shares
orient   [vertical|horizontal]  bar, boxplot: the direction of the bars
bins     [num]                  histogram: the largest number of steps

With no type, a result with a column of labels is a bar chart, and a result of
numbers is a line chart. usql finds a column that no option names from the types
of the columns, and asks for the option when it is not clear.

spec reads the file NAME, NAME.json or NAME.vl.json in the directory of
charts.path. usql sets the data of the spec to the rows of the query, one
object for each row, with the column names as the keys. size, bg and zero
apply only when the spec does not set the same. The options that describe a
chart, such as title, type and x, cannot be used with spec. source writes a
file for spec.`

	// ERDUsage is the help of \erd. Its verb is the default syntax.
	ERDUsage = `\erd: draw an entity relationship diagram of the tables of a schema
usage: \erd [opts]

available options:

help
source                  write the source of the diagram, not the image
syntax   [mermaid|dot]  syntax of the source (default %s)
schema   [name]         schema of the tables (default the current schema)
title    [title]        diagram title
size     NxN            diagram size (width x height)
bg       [color]        diagram background color
file     [path]         write diagram to file (png when the name ends in .png, else svg)

The diagram has a box for each table, with its columns, their types and
their keys. Each foreign key is a line between two tables. The image has the
size of the layout. With size, the diagram is scaled to fit in that size, and
sits in the middle. With source and file, the file holds the source.`

	// CopyIntro is what psql writes when the rows of a COPY ... FROM STDIN
	// are typed at a terminal. The setting prompt3 is the prompt for each
	// row.
	CopyIntro = "Enter data to be copied followed by a newline.\nEnd with a backslash and a period on a line by itself, or an EOF signal."
)

func init() {
	// setup help description
	cmds := make([]string, len(HelpCommands))
	for i, h := range HelpCommands {
		cmds[i] = `\` + h[0] + " " + h[1]
	}
	HelpDesc = HelpBanner +
		"\n" + HelpCommandPrefix +
		strings.Join(cmds, "\n"+strings.Repeat(" ", len(HelpCommandPrefix)))
}

var spaceRE = regexp.MustCompile(`\s+`)

// Command returns the command name without spaces.
var Command = func() string {
	return spaceRE.ReplaceAllString(CommandName, "")
}

// CommandLower returns the lower case command name without spaces.
var CommandLower = func() string {
	return strings.ToLower(Command())
}

// CommandUpper returns the upper case command name without spaces.
var CommandUpper = func() string {
	return strings.ToUpper(Command())
}

// Short returns the command name and banner.
var Short = func() string {
	return Command() + ", " + Banner
}

// UsageString returns the help of the command line, without the banner.
var UsageString = func() string {
	return ""
}

// Usage displays writes the command line options to w, optionally including a
// banner.
func Usage(w io.Writer, banner bool) {
	if banner {
		_, _ = w.Write([]byte(Short() + "\n\n"))
	}
	_, _ = w.Write([]byte(UsageString()))
}

// Logo is the logo.
var Logo image.Image

// LogoPng is the embedded logo.
//
//go:embed logo.png
var LogoPng []byte

func init() {
	var err error
	if Logo, err = png.Decode(bytes.NewReader(LogoPng)); err != nil {
		panic(err)
	}
}
