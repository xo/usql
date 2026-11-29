// Package help holds the descriptions of the meta commands of usql, which \?
// writes. gen.go writes them from the comments of metacmd/cmds.go, together
// with the table of package metacmd. A reference, such as the one of the site
// of usql, reads them from here, because package metacmd links the drivers
// and the line editor.
package help

import "slices"

// Section is a section of the help of the meta commands.
type Section struct {
	// Name is the heading of the section, such as Informational.
	Name string
	// Note is the line that follows the heading, as in psql. It is empty
	// for most sections.
	Note string
	// Commands are the commands of the section, in the order of the help.
	Commands []Command
}

// Command is a meta command, or one form of it.
type Command struct {
	// Name is the name, without the backslash. A group of letters between
	// brackets adds each combination of its letters, so d[S+] is d, dS, d+
	// and dS+.
	Name string
	// Params are the arguments, such as [PATTERN].
	Params string
	// Desc is the description.
	Desc string
	// Hidden is set for an alias of another command, which \? leaves out
	// and \? commands writes.
	Hidden bool
	// Deprecated is set for a command that is going away.
	Deprecated bool
}

// notes are the lines that follow the name of a section in the help, as in
// psql.
var notes = map[string]string{
	"Informational": "(options: S = show system objects, x = expanded mode, + = additional detail)",
}

// Note returns the line that follows the heading of the section name, or an
// empty string.
func Note(name string) string {
	return notes[name]
}

// Sections returns the sections of the help, in the order that \? writes
// them.
func Sections() []Section {
	v := make([]Section, len(sections))
	for i, s := range sections {
		v[i] = Section{
			Name:     s.Name,
			Note:     notes[s.Name],
			Commands: slices.Clone(s.Commands),
		}
	}
	return v
}
