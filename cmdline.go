package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/xo/ox"
	oxtext "github.com/xo/ox/text"
	"github.com/xo/usql/dump"
	"github.com/xo/usql/env"
	"github.com/xo/usql/metacmd"
	"github.com/xo/usql/text"
)

// The sections of the help, in the order of psql's help.
const (
	sectionGeneral = iota
	sectionInputOutput
	sectionFormat
	sectionConnection
)

// ContextExecutor runs a command line.
type ContextExecutor interface {
	ExecuteContext(context.Context) error
}

// cmdline is the command line of usql.
type cmdline struct {
	args []string
}

// New returns the command line of usql for cliargs, which start with the name
// of the program.
func New(cliargs []string) ContextExecutor {
	text.UsageString = usage
	// psql writes an option and its value as --command=COMMAND
	oxtext.FlagSpecSpacer = "="
	return cmdline{args: cliargs[1:]}
}

// ExecuteContext parses the command line and runs usql. It returns nil after
// --help and --version.
func (c cmdline) ExecuteContext(ctx context.Context) error {
	args := &Args{}
	opts := append(options(args),
		ox.Args(c.args...),
		ox.Exec(func(ctx context.Context, cliargs []string) error {
			// --config wins over USQL_CONFIG
			if args.ConfigFile = strings.TrimSpace(args.ConfigFile); args.ConfigFile == "" {
				args.ConfigFile = strings.TrimSpace(os.Getenv(text.CommandUpper() + "_CONFIG"))
			}
			// -d and the argument both name the DSN, and they win over
			// USQL_DSN
			envDSN := dsnFromEnv()
			switch {
			case len(cliargs) != 0 && args.DSN != "":
				return text.ErrWrongNumberOfArguments
			case len(cliargs) != 0:
				args.DSN = cliargs[0]
			case args.DSN == "":
				args.DSN = envDSN
			}
			return Run(ctx, args)
		}),
	)
	oc, err := ox.NewContext(opts...)
	if err != nil {
		return err
	}
	// ox writes the help for any value of --help, and psql's --help takes a
	// topic
	if g := oc.Root.FlagSpecial("hook:help"); g != nil {
		g.Def = helpTopic
	}
	// the error goes back to main, which prints it with its own hint
	var runErr error
	oc.Handler = func(err error) bool {
		runErr = err
		return true
	}
	switch {
	case stop(oc.Handler, oc.Parse()),
		stop(oc.Handler, oc.Validate()),
		stop(oc.Handler, oc.Run(ctx)):
	}
	if errors.Is(runErr, ox.ErrExit) {
		return nil
	}
	return runErr
}

// helpTopic writes the help of the topic of --help, as psql does: the
// options with no topic, the meta commands, or the variables and settings.
func helpTopic(ctx *ox.Context, topic string) error {
	switch topic {
	case "", "options":
		_, _ = ctx.Root.HelpContext(ctx).WriteTo(ctx.Stdout)
	case "commands":
		_ = metacmd.Dump(ctx.Stdout, true)
	case "variables":
		_ = env.Listing(ctx.Stdout)
	default:
		return fmt.Errorf("%w: "+text.OptionHelpTopic, ox.ErrInvalidValue, topic)
	}
	return ox.ErrExit
}

// stop reports whether err stops the run. It passes err to handler.
func stop(handler func(error) bool, err error) bool {
	return err != nil && handler(err)
}

