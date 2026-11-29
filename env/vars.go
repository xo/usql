package env

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	syslocale "github.com/jeandeaual/go-locale"
	"github.com/xo/terminfo"
	"github.com/xo/transit/styles"
	"github.com/xo/usql/feed"
	"github.com/xo/usql/text"
)

// Variables handles the standard, print, and connection variables.
type Variables struct {
	// vars holds standard variables, which scripts use.
	vars map[string]string
	// uset holds the settings of the application, which \uset sets.
	uset map[string]string
	// prnt holds print variables ("print" is a reserved word).
	prnt map[string]string
	// conn holds connection variables.
	conn map[string][]string
	// passcmd holds the password commands of the named connections of the
	// configuration file.
	passcmd map[string]string
	// charts holds the settings of \chart.
	charts map[string]string
	// env holds the variables that the programs of usql get in their
	// environment, and envUnset the ones that they do not get.
	env      map[string]string
	envUnset map[string]bool
	// aliases holds the meta commands of the user, which only the
	// configuration file sets.
	aliases map[string]string
}

// NewVars creates a set of empty variables.
func NewVars() *Variables {
	return &Variables{
		vars:     make(map[string]string),
		uset:     make(map[string]string),
		prnt:     make(map[string]string),
		conn:     make(map[string][]string),
		passcmd:  make(map[string]string),
		charts:   map[string]string{"path": "charts"},
		env:      make(map[string]string),
		envUnset: make(map[string]bool),
		aliases:  make(map[string]string),
	}
}

// NewDefaultVars creates the variables and the settings with their defaults.
// A default can come from a variable of the environment that is not usql's
// own, such as PAGER, EDITOR and NO_COLOR. The variables of usql, such as
// USQL_PAGER, come later, from ApplyEnviron, so that they win over the
// configuration file.
func NewDefaultVars() *Variables {
	// get NO_COLOR
	noColor := false
	if s, ok := Getenv("NO_COLOR"); ok {
		noColor = s != "0" && s != "false" && s != "off"
	}
	// get color level
	colorLevel, _ := terminfo.ColorLevelFromEnv()
	enableSyntaxHL := "true"
	if noColor || colorLevel < terminfo.ColorLevelBasic {
		enableSyntaxHL = "false"
	}
	// pager
	pagerCmd, ok := Getenv("PAGER")
	pager := "off"
	if !ok {
		for _, s := range []string{"less", "more"} {
			if _, err := exec.LookPath(s); err == nil {
				pagerCmd = s
				break
			}
		}
	}
	if pagerCmd != "" {
		pager = "on"
	}
	// editor
	editorCmd, _ := Getenv("EDITOR", "VISUAL")
	// sslmode
	sslmode, ok := Getenv("SSLMODE")
	if !ok {
		sslmode = "retry"
	}
	// determine locale
	locale := "en-US"
	if s, err := syslocale.GetLocale(); err == nil {
		locale = s
	}
	return newDefaultVars(machine{
		pager:          pagerCmd,
		editor:         editorCmd,
		syntaxHL:       enableSyntaxHL,
		syntaxHLFormat: colorLevel.ChromaFormatterName(),
		sslmode:        sslmode,
		termGraphics:   "none",
		locale:         locale,
		printPager:     pager,
	})
}

// machine holds the defaults that come from the environment of usql or from
// the terminal, and not from usql itself.
type machine struct {
	pager          string
	editor         string
	syntaxHL       string
	syntaxHLFormat string
	sslmode        string
	termGraphics   string
	locale         string
	printPager     string
}

// settings returns the defaults of m by the full names of their settings.
func (m machine) settings() map[string]string {
	return map[string]string{
		SectionUsql + ".pager":            m.pager,
		SectionUsql + ".editor":           m.editor,
		SectionUsql + ".syntax_hl":        m.syntaxHL,
		SectionUsql + ".syntax_hl_format": m.syntaxHLFormat,
		SectionUsql + ".sslmode":          m.sslmode,
		SectionUsql + ".term_graphics":    m.termGraphics,
		SectionPrint + ".locale":          m.locale,
		SectionPrint + ".pager":           m.printPager,
	}
}

