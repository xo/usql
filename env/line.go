package env

// This file holds the sections history and editor: the keys of the line
// editor that usql shares with hail. github.com/xo/rline/config holds their
// types, their defaults, their checks and the options of rline that they
// give, so that the two programs read them the same way (W90, D6).

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/xo/rline/config"
	"github.com/xo/transit/styles"
	"github.com/xo/usql/text"
)

// The sections of the line editor.
const (
	SectionHistory = "history"
	SectionEditor  = "editor"
)

// historyKeys and editorKeys are the keys of the sections history and
// editor, in the order that \config shows them.
var (
	historyKeys = []string{"control", "extglob", "file", "file_size", "ignore", "size"}
	editorKeys  = []string{"bindings", "color", "style", "styles", "vi"}
)

// stylesPrefix starts the name of one entry of editor.styles, as in
// editor.styles.keyword.
const stylesPrefix = "styles."

// Line returns the sections history and editor. The maps and the lists are
// copies, so a change to them does not reach the settings.
func (v *Variables) Line() config.Config {
	c := v.line
	c.History.Control = slices.Clone(c.History.Control)
	c.History.Ignore = slices.Clone(c.History.Ignore)
	c.Editor.Styles = maps.Clone(c.Editor.Styles)
	c.Editor.Bindings = slices.Clone(c.Editor.Bindings)
	return c
}

// SetLineHook sets the function that a change to a key of history or editor
// calls, with the full name of the key and the sections after the change.
// The key changes only when the function returns no error. The line editor
// sets it when it starts, so that a change during the session reaches it.
func (v *Variables) SetLineHook(hook func(name string, c config.Config) error) {
	v.lineHook = hook
}

// LineProgram returns what rline/config needs to know about usql: the
// directory of config.yaml, which a relative path of editor.style is
// relative to, and the styles of transit, which usql bundles.
func (v *Variables) LineProgram() config.Program {
	dir := v.configDir
	if dir == "" {
		dir, _ = ConfigDir()
	}
	return config.Program{Dir: dir, Lookup: styles.Get}
}

// lineKeys returns the keys of a section of the line editor.
func lineKeys(section string) []string {
	if section == SectionHistory {
		return historyKeys
	}
	return editorKeys
}

// isLineKey reports whether key is a key of the section history or editor.
// A key of editor can name one entry of editor.styles.
func isLineKey(section, key string) bool {
	if section == SectionEditor {
		if name, ok := strings.CutPrefix(key, stylesPrefix); ok {
			return name != ""
		}
	}
	return slices.Contains(lineKeys(section), key)
}

// SetLine sets a key of the section history or editor. vals holds the
// value, or the items of a list. A key that is not a list takes one value.
// An empty value gives the key its default.
func (v *Variables) SetLine(section, key string, vals ...string) error {
	name := section + "." + key
	if !isLineKey(section, key) {
		return fmt.Errorf(text.UnknownSetting, name)
	}
	c := v.Line()
	if err := setLineKey(&c, section, key, vals); err != nil {
		return err
	}
	return v.applyLine(name, c)
}

// SetLineStyles sets the whole map of editor.styles, which only the
// configuration file gives.
func (v *Variables) SetLineStyles(m map[string]string) error {
	c := v.Line()
	c.Editor.Styles = maps.Clone(m)
	return v.applyLine(SectionEditor+".styles", c)
}

// applyLine checks the key name of c, gives c to the hook, and keeps it.
func (v *Variables) applyLine(name string, c config.Config) error {
	if err := v.checkLine(name, c); err != nil {
		return err
	}
	if v.lineHook != nil {
		if err := v.lineHook(name, c); err != nil {
			return err
		}
	}
	v.line = c
	return nil
}

// setLineKey sets the key of section in c to vals.
func setLineKey(c *config.Config, section, key string, vals []string) error {
	name := section + "." + key
	list := lineList(vals)
	var one string
	switch {
	case len(list) > 1 && !isLineList(section, key):
		return fmt.Errorf(text.ConfigNotAList, name)
	case len(list) == 1:
		one = list[0]
	}
	if s, ok := strings.CutPrefix(key, stylesPrefix); ok && section == SectionEditor {
		if c.Editor.Styles == nil {
			c.Editor.Styles = make(map[string]string)
		}
		c.Editor.Styles[s] = one
		return nil
	}
	var err error
	switch name {
	case "history.file":
		c.History.File = one
	case "history.size":
		c.History.Size = one
	case "history.file_size":
		c.History.FileSize = one
	case "history.control":
		c.History.Control = list
	case "history.ignore":
		c.History.Ignore = list
	case "history.extglob":
		c.History.ExtGlob, err = lineBool(one, name, false)
	case "editor.vi":
		c.Editor.Vi, err = lineBool(one, name, false)
	case "editor.color":
		c.Editor.Color, err = lineBool(one, name, true)
	case "editor.style":
		c.Editor.Style = one
	case "editor.styles":
		if one != "" {
			return fmt.Errorf(text.ConfigStylesNeedsName, name)
		}
		c.Editor.Styles = nil
	case "editor.bindings":
		c.Editor.Bindings = list
	}
	return err
}

