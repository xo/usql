// Package cmdline defines the options of the command line of usql. Package
// main gives the options their actions with [Flags]. [Options] lists them
// for a reference, such as the one of the site of usql. Both read the same
// definitions, so the list cannot drift from the program.
package cmdline

import (
	"fmt"
	"slices"
	"strings"

	"github.com/xo/ox"
	"github.com/xo/usql/dump"
	"github.com/xo/usql/env"
	"github.com/xo/usql/text"
)

// The sections of the help, in the order of psql's help.
const (
	SectionGeneral = iota
	SectionInputOutput
	SectionFormat
	SectionConnection
)

// Sections returns the titles of the sections of the help, in order.
func Sections() []string {
	return []string{
		text.OptionsSectionGeneral,
		text.OptionsSectionInputOutput,
		text.OptionsSectionFormat,
		text.OptionsSectionConnection,
	}
}

// Actions are what the options of the command line do. Package main gives
// them. Each field must be set.
type Actions struct {
	// The variables that an option sets.
	DSN               *string
	Out               *string
	ConfigFile        *string
	Dump              *bool
	NoInit            *bool
	SingleTransaction *bool
	NoPassword        *bool
	ForcePassword     *bool

	// Command takes the command of -c, and the \l of -l. File takes the
	// file of -f. They come in the order of the command line.
	Command func(string) error
	File    func(string) error
	// Setting takes a setting of section as NAME=VALUE. With an empty
	// section, the value is SECTION.NAME=VALUE.
	Setting func(section, value string) error
	// DumpOption takes an option of a dump.
	DumpOption func(f dump.Flag, value string) error
	// HelpCommands and HelpVariables write the help of --help=commands and
	// --help=variables.
	HelpCommands  func(*ox.Context) error
	HelpVariables func(*ox.Context) error
}