// docMachine says where each default of a machine comes from, as the man
// page usqlrc(5) shows it.
var docMachine = machine{
	pager:          `the value of PAGER, or else less or more, the first of them that is installed`,
	editor:         `the value of EDITOR, or else the value of VISUAL`,
	syntaxHL:       `"true", or "false" when the terminal has no color or when NO_COLOR is set to a value other than 0, false or off`,
	syntaxHLFormat: `the color depth of the terminal`,
	sslmode:        `the value of SSLMODE, or else "retry"`,
	termGraphics:   `"none", or at a terminal the value of TERM_GRAPHICS, or else the graphics that the terminal draws`,
	locale:         `the locale of the system, or else "en-US"`,
	printPager:     `"on" when usql.pager names a pager, or else "off"`,
}

// DocDefaults returns the default of each setting of the sections usql,
// print and charts, by its full name, as the man page usqlrc(5) shows it. A
// default that usql holds is quoted, as in "1". A default that comes from the
// environment of usql or from the terminal says where it comes from, so that
// the page is the same on each computer.
func DocDefaults() map[string]string {
	v, described := newDefaultVars(docMachine), docMachine.settings()
	m := make(map[string]string)
	for section, values := range map[string]map[string]string{
		SectionUsql:   v.uset,
		SectionPrint:  v.prnt,
		SectionCharts: v.charts,
	} {
		for name, value := range values {
			full := section + "." + name
			if s, ok := described[full]; ok {
				m[full] = s
			} else {
				m[full] = strconv.Quote(value)
			}
		}
	}
	return m
}

// newDefaultVars creates the variables and the settings with their defaults,
// and with the defaults of m.
func newDefaultVars(m machine) *Variables {
	return &Variables{
		vars: startVars(),
		uset: map[string]string{
			// usql related logic
			"show_host_information": "true",
			"pager":                 m.pager,
			"editor":                m.editor,
			"quiet":                 "off",
			"on_error_stop":         "off",
			"echo":                  "none",
			"echo_hidden":           "off",
			"fetch_count":           "0",
			// prompts
			"prompt1": "%S%N%m%/%R%# ",
			"prompt2": "%S%N%m%/%R%# ",
			"prompt3": ">> ",
			// syntax highlighting variables
			"syntax_hl":             m.syntaxHL,
			"syntax_hl_format":      m.syntaxHLFormat,
			"syntax_hl_style":       "monokai",
			"syntax_hl_override_bg": "true",
			"sslmode":               m.sslmode,
			"term_graphics":         m.termGraphics,
			"encoding":              feed.UTF8,
			"password_command":      "",
		},
		prnt: map[string]string{
			"border":                   "1",
			"columns":                  "0",
			"csv_fieldsep":             ",",
			"expanded":                 "off",
			"fieldsep":                 "|",
			"fieldsep_zero":            "off",
			"footer":                   "on",
			"format":                   "aligned",
			"header_align":             "center",
			"json_indent":              "0",
			"linestyle":                "ascii",
			"locale":                   m.locale,
			"null":                     "",
			"numericlocale":            "off",
			"pager_min_lines":          "0",
			"pager":                    m.printPager,
			"recordsep":                "\n",
			"recordsep_zero":           "off",
			"tableattr":                "",
			"time":                     "",
			"timezone":                 "",
			"title":                    "",
			"tuples_only":              "off",
			"unicode_border_linestyle": "single",
			"unicode_column_linestyle": "single",
			"unicode_header_linestyle": "single",
			"xheader_width":            "full",
		},
		conn:     make(map[string][]string),
		passcmd:  make(map[string]string),
		charts:   map[string]string{"path": "charts"},
		env:      make(map[string]string),
		envUnset: make(map[string]bool),
		aliases:  make(map[string]string),
	}
}