// lineList returns the values of a key, with no list for one empty value.
func lineList(vals []string) []string {
	if len(vals) == 1 && vals[0] == "" {
		return nil
	}
	return slices.Clone(vals)
}

// isLineList reports whether a key of history or editor is a list.
func isLineList(section, key string) bool {
	switch section + "." + key {
	case "history.control", "history.ignore", "editor.bindings":
		return true
	}
	return false
}

// lineBool reads a Boolean key. An empty value is the default def.
func lineBool(value, name string, def bool) (bool, error) {
	if value == "" {
		return def, nil
	}
	b, err := ParseBool(value, name)
	return b == "on", err
}

// checkLine returns the error of the key name of c, as rline/config finds it.
// The text of the error leaves out the file and the key, which the caller
// adds.
func (v *Variables) checkLine(name string, c config.Config) error {
	p := v.LineProgram()
	var warnings []string
	switch name {
	case "editor.style":
		_, err := p.LoadStyle(c.Editor.Style)
		return err
	case "history.size", "history.file_size", "history.control":
		_, warnings = config.HistoryOptions(c.History, p)
	}
	prefix := config.FileName + ": " + name + ": "
	for _, w := range warnings {
		if s, ok := strings.CutPrefix(w, prefix); ok {
			return errors.New(s)
		}
	}
	return nil
}

// lineNames returns the keys of a section of the line editor, for \config.
func (v *Variables) lineNames(section string) []string {
	return slices.Clone(lineKeys(section))
}

// lineText returns the value of a key of history or editor as \config shows
// it, and whether the key exists.
func (v *Variables) lineText(section, key string) (string, bool) {
	c := v.line
	if s, ok := strings.CutPrefix(key, stylesPrefix); ok && section == SectionEditor && s != "" {
		value, ok := c.Editor.Styles[s]
		return strconv.QuoteToASCII(value), ok
	}
	switch section + "." + key {
	case "history.file":
		return strconv.QuoteToASCII(c.History.File), true
	case "history.size":
		return countText(c.History.Size), true
	case "history.file_size":
		return countText(c.History.FileSize), true
	case "history.control":
		return listText(c.History.Control), true
	case "history.ignore":
		return listText(c.History.Ignore), true
	case "history.extglob":
		return strconv.FormatBool(c.History.ExtGlob), true
	case "editor.vi":
		return strconv.FormatBool(c.Editor.Vi), true
	case "editor.color":
		return strconv.FormatBool(c.Editor.Color), true
	case "editor.style":
		return strconv.QuoteToASCII(c.Editor.Style), true
	case "editor.styles":
		var items []string
		for _, k := range slices.Sorted(maps.Keys(c.Editor.Styles)) {
			items = append(items, strconv.QuoteToASCII(k)+": "+strconv.QuoteToASCII(c.Editor.Styles[k]))
		}
		return "{" + strings.Join(items, ", ") + "}", true
	case "editor.bindings":
		return listText(c.Editor.Bindings), true
	}
	return "", false
}

// countText returns a count of the history as \config shows it, with
// quotes for an empty count, which leaves the default.
func countText(s string) string {
	if s == "" {
		return `""`
	}
	return s
}

// listText returns a list as \config shows it, in the flow form of YAML.
func listText(list []string) string {
	items := make([]string, len(list))
	for i, s := range list {
		items[i] = strconv.QuoteToASCII(s)
	}
	return "[" + strings.Join(items, ", ") + "]"
}

// EditorStyle returns the style that colors the input: the value of
// editor.style, or the default style of rline/config when it is empty.
func EditorStyle() string {
	if s := vars.line.Editor.Style; s != "" {
		return s
	}
	return config.DefaultStyle
}

// isLineBool reports whether the full name names a Boolean key of history or
// editor, which -O turns on when it gives no value.
func isLineBool(name string) bool {
	switch name {
	case "history.extglob", "editor.vi", "editor.color":
		return true
	}
	return false
}