// Flags returns the options of the command line, which do what a says.
func Flags(a Actions) *ox.FlagSet {
	name := text.CommandName
	setting := func(section string) func(string) error {
		return func(value string) error {
			return a.Setting(section, value)
		}
	}
	flags := ox.Flags().
		// general options
		Var("command", text.OptionCommand,
			ox.HookT, ox.Default(a.Command), ox.Short("c"), ox.Spec(text.OptionValueCommand), ox.Section(SectionGeneral)).
		String("dbname", text.OptionDBName,
			ox.Short("d"), ox.Spec(text.OptionValueDSN), ox.Bind(a.DSN), ox.Section(SectionGeneral)).
		Var("file", text.OptionFile,
			ox.HookT, ox.Default(a.File), ox.Short("f"), ox.Spec(text.OptionValueFile), ox.Section(SectionGeneral)).
		// psql's -l runs \l, then exits
		Var("list", text.OptionList,
			ox.HookT, ox.NoArg(true, ""), ox.Default(func(string) error { return a.Command(`\l`) }),
			ox.Short("l"), ox.Section(SectionGeneral)).
		Var("set", text.OptionSet,
			ox.HookT, ox.Default(setting(env.SectionVars)), ox.Short("v"), ox.Spec(text.OptionValueNameValue),
			ox.Aliases("variable"), ox.HiddenAliases("var"), ox.Section(SectionGeneral)).
		Var("option", text.OptionOption,
			ox.HookT, ox.Default(setting("")), ox.Short("O"), ox.Spec(text.OptionValueNameValue), ox.Section(SectionGeneral)).
		Var("uset", fmt.Sprintf(text.OptionUset, name),
			ox.HookT, ox.Default(setting(env.SectionUsql)), ox.Short("U"), ox.Spec(text.OptionValueNameValue), ox.Section(SectionGeneral)).
		Var("cset", text.OptionCset,
			ox.HookT, ox.Default(setting(env.SectionConnections)), ox.Short("N"), ox.Spec(text.OptionValueNameDSN), ox.Section(SectionGeneral)).
		Bool("dump", fmt.Sprintf(text.OptionDump, name),
			ox.Short("D"), ox.Bind(a.Dump), ox.Section(SectionGeneral)).
		String("config", text.OptionConfig,
			ox.Spec(text.OptionValueFile), ox.Bind(a.ConfigFile), ox.Section(SectionGeneral)).
		Var("version", text.OptionVersion,
			ox.Short("V"), ox.Special("hook:version"), ox.Section(SectionGeneral)).
		Bool("no-init", text.OptionNoInit,
			ox.Short("X"), ox.Bind(a.NoInit), ox.HiddenAliases("no-psqlrc", "no-"+name+"rc"), ox.DeprecatedAliases("no-rc"), ox.Section(SectionGeneral)).
		Bool("single-transaction", text.OptionSingleTransaction,
			ox.Short("1"), ox.Bind(a.SingleTransaction), ox.Section(SectionGeneral)).
		Var("help", text.OptionHelp,
			ox.Short("?"), ox.Special("hook:help"), ox.Section(SectionGeneral),
			ox.OptionalValue(text.OptionValueHelp),
			ox.Valid("", text.OptionValueHelp, "commands", "variables"),
			ox.HelpValue("commands", text.OptionHelpCommands, a.HelpCommands),
			ox.HelpValue("variables", text.OptionHelpVariables, a.HelpVariables)).
		// input and output options. -a, -b and -e set psql's ECHO, which is
		// the setting echo of usql.
		Var("echo-all", text.OptionEchoAll,
			ox.HookT, ox.NoArg(true, ""), ox.Default(fixed(a, env.SectionUsql, "echo=all")), ox.Short("a"), ox.Section(SectionInputOutput)).
		Var("echo-errors", text.OptionEchoErrors,
			ox.HookT, ox.NoArg(true, ""), ox.Default(fixed(a, env.SectionUsql, "echo=errors")), ox.Short("b"), ox.Section(SectionInputOutput)).
		Var("echo-queries", text.OptionEchoQueries,
			ox.HookT, ox.NoArg(true, ""), ox.Default(fixed(a, env.SectionUsql, "echo=queries")), ox.Short("e"), ox.Section(SectionInputOutput)).
		Var("echo-hidden", text.OptionEchoHidden,
			ox.HookT, ox.NoArg(true, ""), ox.Default(fixed(a, env.SectionUsql, "echo_hidden=on")), ox.Short("E"), ox.Section(SectionInputOutput)).
		String("output", text.OptionOutput,
			ox.Short("o"), ox.Spec(text.OptionValueFile), ox.Bind(a.Out), ox.HiddenAliases("out"), ox.Section(SectionInputOutput)).
		Var("quiet", text.OptionQuiet,
			ox.HookT, ox.NoArg(true, ""), ox.Default(fixed(a, env.SectionUsql, "quiet=on")), ox.Short("q"), ox.Section(SectionInputOutput))
	// output format options, in psql's order. Each sets the print settings
	// of entries, and an entry with a verb takes the value of the option.
	for _, o := range []struct {
		name, short, usage, spec string
		entries                  []string
	}{
		{"no-align", "A", text.OptionNoAlign, "", []string{"format=unaligned"}},
		{"csv", "C", text.OptionCSV, "", []string{"format=csv"}},
		{"field-separator", "F", text.OptionFieldSeparator, text.OptionValueString, []string{"fieldsep=%q", "csv_fieldsep=%q"}},
		{"vertical", "G", text.OptionVertical, "", []string{"format=vertical"}},
		{"html", "H", text.OptionHTML, "", []string{"format=html"}},
		{"json", "J", text.OptionJSON, "", []string{"format=json"}},
		{"markdown", "M", text.OptionMarkdown, "", []string{"format=markdown"}},
		{"pset", "P", text.OptionPset, text.OptionValueVarArg, nil},
		{"record-separator", "R", text.OptionRecordSeparator, text.OptionValueString, []string{"recordsep=%q"}},
		{"tuples-only", "t", text.OptionTuplesOnly, "", []string{"tuples_only=on"}},
		{"table-attr", "T", text.OptionTableAttr, text.OptionValueText, []string{"tableattr=%q"}},
		{"expanded", "x", text.OptionExpanded, "", []string{"expanded=on"}},
		{"field-separator-zero", "z", text.OptionFieldSeparatorZero, "", []string{"fieldsep_zero=on"}},
		{"record-separator-zero", "0", text.OptionRecordSeparatorZero, "", []string{"recordsep_zero=on"}},
	} {
		hook := setting(env.SectionPrint)
		if o.entries != nil {
			hook = fixed(a, env.SectionPrint, o.entries...)
		}
		opts := []ox.Option{ox.HookT, ox.Default(hook), ox.Short(o.short), ox.Section(SectionFormat)}
		if o.spec == "" {
			opts = append(opts, ox.NoArg(true, ""))
		} else {
			opts = append(opts, ox.Spec(o.spec))
		}
		flags = flags.Var(o.name, o.usage, opts...)
	}
	// connection options
	flags = flags.
		Bool("no-password", text.OptionNoPassword,
			ox.Short("w"), ox.Bind(a.NoPassword), ox.Section(SectionConnection)).
		Bool("password", text.OptionPassword,
			ox.Short("W"), ox.Bind(a.ForcePassword), ox.Section(SectionConnection))
	// the options of --dump come from the table that \dump reads too. They
	// are long options only, and hidden, because the short options of psql's
	// output use -t, -T and -N.
	for _, df := range dump.Flags {
		opts := []ox.Option{ox.HookT, ox.Default(func(value string) error { return a.DumpOption(df, value) }), ox.Hidden(true)}
		if df.Value == "" {
			opts = append(opts, ox.NoArg(true, ""))
		} else {
			opts = append(opts, ox.Spec(df.Value))
		}
		flags = flags.Var(df.Name, df.Usage, opts...)
	}
	// psql's -h is the host, which usql takes in the DSN, so -h fails at once
	return flags.Var("bad-help", "",
		ox.HookT, ox.NoArg(true, ""), ox.Short("h"), ox.Hidden(true),
		ox.Default(func(string) error { return ox.ErrUnknownFlag }))
}