// ApplyEnviron sets the settings that the variables of usql's own
// environment give, such as USQL_PAGER. They apply after the configuration
// file and before the command line. A setting that a variable cannot take is
// an error, and the other variables still apply.
func (v *Variables) ApplyEnviron() error {
	var errs []error
	for _, s := range []struct {
		env, name string
	}{
		{"SHOW_HOST_INFORMATION", "show_host_information"},
		{"PAGER", "pager"},
		{"EDITOR", "editor"},
		{"SSLMODE", "sslmode"},
	} {
		value, ok := Getenv(text.CommandUpper() + "_" + s.env)
		if !ok || s.name == "show_host_information" && value == "" {
			continue
		}
		prev := v.uset[s.name]
		if err := v.SetSetting(s.name, value); err != nil {
			errs = append(errs, fmt.Errorf("%s_%s: %w", text.CommandUpper(), s.env, err))
			continue
		}
		// the pager is on when there is a pager to run, as it is for PAGER
		switch {
		case s.name != "pager":
		case value == "":
			v.prnt["pager"] = "off"
		case prev == "" && v.prnt["pager"] == "off":
			v.prnt["pager"] = "on"
		}
	}
	return errors.Join(errs...)
}

// Vars returns a copy of the standard variables.
func (v *Variables) Vars() map[string]string {
	return maps.Clone(v.vars)
}

// Print returns a copy of the print variables.
func (v *Variables) Print() map[string]string {
	return maps.Clone(v.prnt)
}

// Conn returns a copy of the connection variables.
func (v *Variables) Conn() map[string][]string {
	return maps.Clone(v.conn)
}

// Get retrieves a standard variable.
func (v *Variables) Get(name string) (string, bool) {
	value, ok := v.vars[name]
	return value, ok
}

// Set sets a standard variable. A setting of the application is not a
// variable, and is set with SetSetting.
func (v *Variables) Set(name, value string) error {
	if err := ValidIdentifier(name); err != nil {
		return err
	}
	if setting, ok := v.settingOf(name); ok {
		return fmt.Errorf(text.IsASetting, name, text.CommandName, setting)
	}
	v.vars[name] = value
	return nil
}

// Unset unsets a standard variable.
func (v *Variables) Unset(name string) error {
	if err := ValidIdentifier(name); err != nil {
		return err
	}
	if setting, ok := v.settingOf(name); ok {
		return fmt.Errorf(text.IsASetting, name, text.CommandName, setting)
	}
	delete(v.vars, name)
	return nil
}

// settingOf returns the setting of the application that name names as a
// variable. That is the setting itself, as pager, or the setting in upper
// case, as psql names its variables, such as ON_ERROR_STOP.
func (v *Variables) settingOf(name string) (string, bool) {
	if _, ok := v.uset[name]; ok {
		return name, true
	}
	if lower := strings.ToLower(name); lower != name && strings.ToUpper(name) == name {
		if _, ok := v.uset[lower]; ok {
			return lower, true
		}
	}
	return "", false
}

// Setting returns a setting of the application.
func (v *Variables) Setting(name string) (string, bool) {
	value, ok := v.uset[name]
	return value, ok
}

// Settings returns a copy of the settings of the application.
func (v *Variables) Settings() map[string]string {
	return maps.Clone(v.uset)
}