// IsUsageError reports whether err is an error of the command line, after
// which usql suggests --help.
func IsUsageError(err error) bool {
	for _, target := range []error{
		text.ErrWrongNumberOfArguments,
		ox.ErrUnknownFlag,
		ox.ErrMissingArgument,
		ox.ErrInvalidValue,
		ox.ErrInvalidArgCount,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

// options returns the options of the command line, which fill args. The text
// of the help comes from package text.
func options(args *Args) []ox.Option {
	name := text.CommandName
	flags := ox.Flags().
		// general options
		Var("command", text.OptionCommand,
			ox.HookT, ox.Default(args.addCommandOrFile(true)), ox.Short("c"), ox.Spec(text.OptionValueCommand), ox.Section(sectionGeneral)).
		String("dbname", text.OptionDBName,
			ox.Short("d"), ox.Spec(text.OptionValueDSN), ox.Bind(&args.DSN), ox.Section(sectionGeneral)).
		Var("file", text.OptionFile,
			ox.HookT, ox.Default(args.addCommandOrFile(false)), ox.Short("f"), ox.Spec(text.OptionValueFile), ox.Section(sectionGeneral)).
		// psql's -l runs \l, then exits
		Var("list", text.OptionList,
			ox.HookT, ox.NoArg(true, ""), ox.Default(func(string) error { return args.addCommandOrFile(true)(`\l`) }),
			ox.Short("l"), ox.Section(sectionGeneral)).
		Var("set", text.OptionSet,
			ox.HookT, ox.Default(args.addOption(env.SectionVars)), ox.Short("v"), ox.Spec(text.OptionValueNameValue),
			ox.Aliases("variable"), ox.HiddenAliases("var"), ox.Section(sectionGeneral)).
		Var("option", text.OptionOption,
			ox.HookT, ox.Default(args.addOption("")), ox.Short("O"), ox.Spec(text.OptionValueNameValue), ox.Section(sectionGeneral)).
		Var("uset", fmt.Sprintf(text.OptionUset, name),
			ox.HookT, ox.Default(args.addOption(env.SectionUsql)), ox.Short("U"), ox.Spec(text.OptionValueNameValue), ox.Section(sectionGeneral)).
		Var("cset", text.OptionCset,
			ox.HookT, ox.Default(args.addOption(env.SectionConnections)), ox.Short("N"), ox.Spec(text.OptionValueNameDSN), ox.Section(sectionGeneral)).
		Bool("dump", fmt.Sprintf(text.OptionDump, name),
			ox.Short("D"), ox.Bind(&args.Dump), ox.Section(sectionGeneral)).
		String("config", text.OptionConfig,
			ox.Spec(text.OptionValueFile), ox.Bind(&args.ConfigFile), ox.Section(sectionGeneral)).
		Var("version", text.OptionVersion,
			ox.Short("V"), ox.Special("hook:version"), ox.Section(sectionGeneral)).
		Bool("no-init", text.OptionNoInit,
			ox.Short("X"), ox.Bind(&args.NoInit), ox.HiddenAliases("no-psqlrc", "no-"+name+"rc"), ox.DeprecatedAliases("no-rc"), ox.Section(sectionGeneral)).
		Bool("single-transaction", text.OptionSingleTransaction,
			ox.Short("1"), ox.Bind(&args.SingleTransaction), ox.Section(sectionGeneral)).
		Var("help", text.OptionHelp,
			ox.Short("?"), ox.Special("hook:help"), ox.Section(sectionGeneral),
			ox.OptionalValue(text.OptionValueHelp),
			ox.HelpValue("commands", text.OptionHelpCommands),
			ox.HelpValue("variables", text.OptionHelpVariables)).
		// input and output options
		Var("echo-hidden", text.OptionEchoHidden,
			ox.HookT, ox.NoArg(true, ""), ox.Default(args.addFixed(env.SectionUsql+".echo_hidden=on")), ox.Short("E"), ox.Section(sectionInputOutput)).
		String("output", text.OptionOutput,
			ox.Short("o"), ox.Spec(text.OptionValueFile), ox.Bind(&args.Out), ox.HiddenAliases("out"), ox.Section(sectionInputOutput)).
		Var("quiet", text.OptionQuiet,
			ox.HookT, ox.NoArg(true, ""), ox.Default(args.addFixed(env.SectionUsql+".quiet=on")), ox.Short("q"), ox.Section(sectionInputOutput))
	// output format options, in psql's order. Each sets the settings of
	// entries, and an entry with a verb takes the value of the option.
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
		hook := args.addOption(env.SectionPrint)
		if o.entries != nil {
			entries := make([]string, len(o.entries))
			for i, e := range o.entries {
				entries[i] = env.SectionPrint + "." + e
			}
			hook = args.addFixed(entries...)
		}
		opts := []ox.Option{ox.HookT, ox.Default(hook), ox.Short(o.short), ox.Section(sectionFormat)}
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
			ox.Short("w"), ox.Bind(&args.NoPassword), ox.Section(sectionConnection)).
		Bool("password", text.OptionPassword,
			ox.Short("W"), ox.Bind(&args.ForcePassword), ox.Section(sectionConnection))
	// the options of --dump come from the table that \dump reads too. They
	// are long options only, and hidden, because the short options of psql's
	// output use -t, -T and -N.
	for _, df := range dump.Flags {
		opts := []ox.Option{ox.HookT, ox.Default(args.setDump(df)), ox.Hidden(true)}
		if df.Value == "" {
			opts = append(opts, ox.NoArg(true, ""))
		} else {
			opts = append(opts, ox.Spec(df.Value))
		}
		flags = flags.Var(df.Name, df.Usage, opts...)
	}
	// psql's -h is the host, which usql takes in the DSN, so -h fails at once
	flags = flags.Var("bad-help", "",
		ox.HookT, ox.NoArg(true, ""), ox.Short("h"), ox.Hidden(true),
		ox.Default(func(string) error { return ox.ErrUnknownFlag }))
	return []ox.Option{
		ox.Usage(name, text.Short()),
		ox.Banner(text.Short()),
		ox.Spec(text.OptionsSpec),
		ox.VersionString(text.CommandVersion),
		ox.Version(),
		ox.Comp(),
		ox.Help(
			// psql starts each description at column 27
			ox.HelpColumn(27),
			ox.Sections(
				text.OptionsSectionGeneral,
				text.OptionsSectionInputOutput,
				text.OptionsSectionFormat,
				text.OptionsSectionConnection,
			),
			ox.Footer(fmt.Sprintf(text.OptionsFooter, name)),
		),
		ox.ArgsFunc(func(cliargs []string) error {
			if len(cliargs) > 1 {
				return text.ErrWrongNumberOfArguments
			}
			return nil
		}),
		flags,
	}
}

// addCommandOrFile returns the hook of -c or -f, which adds the value to the
// commands and files in the order of the command line.
func (args *Args) addCommandOrFile(command bool) func(string) error {
	return func(value string) error {
		args.CommandOrFiles = append(args.CommandOrFiles, CommandOrFile{Command: command, Value: value})
		return nil
	}
}

// addOption returns the hook of an option that sets SECTION.NAME=VALUE. With
// no section, the value names its section.
func (args *Args) addOption(section string) func(string) error {
	return func(value string) error {
		if section != "" {
			value = section + "." + value
		}
		args.Options = append(args.Options, value)
		return nil
	}
}

// addFixed returns the hook of an option that sets the settings of entries.
// An entry with a verb, such as print.fieldsep=%q, takes the value of the
// option.
func (args *Args) addFixed(entries ...string) func(string) error {
	return func(value string) error {
		for _, e := range entries {
			if strings.Contains(e, "%") {
				e = fmt.Sprintf(e, value)
			}
			args.Options = append(args.Options, e)
		}
		return nil
	}
}

// setDump returns the hook of an option of a dump.
func (args *Args) setDump(f dump.Flag) func(string) error {
	return func(value string) error {
		args.DumpOptionSet = true
		return f.Set(&args.DumpOptions, value)
	}
}

// usage returns the help of the command line without the banner, for
// \? options.
func usage() string {
	oc, err := ox.NewContext(options(&Args{})...)
	if err != nil {
		return err.Error()
	}
	if h, ok := oc.Root.Help.(*ox.CommandHelp); ok {
		h.NoBanner = true
	}
	var b bytes.Buffer
	_, _ = oc.Root.HelpContext(oc).WriteTo(&b)
	return b.String()
}