// fixed returns the hook of an option that sets the settings of entries in
// section. An entry with a verb, such as fieldsep=%q, takes the value of the
// option.
func fixed(a Actions, section string, entries ...string) func(string) error {
	return func(value string) error {
		for _, e := range entries {
			if strings.Contains(e, "%") {
				e = fmt.Sprintf(e, value)
			}
			if err := a.Setting(section, e); err != nil {
				return err
			}
		}
		return nil
	}
}

// Option is an option of the command line, as the help shows it.
type Option struct {
	// Name is the long name, such as command for --command.
	Name string
	// Short is the short name, such as c for -c. It is empty when the
	// option has none.
	Short string
	// Aliases are the other long names that the help shows.
	Aliases []string
	// Type is bool for an option that takes no value, and string for one
	// that takes a value.
	Type string
	// Value names the value, such as COMMAND. It is empty for an option of
	// type bool, except for an optional value.
	Value string
	// Optional is set when the value can be left out, as in
	// --help[=options].
	Optional bool
	// Default is the value that the option has when the command line does
	// not give it. It is empty when the option has none.
	Default string
	// Valid are the values that the option takes. It is empty when the
	// option takes any value.
	Valid []Value
	// Usage is the description.
	Usage string
	// Section is the title of the section of the help. It is empty for a
	// hidden option.
	Section string
	// Hidden is set for an option that the help does not show, such as an
	// option of --dump.
	Hidden bool
}

// Value is a value of an option, with its description when the help gives
// one.
type Value struct {
	Name  string
	Usage string
}

// Options returns the options of the command line, in the order of the
// help. It leaves out -h, which only fails, as psql's -h is the host.
func Options() []Option {
	fs := Flags(nopActions())
	sections := Sections()
	var options []Option
	for _, g := range fs.Flags {
		if g.Usage == "" {
			continue
		}
		o := Option{
			Name:     g.Name,
			Short:    g.Short,
			Aliases:  slices.Clone(g.Aliases),
			Type:     "string",
			Value:    g.Spec,
			Optional: g.Optional,
			Usage:    g.Usage,
			Hidden:   g.Hidden,
		}
		if 0 <= g.Section && g.Section < len(sections) {
			o.Section = sections[g.Section]
		}
		// a special option, such as --version, runs and takes no value
		if g.Type == ox.BoolT || !g.Optional && (g.NoArg || g.Special != "") {
			o.Type, o.Value = "bool", ""
		}
		if g.Type != ox.HookT && g.Def != nil {
			if def := fmt.Sprint(g.Def); def != "" && def != "false" {
				o.Default = def
			}
		}
		for _, v := range g.Allowed {
			name := fmt.Sprint(v)
			if name == "" {
				continue
			}
			value := Value{Name: name}
			for _, h := range g.HelpValues {
				if h.Name == name {
					value.Usage = h.Usage
				}
			}
			o.Valid = append(o.Valid, value)
		}
		options = append(options, o)
	}
	return options
}

// nopActions returns actions that do nothing.
func nopActions() Actions {
	var s string
	var b bool
	nop := func(string) error { return nil }
	return Actions{
		DSN:               &s,
		Out:               &s,
		ConfigFile:        &s,
		Dump:              &b,
		NoInit:            &b,
		SingleTransaction: &b,
		NoPassword:        &b,
		ForcePassword:     &b,
		Command:           nop,
		File:              nop,
		Setting:           func(string, string) error { return nil },
		DumpOption:        func(dump.Flag, string) error { return nil },
		HelpCommands:      func(*ox.Context) error { return nil },
		HelpVariables:     func(*ox.Context) error { return nil },
	}
}