// SetSetting sets a setting of the application, which must exist, and reads
// the value as the setting takes it: on or off for a switch, and any text for
// the others.
func (v *Variables) SetSetting(name, value string) error {
	if _, ok := v.uset[name]; !ok {
		return fmt.Errorf(text.UnknownSetting, name)
	}
	switch name {
	case "on_error_stop", "quiet":
		if value == "" {
			value = "on"
		} else {
			var err error
			if value, err = ParseBool(value, name); err != nil {
				return err
			}
		}
	case "echo":
		// psql's ECHO, whose value psql reads in any case
		value = strings.ToLower(value)
		if !slices.Contains(echoValues, value) {
			return fmt.Errorf(text.FormatFieldInvalidValue, value, name, strings.Join(echoValues, ", "))
		}
	case "echo_hidden":
		if value == "" {
			value = "on"
		} else {
			var err error
			if value, err = ParseKeywordBool(value, name, "noexec"); err != nil {
				return err
			}
		}
	case "fetch_count":
		// psql's FETCH_COUNT: 0 shows a result at once, and a number shows
		// it in groups of that many rows
		if value == "" {
			value = "0"
		}
		i, err := strconv.Atoi(value)
		if err != nil || i < 0 {
			return fmt.Errorf(text.FormatFieldInvalidValue, value, name, "a number of rows")
		}
		value = strconv.Itoa(i)
	case "encoding":
		var err error
		if value, err = feed.Encoding(value); err != nil {
			return err
		}
	case "syntax_hl_style":
		if _, ok := styles.Get(value); !ok {
			return fmt.Errorf(text.UnknownStyle, value)
		}
	case "syntax_hl_format":
		if !slices.Contains(syntaxFormats, value) {
			return fmt.Errorf(text.UnknownFormatter, value, strings.Join(syntaxFormats, ", "))
		}
	case "show_host_information", "syntax_hl", "syntax_hl_override_bg":
		b, err := ParseBool(value, name)
		if err != nil {
			return err
		}
		value = "false"
		if b == "on" {
			value = "true"
		}
	}
	v.uset[name] = value
	return nil
}

// echoValues are the values of the setting echo, as psql's ECHO takes them.
var echoValues = []string{"none", "errors", "queries", "all"}

// startVars returns the variables that usql sets when it starts, as psql
// does: the version of usql, and the last error, which is none yet.
func startVars() map[string]string {
	return map[string]string{
		"VERSION":             fmt.Sprintf("%s %s on %s/%s, compiled by %s", text.CommandName, text.CommandVersion, runtime.GOOS, runtime.GOARCH, runtime.Version()),
		"VERSION_NAME":        text.CommandVersion,
		"VERSION_NUM":         strconv.Itoa(versionNum(text.CommandVersion)),
		"LAST_ERROR_MESSAGE":  "",
		"LAST_ERROR_SQLSTATE": "00000",
	}
}

// versionNum returns a version such as 0.21.3 as a number, as psql's
// VERSION_NUM gives 9.6.2 as 90602: the major version times 10000, plus the
// minor version times 100, plus the patch. Text after a '-' or a '+', as in
// 0.0.0-dev, is left out, and a part that is not a number counts as 0.
func versionNum(version string) int {
	version = strings.TrimPrefix(version, "v")
	if i := strings.IndexAny(version, "-+"); i != -1 {
		version = version[:i]
	}
	n := 0
	parts := strings.SplitN(version, ".", 3)
	for i, mul := range []int{10000, 100, 1} {
		if i < len(parts) {
			v, _ := strconv.Atoi(parts[i])
			n += v * mul
		}
	}
	return n
}

// syntaxFormats are the values of syntax_hl_format. They are the names of the
// formatters of Chroma, which usql used before, and each one names a color depth.
var syntaxFormats = []string{"noop", "terminal", "terminal256", "terminal16m"}

// Dump dumps the standard variables to w.
func (v *Variables) Dump(w io.Writer) error {
	for _, k := range slices.Sorted(maps.Keys(v.vars)) {
		_, _ = fmt.Fprintln(w, k, "=", Quote(v.vars[k]))
	}
	return nil
}

// DumpSettings dumps the settings of the application to w, as a table of names
// and values, as DumpPrint does.
func (v *Variables) DumpSettings(w io.Writer) error {
	width, keys := 0, maps.Keys(v.uset)
	for k := range keys {
		width = max(len(k), width)
	}
	for _, k := range slices.Sorted(keys) {
		fmt.Fprintf(w, "%-*s %s\n", width, k, v.settingText(k))
	}
	return nil
}

