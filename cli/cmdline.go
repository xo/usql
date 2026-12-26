package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/xo/ox"
	"github.com/xo/ox/metadoc"
	oxtext "github.com/xo/ox/text"
	"github.com/xo/usql/cmdline"
	"github.com/xo/usql/dump"
	"github.com/xo/usql/env"
	"github.com/xo/usql/metacmd"
	"github.com/xo/usql/text"
)

// commandLine is the command line of one run of usql.
type commandLine struct {
	cfg Config
}

// newCommandLine returns the command line of usql for cfg, whose arguments start
// with the name of the program.
func newCommandLine(cfg Config) commandLine {
	text.UsageString = usage
	// psql writes an option and its value as --command=COMMAND
	oxtext.FlagSpecSpacer = "="
	return commandLine{cfg: cfg}
}

// ExecuteContext parses the command line and runs usql. It returns nil after
// --help and --version.
func (c commandLine) ExecuteContext(ctx context.Context) error {
	args := &arguments{}
	opts := append(options(args),
		ox.Args(c.cfg.Args[1:]...),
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
			return run(ctx, c.cfg, args)
		}),
	)
	oc, err := ox.NewContext(opts...)
	if err != nil {
		return err
	}
	oc.Stdin, oc.Stdout, oc.Stderr = c.cfg.Stdin, c.cfg.Stdout, c.cfg.Stderr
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

// helpCommands writes the meta commands, as psql's --help=commands does.
func helpCommands(ctx *ox.Context) error {
	return metacmd.Dump(ctx.Stdout, true)
}

// helpVariables writes the variables and settings, as psql's
// --help=variables does.
func helpVariables(ctx *ox.Context) error {
	return env.Listing(ctx.Stdout)
}

// stop reports whether err stops the run. It passes err to handler.
func stop(handler func(error) bool, err error) bool {
	return err != nil && handler(err)
}

// isUsageError reports whether err is an error of the command line, after
// which usql suggests --help.
func isUsageError(err error) bool {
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

// options returns the options of the command line, which fill args. Package
// cmdline defines the flags, and the text of the help comes from package
// text.
func options(args *arguments) []ox.Option {
	name := text.CommandName
	return []ox.Option{
		ox.Usage(name, text.Banner),
		ox.Banner(text.Short()),
		ox.Spec(text.OptionsSpec),
		ox.VersionString(text.CommandVersion),
		ox.Version(),
		ox.Comp(),
		ox.Help(
			// psql starts each description at column 27
			ox.HelpColumn(27),
			ox.Sections(cmdline.Sections()...),
			ox.Footer(fmt.Sprintf(text.OptionsFooter, name)),
		),
		ox.ArgsFunc(func(cliargs []string) error {
			if len(cliargs) > 1 {
				return text.ErrWrongNumberOfArguments
			}
			return nil
		}),
		cmdline.Flags(args.actions()),
		// usql __docs man writes the man page usql(1), which build.sh packs
		// in each release archive. The command is hidden, and ox leaves it
		// out of the suggestions for an unknown word, so a DSN on the command
		// line is read as before. The date of the page comes from
		// SOURCE_DATE_EPOCH, which build.sh sets from the release tag.
		metadoc.Command(metadoc.ManPage()),
		describeManPage(),
		// usql __docs usql-commands and usql __docs usqlrc write the man
		// pages usql-commands(1) and usqlrc(5), which build.sh packs beside
		// usql(1).
		addDocPages(),
	}
}

// actions returns the actions of the options, which fill args.
func (args *arguments) actions() cmdline.Actions {
	return cmdline.Actions{
		DSN:               &args.DSN,
		Out:               &args.Out,
		ConfigFile:        &args.ConfigFile,
		Dump:              &args.Dump,
		NoInit:            &args.NoInit,
		SingleTransaction: &args.SingleTransaction,
		NoPassword:        &args.NoPassword,
		ForcePassword:     &args.ForcePassword,
		Command:           args.addCommandOrFile(true),
		File:              args.addCommandOrFile(false),
		Setting:           args.addSetting,
		DumpOption:        args.setDump,
		HelpCommands:      helpCommands,
		HelpVariables:     helpVariables,
	}
}

// addCommandOrFile returns the hook of -c or -f, which adds the value to the
// commands and files in the order of the command line.
func (args *arguments) addCommandOrFile(command bool) func(string) error {
	return func(value string) error {
		args.CommandOrFiles = append(args.CommandOrFiles, commandOrFile{Command: command, Value: value})
		return nil
	}
}

// addSetting adds a setting of section, given as NAME=VALUE. With no
// section, the value names its section.
func (args *arguments) addSetting(section, value string) error {
	if section != "" {
		value = section + "." + value
	}
	args.Options = append(args.Options, value)
	return nil
}

// setDump sets an option of a dump.
func (args *arguments) setDump(f dump.Flag, value string) error {
	args.DumpOptionSet = true
	return f.Set(&args.DumpOptions, value)
}

// usage returns the help of the command line without the banner, for
// \? options.
func usage() string {
	oc, err := ox.NewContext(options(&arguments{})...)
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
