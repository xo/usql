package text

import (
	"errors"
)

var (
	// ErrNotConnected is the not connected error.
	ErrNotConnected = errors.New(`not connected`)
	// ErrNoSuchFileOrDirectory is the no such file or directory error.
	ErrNoSuchFileOrDirectory = errors.New(`no such file or directory`)
	// ErrCannotIncludeDirectories is the cannot include directories error.
	ErrCannotIncludeDirectories = errors.New(`cannot include directories`)
	// ErrMissingDSN is the missing dsn error.
	ErrMissingDSN = errors.New(`missing dsn`)
	// ErrNoPreviousTransactionExists is the no previous transaction exists error.
	ErrNoPreviousTransactionExists = errors.New(`no previous transaction exists`)
	// ErrPreviousTransactionExists is the previous transaction exists error.
	ErrPreviousTransactionExists = errors.New(`previous transaction exists`)
	// ErrPasswordAttemptsExhausted is the exhausted password attempts error.
	ErrPasswordAttemptsExhausted = errors.New(`password attempts exhausted`)
	// ErrSingleTransactionCannotBeUsedWithInteractiveMode is the single transaction cannot be used with interactive mode error.
	ErrSingleTransactionCannotBeUsedWithInteractiveMode = errors.New(`--single-transaction cannot be used with interactive mode`)
	// ErrDumpWithCommands is the error for --dump with -c or -f.
	ErrDumpWithCommands = errors.New(`--dump cannot be used with -c or -f`)
	// ErrDumpWithSingleTransaction is the error for --dump with
	// --single-transaction.
	ErrDumpWithSingleTransaction = errors.New(`--dump cannot be used with --single-transaction`)
	// ErrDumpOptionWithoutDump is the error for an option of --dump without
	// --dump.
	ErrDumpOptionWithoutDump = errors.New(`the options of a dump need --dump`)
	// ErrNoEditorDefined is the no editor defined error.
	ErrNoEditorDefined = errors.New(`no editor defined`)
	// ErrUnknownCommand is the unknown command error.
	ErrUnknownCommand = errors.New(`unknown command`)
	// ErrMissingRequiredArgument is the missing required argument error.
	ErrMissingRequiredArgument = errors.New(`missing required argument`)
	// ErrDriverNotAvailable is the driver not available error.
	ErrDriverNotAvailable = errors.New(`driver not available`)
	// ErrPasswordNotSupportedByDriver is the password not supported by driver error.
	ErrPasswordNotSupportedByDriver = errors.New(`\password not supported by driver`)
	// ErrUnterminatedQuotedString is the unterminated quoted string error.
	ErrUnterminatedQuotedString = errors.New(`unterminated quoted string`)
	// ErrNoShellAvailable is the no SHELL available error.
	ErrNoShellAvailable = errors.New(`no SHELL available`)
	// ErrShellArgLineEnd is the error for a variable written as :'name' in a
	// command between backticks, when its value holds a line feed or a
	// carriage return, which the shell cannot take in a quoted word. The
	// words are psql's.
	ErrShellArgLineEnd = errors.New(`shell command argument contains a newline or carriage return`)
	// ErrNotInteractive is the not interactive error.
	ErrNotInteractive = errors.New(`not interactive`)
	// ErrInvalidType is the invalid type error.
	ErrInvalidType = errors.New(`invalid -TYPE: TYPE must be password, string, int, uint, float, or bool`)
	// ErrInvalidIdentifier is the invalid identifier error.
	ErrInvalidIdentifier = errors.New(`invalid identifier`)
	// ErrInvalidValue is the invalid value error.
	ErrInvalidValue = errors.New(`invalid value`)
	// ErrTooManyRows is the too many rows error.
	ErrTooManyRows = errors.New(`too many rows`)
	// ErrNoRowsGset is the error for \gset with a query that returns no
	// rows, as psql words it.
	ErrNoRowsGset = errors.New(`no rows returned for \gset`)
	// ErrInvalidFormatType is the invalid format type error.
	ErrInvalidFormatType = errors.New(`\pset: allowed formats are unaligned, aligned, wrapped, html, asciidoc, latex, latex-longtable, troff-ms, json, csv, vertical, markdown`)
	// ErrInvalidFormatPagerType is the invalid format pager error.
	ErrInvalidFormatPagerType = errors.New(`\pset: allowed pager values are on, off, always`)
	// ErrInvalidFormatExpandedType is the invalid format expanded error.
	ErrInvalidFormatExpandedType = errors.New(`\pset: allowed expanded values are on, off, auto`)
	// ErrInvalidFormatLineStyle is the invalid format line style error.
	ErrInvalidFormatLineStyle = errors.New(`\pset: allowed line styles are ascii, old-ascii, unicode`)
	// ErrInvalidFormatBorderLineStyle is the invalid format border line style error.
	ErrInvalidFormatBorderLineStyle = errors.New(`\pset: allowed Unicode border line styles are single, double`)
	// ErrInvalidTimezoneLocation is the invalid timezone location error.
	ErrInvalidTimezoneLocation = errors.New(`\pset: invalid timezone location`)
	// ErrGraphicsNotSupported is the graphics not supported error.
	ErrGraphicsNotSupported = errors.New(`\chart: graphics not supported in terminal`)
	// ErrChartsNotSupported is the charts not built in error.
	ErrChartsNotSupported = errors.New(`\chart: this build of usql has no chart renderer (its build tags left out charts)`)
	// ErrNoNumericColumns is the no numeric columns error.
	ErrNoNumericColumns = errors.New(`\chart: no numeric columns found`)
	// ErrERDGraphicsNotSupported is the error of \erd when the terminal
	// cannot draw an image and no file is given.
	ErrERDGraphicsNotSupported = errors.New(`\erd: graphics not supported in terminal`)
	// ErrERDNotSupported is the error of \erd that draws a diagram in a
	// build with no chart renderer.
	ErrERDNotSupported = errors.New(`\erd: this build of usql has no chart renderer (its build tags left out charts), but \erd source writes the source of the diagram`)
	// ErrInvalidQuotedString is the invalid quoted string error.
	ErrInvalidQuotedString = errors.New(`invalid quoted string`)
	// ErrInvalidFormatOption is the invalid format option error.
	ErrInvalidFormatOption = errors.New(`invalid format option`)
	// ErrInvalidWatchDuration is the invalid watch duration error.
	ErrInvalidWatchDuration = errors.New(`invalid watch duration`)
	// ErrUnableToNormalizeURL is the unable to normalize URL error.
	ErrUnableToNormalizeURL = errors.New(`unable to normalize URL`)
	// ErrInvalidIsolationLevel is the invalid isolation level error.
	ErrInvalidIsolationLevel = errors.New(`invalid isolation level`)
	// ErrReadOnlyNotSupported is the error of \begin -read-only with a
	// driver that cannot begin a read-only transaction.
	ErrReadOnlyNotSupported = errors.New(`read-only transaction not supported by driver`)
	// ErrNotSupported is the not supported error.
	ErrNotSupported = errors.New(`not supported`)
	// ErrWrongNumberOfArguments is the wrong number of arguments error.
	ErrWrongNumberOfArguments = errors.New(`wrong number of arguments`)
	// ErrUnknownFileType is the unknown file type error.
	ErrUnknownFileType = errors.New(`unknown file type`)
	// ErrRestricted is the error for a meta command in restricted mode.
	ErrRestricted = errors.New(`backslash commands are restricted: only \unrestrict is allowed`)
	// ErrNotRestricted is the error for \unrestrict outside restricted mode.
	ErrNotRestricted = errors.New(`not currently in restricted mode`)
	// ErrWrongRestrictKey is the error for \unrestrict with another key.
	ErrWrongRestrictKey = errors.New(`wrong key`)
	// ErrNoPasswordEntered is the error when the input ends before a
	// password is entered.
	ErrNoPasswordEntered = errors.New(`no password entered`)
	// ErrPasswordForward is the error when a password is asked for a URL that
	// dbfwd opens, which reads the password where the database runs.
	ErrPasswordForward = errors.New(`a forwarded connection reads its password where the database runs, so -W does not apply`)
	// ErrNamedConnectionIsNotAURL is the named connection is not a url error.
	ErrNamedConnectionIsNotAURL = errors.New(`named connection is not a url`)
	// ErrConfigNotAMap is the error of a section of the configuration file
	// that is not a map.
	// ErrInvalidXheaderWidth is the error of a value of xheader_width that
	// psql refuses.
	ErrInvalidXheaderWidth = errors.New(`allowed xheader_width values are "full" (default), "column", "page", or a number specifying the exact width`)
	ErrConfigNotAMap       = errors.New(`not a map of names and values`)
	// ErrConfigNotAValue is the error of a setting of the configuration file
	// that is a list or a map.
	ErrConfigNotAValue = errors.New(`not a value: a setting takes a string, a number or a Boolean`)
	// ErrAliasConfigOnly is the error of setting an alias other than in the
	// configuration file.
	ErrAliasConfigOnly = errors.New(`only the configuration file sets an alias`)
	// ErrAliasTooDeep is the error of aliases that run each other too many
	// times.
	ErrAliasTooDeep = errors.New(`aliases run each other too many times`)
	// ErrIfEscaped is the error when Ctrl-C at a terminal leaves the innermost
	// \if block, as in psql.
	ErrIfEscaped = errors.New(`\if: escaped`)
	// ErrElifNoMatchingIf is the error of an \elif outside an \if block.
	ErrElifNoMatchingIf = errors.New(`\elif: no matching \if`)
	// ErrElseNoMatchingIf is the error of an \else outside an \if block.
	ErrElseNoMatchingIf = errors.New(`\else: no matching \if`)
	// ErrEndIfNoMatchingIf is the error of an \endif outside an \if block.
	ErrEndIfNoMatchingIf = errors.New(`\endif: no matching \if`)
	// ErrElifAfterElse is the error of an \elif after the \else of its block.
	ErrElifAfterElse = errors.New(`\elif: cannot occur after \else`)
	// ErrElseAfterElse is the error of a second \else in a block.
	ErrElseAfterElse = errors.New(`\else: cannot occur after \else`)
	// ErrUnclosedIf is the error of an input that ends inside an \if block.
	ErrUnclosedIf = errors.New(`reached EOF without finding closing \endif(s)`)
)