// DumpPrint dumps the print variables to w.
func (v *Variables) DumpPrint(w io.Writer) error {
	width, keys := 0, maps.Keys(v.prnt)
	for k := range keys {
		width = max(len(k), width)
	}
	for _, k := range slices.Sorted(keys) {
		fmt.Fprintf(w, "%-*s %s\n", width, k, v.printText(k))
	}
	return nil
}

// DumpConn dumps the connection variables to w, as a table of names and
// values, as DumpPrint does. The password of a URL is written as xxxxx, as
// \conninfo writes it.
func (v *Variables) DumpConn(w io.Writer) error {
	return v.dump(w, false, false, SectionConnections)
}

// SettingText returns the value of a setting as it is shown: text that can
// hold spaces is quoted.
func (v *Variables) SettingText(name string) string {
	return v.settingText(name)
}

func (v *Variables) settingText(name string) string {
	val := v.uset[name]
	switch name {
	case "editor", "pager", "password_command", "prompt1", "prompt2", "prompt3":
		return strconv.QuoteToASCII(val)
	}
	return val
}

// SetPrint sets a print variable.
func (v *Variables) SetPrint(name, value string) (string, error) {
	if _, ok := v.prnt[name]; !ok {
		return "", fmt.Errorf(text.UnknownFormatFieldName, name)
	}
	switch name {
	case "border", "columns", "pager_min_lines":
		i, _ := strconv.Atoi(value)
		v.prnt[name] = fmt.Sprintf("%d", i)
	case "json_indent":
		// on is two spaces, off is compact, and a number is that many spaces
		switch i, err := strconv.Atoi(value); {
		case value == "on":
			v.prnt[name] = "2"
		case value == "off":
			v.prnt[name] = "0"
		case err != nil || i < 0:
			return "", fmt.Errorf(text.FormatFieldInvalidValue, value, name, "a number of spaces, on or off")
		default:
			v.prnt[name] = strconv.Itoa(i)
		}
	case "pager":
		s, err := ParseKeywordBool(value, name, "always")
		if err != nil {
			return "", text.ErrInvalidFormatPagerType
		}
		v.prnt[name] = s
	case "expanded":
		s, err := ParseKeywordBool(value, name, "auto")
		if err != nil {
			return "", text.ErrInvalidFormatExpandedType
		}
		v.prnt[name] = s
	case "fieldsep_zero", "footer", "numericlocale", "recordsep_zero", "tuples_only":
		s, err := ParseBool(value, name)
		if err != nil {
			return "", err
		}
		v.prnt[name] = s
	case "format":
		if !slices.Contains(formats, value) {
			return "", text.ErrInvalidFormatType
		}
		v.prnt[name] = value
	case "header_align":
		// psql centers the names of the columns, and has no such variable
		switch value {
		case "center", "left", "right", "column":
			v.prnt[name] = value
		default:
			return "", fmt.Errorf(text.FormatFieldInvalidValue, value, name, "center, left, right or column")
		}
	case "linestyle":
		if !linestlyeRE.MatchString(value) {
			return "", text.ErrInvalidFormatLineStyle
		}
		v.prnt[name] = value
	case "csv_fieldsep", "fieldsep", "null", "recordsep", "tableattr", "time", "title", "locale":
		v.prnt[name] = value
	case "timezone":
		if _, err := time.LoadLocation(value); err != nil {
			return "", text.ErrInvalidTimezoneLocation
		}
		v.prnt[name] = value
	case "unicode_border_linestyle", "unicode_column_linestyle", "unicode_header_linestyle":
		if !borderRE.MatchString(value) {
			return "", text.ErrInvalidFormatBorderLineStyle
		}
		v.prnt[name] = value
	case "xheader_width":
		s, err := XheaderWidth(value)
		if err != nil {
			return "", err
		}
		v.prnt[name] = s
	default:
		panic(fmt.Sprintf("field %s was defined in the print variables, but not in switch", name))
	}
	return v.prnt[name], nil
}

