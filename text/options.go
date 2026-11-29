package text

// The text of the command line: the help, the description of each option, and
// the placeholder of each value. A text that names the program has a %s,
// which takes [CommandName].
var (
	// OptionsSpec is the usage line of the help, after the name of the
	// program.
	OptionsSpec = `[OPTION]... [DSN]`
	// OptionsFooter is the text at the end of the help.
	OptionsFooter = `For more information, type "\?" (for internal commands) or "\help" (for SQL
commands) from within %s, or see https://github.com/xo/usql.`

	// The sections of the help, in the order of psql's help.
	OptionsSectionGeneral     = `General options`
	OptionsSectionInputOutput = `Input and output options`
	OptionsSectionFormat      = `Output format options`
	OptionsSectionConnection  = `Connection options`

	// The placeholders of the values.
	OptionValueCommand   = `COMMAND`
	OptionValueDSN       = `DSN`
	OptionValueFile      = `FILE`
	OptionValueNameValue = `NAME=VALUE`
	OptionValueNameDSN   = `NAME=DSN`
	OptionValueVarArg    = `VAR=ARG`
	OptionValueString    = `STRING`
	OptionValueText      = `TEXT`
	OptionValueDriver    = `DRIVER`
	OptionValuePattern   = `PATTERN`
	OptionValueKey       = `KEY`
	OptionValueFormat    = `FORMAT`
	OptionValueHelp      = `options`

	// General options.
	OptionCommand           = `run only single command (SQL or internal) and exit`
	OptionDBName            = `database url or connection name to connect to`
	OptionFile              = `execute commands from file, then exit`
	OptionList              = `list available databases, then exit`
	OptionSet               = `set script variable NAME to VALUE (see \set command)`
	OptionOption            = `set configuration option NAME (SECTION.NAME) to VALUE (see \config command)`
	OptionUset              = `set setting NAME of %s to VALUE (see \uset command)`
	OptionCset              = `set named connection NAME to DSN (see \cset command)`
	OptionDump              = `write the database as a %s script to standard output or to the file of -o, then exit`
	OptionConfig            = `config file`
	OptionVersion           = `output version information, then exit`
	OptionNoInit            = `do not execute initialization scripts`
	OptionSingleTransaction = `execute as a single transaction (if non-interactive)`
	OptionHelp              = `show this help, then exit`
	OptionHelpCommands      = `list backslash commands, then exit`
	OptionHelpVariables     = `list variables and settings, then exit`

	// Input and output options.
	OptionEchoAll     = `echo all input from script`
	OptionEchoErrors  = `echo failed commands`
	OptionEchoQueries = `echo commands sent to server`
	OptionEchoHidden  = `display queries that internal commands generate`
	OptionOutput      = `send query results to file`
	OptionQuiet       = `run quietly (no messages, only query output)`

	// Output format options.
	OptionNoAlign             = `unaligned table output mode`
	OptionCSV                 = `CSV output mode`
	OptionFieldSeparator      = `field separator for unaligned and CSV output (default "|" and ",")`
	OptionVertical            = `vertical output mode`
	OptionHTML                = `HTML table output mode`
	OptionJSON                = `JSON output mode`
	OptionMarkdown            = `markdown output mode`
	OptionPset                = `set printing option VAR to ARG (see \pset command)`
	OptionRecordSeparator     = `record separator for unaligned and CSV output (default \n)`
	OptionTuplesOnly          = `print rows only`
	OptionTableAttr           = `set HTML table tag attributes (e.g., width, border)`
	OptionExpanded            = `turn on expanded table output`
	OptionFieldSeparatorZero  = `set field separator for unaligned and CSV output to zero byte`
	OptionRecordSeparatorZero = `set record separator for unaligned and CSV output to zero byte`

	// Connection options.
	OptionNoPassword = `never prompt for password`
	OptionPassword   = `force password prompt (should happen automatically)`

	// The options of a dump, which --dump and \dump take.
	OptionDumpFormat        = `write sql, the default, or the schema with no rows as json or yaml`
	OptionDumpTarget        = `write the dump for another database, such as duckdb`
	OptionDumpSchemaOnly    = `dump the schema and no rows`
	OptionDumpDataOnly      = `dump the rows and no schema`
	OptionDumpSchema        = `dump the schemas that match PATTERN`
	OptionDumpExcludeSchema = `do not dump the schemas that match PATTERN`
	OptionDumpTable         = `dump the tables that match PATTERN`
	OptionDumpExcludeTable  = `do not dump the tables that match PATTERN`
	OptionDumpAllowLossy    = `allow a type of the target that holds less than the source type`
	OptionDumpAllowText     = `allow the string type of the target for a type that it does not have`
	OptionDumpRestrictKey   = `the key of the \restrict line of the dump`
)
