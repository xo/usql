package dump

import (
	"fmt"
	"io"
	"path/filepath"
	"strconv"

	"github.com/xo/usql/env"
	"github.com/xo/usql/text"
)

// Flag is an option of a dump. The command line takes it as --NAME, after
// --dump, and the meta command \dump takes it as -NAME. Both read this table,
// so that the two have the same options.
type Flag struct {
	// Name is the name of the option, such as schema-only.
	Name string
	// Value names the value of the option, such as PATTERN. It is empty for a
	// switch, which takes no value.
	Value string
	// Repeat is set when the option can be given more than once.
	Repeat bool
	// Values are the values that the option takes. It is empty for an option
	// that takes any value.
	Values []string
	// Usage is the description of the option.
	Usage string

	// set sets the option in o.
	set func(o *Options, value string)
	// check reads the value of an option that has Values, and returns it as
	// set takes it. It is nil for an option that takes any value.
	check func(value string) (string, error)
}

// Set sets the option in o. A switch reads value as a Boolean, and an empty
// value turns it on. An option with Values refuses any other value.
func (f Flag) Set(o *Options, value string) error {
	switch {
	case f.check != nil:
		var err error
		if value, err = f.check(value); err != nil {
			return err
		}
	case f.Value == "":
		if value == "" {
			value = "true"
		}
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("%s: %w: %q", f.Name, ErrNotBoolean, value)
		}
		value = ""
		if b {
			value = "true"
		}
	}
	f.set(o, value)
	return nil
}

// Flags are the options of a dump, in the order that the help lists them.
var Flags = []Flag{
	{
		Name:   "format",
		Value:  text.OptionValueFormat,
		Values: Formats,
		Usage:  text.OptionDumpFormat,
		set:    func(o *Options, v string) { o.Format = v },
		check:  CheckFormat,
	},
	{
		Name:  "target",
		Value: text.OptionValueDriver,
		Usage: text.OptionDumpTarget,
		set:   func(o *Options, v string) { o.Target = v },
	},
	{
		Name:  "schema-only",
		Usage: text.OptionDumpSchemaOnly,
		set:   func(o *Options, v string) { o.SchemaOnly = v != "" },
	},
	{
		Name:  "data-only",
		Usage: text.OptionDumpDataOnly,
		set:   func(o *Options, v string) { o.DataOnly = v != "" },
	},
	{
		Name:   "schema",
		Value:  text.OptionValuePattern,
		Repeat: true,
		Usage:  text.OptionDumpSchema,
		set:    func(o *Options, v string) { o.Schemas = append(o.Schemas, v) },
	},
	{
		Name:   "exclude-schema",
		Value:  text.OptionValuePattern,
		Repeat: true,
		Usage:  text.OptionDumpExcludeSchema,
		set:    func(o *Options, v string) { o.ExcludeSchemas = append(o.ExcludeSchemas, v) },
	},
	{
		Name:   "table",
		Value:  text.OptionValuePattern,
		Repeat: true,
		Usage:  text.OptionDumpTable,
		set:    func(o *Options, v string) { o.Tables = append(o.Tables, v) },
	},
	{
		Name:   "exclude-table",
		Value:  text.OptionValuePattern,
		Repeat: true,
		Usage:  text.OptionDumpExcludeTable,
		set:    func(o *Options, v string) { o.ExcludeTables = append(o.ExcludeTables, v) },
	},
	{
		Name:  "allow-lossy",
		Usage: text.OptionDumpAllowLossy,
		set:   func(o *Options, v string) { o.Lossy = v != "" },
	},
	{
		Name:  "allow-text",
		Usage: text.OptionDumpAllowText,
		set:   func(o *Options, v string) { o.Text = v != "" },
	},
	{
		Name:  "restrict-key",
		Value: text.OptionValueKey,
		Usage: text.OptionDumpRestrictKey,
		set:   func(o *Options, v string) { o.RestrictKey = v },
	},
}

// LookupFlag returns the option of a dump that has the name.
func LookupFlag(name string) (Flag, bool) {
	for _, f := range Flags {
		if f.Name == name {
			return f, true
		}
	}
	return Flag{}, false
}

// WriteFile writes a dump to the file name with write. The file is written
// whole or not at all: the dump goes to a temporary file in the same
// directory, which replaces name only when write returns no error. The file
// can be read by its owner only, because it holds the rows of the database.
func WriteFile(name string, write func(io.Writer) error) error {
	f, err := env.CreateTemp(filepath.Dir(name), "."+filepath.Base(name)+".*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	err = write(f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = env.Rename(tmp, name)
	}
	if err != nil {
		_ = env.Remove(tmp)
	}
	return err
}