// XheaderWidth reads a value of xheader_width as psql reads it: full, column
// and page in any case, or else the number that the value starts with, as
// atoi in C reads it. tblfmt reads it the same way. A negative number is kept,
// and tblfmt writes it as full. Zero, or a value with no number, is an error.
func XheaderWidth(value string) (string, error) {
	for _, word := range []string{"full", "column", "page"} {
		if strings.EqualFold(value, word) {
			return word, nil
		}
	}
	if n := atoi(value); n != 0 {
		return strconv.Itoa(n), nil
	}
	return "", text.ErrInvalidXheaderWidth
}

// atoi returns the number that s starts with, after any white space, or 0, as
// atoi in C does.
func atoi(s string) int {
	s = strings.TrimLeft(s, " \t\n\v\f\r")
	neg := false
	if s != "" && (s[0] == '-' || s[0] == '+') {
		neg, s = s[0] == '-', s[1:]
	}
	n := 0
	for i := 0; i < len(s) && '0' <= s[i] && s[i] <= '9' && n < math.MaxInt32; i++ {
		n = n*10 + int(s[i]-'0')
	}
	if neg {
		return -n
	}
	return n
}

// TogglePrint toggles a print variable.
func (v *Variables) TogglePrint(name, extra string) (string, error) {
	if _, ok := v.prnt[name]; !ok {
		return "", fmt.Errorf(text.UnknownFormatFieldName, name)
	}
	switch name {
	case "border", "columns", "pager_min_lines":
	case "json_indent":
		if v.prnt[name] == "0" {
			v.prnt[name] = "2"
		} else {
			v.prnt[name] = "0"
		}
	case "pager":
		switch v.prnt[name] {
		case "on", "always":
			v.prnt[name] = "off"
		case "off":
			v.prnt[name] = "on"
		default:
			panic(fmt.Sprintf("invalid state for field %s", name))
		}
	case "expanded":
		switch v.prnt[name] {
		case "on", "auto":
			v.prnt[name] = "off"
		case "off":
			v.prnt[name] = "on"
		default:
			panic(fmt.Sprintf("invalid state for field %s", name))
		}
	case "fieldsep_zero", "footer", "numericlocale", "recordsep_zero", "tuples_only":
		switch v.prnt[name] {
		case "on":
			v.prnt[name] = "off"
		case "off":
			v.prnt[name] = "on"
		default:
			panic(fmt.Sprintf("invalid state for field %s", name))
		}
	case "format":
		switch {
		case extra != "" && v.prnt[name] != extra:
			v.prnt[name] = extra
		case v.prnt[name] == "aligned":
			v.prnt[name] = "unaligned"
		default:
			v.prnt[name] = "aligned"
		}
	case "linestyle", "header_align":
	case "csv_fieldsep", "fieldsep", "null", "recordsep", "time", "timezone", "locale":
	case "tableattr", "title":
		v.prnt[name] = ""
	case "unicode_border_linestyle", "unicode_column_linestyle", "unicode_header_linestyle":
	case "xheader_width":
	default:
		panic(fmt.Sprintf("field %s was defined in the print variables, but not in switch", name))
	}
	return v.prnt[name], nil
}

// printText returns the value of a print setting as it is shown: a separator
// and a text that is set are quoted.
func (v *Variables) printText(name string) string {
	val := v.prnt[name]
	switch name {
	case "csv_fieldsep", "fieldsep", "recordsep", "null":
		return strconv.QuoteToASCII(val)
	case "tableattr", "title":
		if val != "" {
			return strconv.QuoteToASCII(val)
		}
	}
	return val
}

// JSONIndent returns the indent of JSON output that the print variables in
// params set: json_indent spaces, or nothing for compact output.
func JSONIndent(params map[string]string) string {
	n, _ := strconv.Atoi(params["json_indent"])
	return strings.Repeat(" ", max(n, 0))
}

// BlankLineAfter reports whether a table in the output format of params is
// followed by an empty line. psql writes one after the aligned and wrapped
// formats, and after no other. usql writes one after a markdown table too,
// which psql does not have, because a line that follows a markdown table
// becomes one of its rows.
func BlankLineAfter(params map[string]string) bool {
	switch params["format"] {
	case "aligned", "wrapped", "markdown":
		return true
	}
	return false
}

// PrintTimeFormat returns the layout of Go's time.Format that the time
// setting gives. It returns an empty string when the time setting is not set.
// Then each date and time prints in the form of psql for its type.
func (v *Variables) PrintTimeFormat() string {
	return TimeLayout(v.prnt["time"])
}

// TimeLayout returns the layout of Go's time.Format for a value of the time
// setting, which is a layout or the name of a constant of Go's time package,
// such as RFC3339Nano. An empty value gives an empty layout.
func TimeLayout(value string) string {
	if s, ok := timeConsts[value]; ok {
		return s
	}
	return value
}

// SetConn sets a named connection variable.
func (v *Variables) SetConn(name string, vals ...string) error {
	// Connection names accept hyphens so existing CLI profile names remain unchanged.
	if err := ValidIdentifier(strings.ReplaceAll(name, "-", "_")); err != nil {
		return err
	}
	// Empty values remove an existing profile; non-empty values replace it with an isolated copy.
	// The password command belongs to the connection that it replaces.
	delete(v.passcmd, name)
	if _, ok := v.conn[name]; len(vals) == 0 || vals[0] == "" && ok {
		delete(v.conn, name)
	} else {
		v.conn[name] = slices.Clone(vals)
	}
	return nil
}

// SetConnPasswordCommand sets the password command of the named connection
// name. Only the configuration file sets it, after it sets the connection.
// Setting the connection again removes it.
func (v *Variables) SetConnPasswordCommand(name, command string) {
	if _, ok := v.conn[name]; !ok || command == "" {
		delete(v.passcmd, name)
		return
	}
	v.passcmd[name] = command
}

// PasswordCommand returns the password command of a connection: the password
// command of the named connection name, or else the setting
// password_command. name is empty for a connection that has no name.
func (v *Variables) PasswordCommand(name string) string {
	if command, ok := v.passcmd[name]; ok {
		return command
	}
	return v.uset["password_command"]
}

// GetConn returns a connection variable.
func (v *Variables) GetConn(name string) ([]string, bool) {
	vals, ok := v.conn[name]
	if !ok {
		return nil, false
	}
	return slices.Clone(vals), true
}

// timeConsts are well known time consts.
var timeConsts = map[string]string{
	"ANSIC":       time.ANSIC,
	"UnixDate":    time.UnixDate,
	"RubyDate":    time.RubyDate,
	"RFC822":      time.RFC822,
	"RFC822Z":     time.RFC822Z,
	"RFC850":      time.RFC850,
	"RFC1123":     time.RFC1123,
	"RFC1123Z":    time.RFC1123Z,
	"RFC3339":     time.RFC3339,
	"RFC3339Nano": time.RFC3339Nano,
	"Kitchen":     time.Kitchen,
	"Stamp":       time.Stamp,
	"StampMilli":  time.StampMilli,
	"StampMicro":  time.StampMicro,
	"StampNano":   time.StampNano,
}

/*
// Get retrieves a standard variable.
func (v *Vars) Get(s string) (string, bool, error) {
func (v *Vars) Unquote()
	q, n := "", s
	if c := s[0]; c == '\'' || c == '"' {
		var err error
		if n, err = Unquote(s); err != nil {
			return "", false, err
		}
		q = string(c)
	}
	if val, ok := v.v[n]; ok {
		return q + val + q, true, nil
	}
	return s, false, nil
*/
