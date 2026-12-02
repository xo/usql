package highlight

import (
	"bytes"
	"fmt"
	"maps"
	"strconv"
	"strings"

	"github.com/xo/rline/config"
	"github.com/xo/terminfo"
	"github.com/xo/transit"
	"github.com/xo/transit/styles"
	"github.com/xo/usql/env"
)

// depth is the number of colors that the terminal shows.
type depth int

const (
	depth16 depth = iota
	depth256
	depthRGB
)

// termDepth returns the color depth of the terminal, from its variables of the
// environment. It returns false when the terminal has no color, or when
// NO_COLOR is set to a value other than empty, 0, false or off.
func termDepth() (depth, bool) {
	if s, _ := env.Getenv("NO_COLOR"); s != "" && s != "0" && s != "false" && s != "off" {
		return 0, false
	}
	switch level, _ := terminfo.ColorLevelFromEnv(); level {
	case terminfo.ColorLevelMillions:
		return depthRGB, true
	case terminfo.ColorLevelHundreds:
		return depth256, true
	case terminfo.ColorLevelBasic:
		return depth16, true
	}
	return 0, false
}

// colors are the colors of the section editor: the style of editor.style,
// with the styles of editor.styles over it.
type colors struct {
	// editor is the section that the colors are of.
	editor config.Editor
	// styles are the colors as rline/config reads them.
	styles *config.Styles
}

// newColors returns the colors of the section e. A style that cannot be read
// is onedark, as rline/config reads it.
func newColors(e config.Editor, p config.Program) *colors {
	_, s, _ := config.EditorOptions(e, p)
	e.Styles = maps.Clone(e.Styles)
	e.Bindings = nil
	return &colors{editor: e, styles: s}
}

// of reports whether the colors are those of the section e.
func (c *colors) of(e config.Editor) bool {
	return c.editor.Style == e.Style && maps.Equal(c.editor.Styles, e.Styles)
}

// override returns the entry of editor.styles that colors the capture name,
// and whether there is one. The entry of the whole name wins, then the entry
// of its longest prefix by dots, as Styles.Spec of rline/config finds it.
//
// rline/config looks a capture up in the style with no grammar, so the
// highlighter asks it only for an entry of editor.styles, and asks the style
// itself for the others, with the grammar of the capture.
func (c *colors) override(name string) (string, bool) {
	for name != "" {
		if v, ok := c.editor.Styles[name]; ok {
			return v, true
		}
		i := strings.LastIndexByte(name, '.')
		if i < 0 {
			break
		}
		name = name[:i]
	}
	return "", false
}

// entry returns the entry of the style for the capture. An entry for the
// grammar of the capture, such as keyword.postgres, wins over the entry for
// the name alone. A name that the style does not give has the entry of its
// longest prefix. It returns false for a text that no capture names, which
// keeps the colors of the terminal.
func (c *colors) entry(cp capture) (styles.Entry, bool) {
	if cp.name == "" || c.styles.Style == nil {
		return styles.Entry{}, false
	}
	return c.styles.Style.LookupLanguage(cp.name, cp.language), true
}

// spec returns the style spec of the line editor for the capture, or the
// empty string when the capture needs no style. rline reduces a color to the
// colors of the terminal.
func (c *colors) spec(cp capture) string {
	if _, ok := c.override(cp.name); ok {
		return c.styles.Spec(cp.name)
	}
	e, ok := c.entry(cp)
	if !ok {
		return ""
	}
	var words []string
	if e.Bold {
		words = append(words, "bold")
	}
	if e.Italic {
		words = append(words, "italic")
	}
	if e.Underline {
		words = append(words, "underline")
	}
	words = appendColor(words, "color", e.Fg)
	words = appendColor(words, "bgcolor", e.Bg)
	return strings.Join(words, " ")
}

// sgr returns the escape sequence of a terminal that turns on the style of
// the capture, at the depth d, or the empty string when the capture needs no
// style. An entry of editor.styles that is a style of rline, and not a style
// of transit, has no escape sequence.
func (c *colors) sgr(cp capture, d depth) string {
	e, ok := c.entry(cp)
	if v, over := c.override(cp.name); over {
		var err error
		if e, err = styles.ParseEntry(v); err != nil {
			return ""
		}
		ok = true
	}
	if !ok {
		return ""
	}
	var params []string
	if e.Bold {
		params = append(params, "1")
	}
	if e.Italic {
		params = append(params, "3")
	}
	if e.Underline {
		params = append(params, "4")
	}
	params = appendSGR(params, 38, e.Fg, d)
	params = appendSGR(params, 48, e.Bg, d)
	if len(params) == 0 {
		return ""
	}
	return "\x1b[" + strings.Join(params, ";") + "m"
}

// appendSGR appends the parameters of an escape sequence that set a color,
// reduced to the depth. base is 38 for the foreground and 48 for the
// background.
func appendSGR(params []string, base int, c styles.Color, d depth) []string {
	if !c.IsSet() {
		return params
	}
	switch d {
	case depth16:
		c = c.To16()
	case depth256:
		c = c.To256()
	}
	switch c.Kind {
	case styles.ColorANSI:
		// 30 to 37 and 90 to 97 for the foreground, 40 to 47 and 100 to 107
		// for the background
		n := base - 8 + int(c.Value)
		if c.Value >= 8 {
			n += 60 - 8
		}
		return append(params, strconv.Itoa(n))
	case styles.Color256:
		return append(params, fmt.Sprintf("%d;5;%d", base, c.Value))
	}
	r, g, b := c.RGB()
	return append(params, fmt.Sprintf("%d;2;%d;%d;%d", base, r, g, b))
}

// appendColor appends the property of a color. rline reduces it to the
// colors of the terminal.
func appendColor(words []string, property string, c styles.Color) []string {
	if !c.IsSet() {
		return words
	}
	switch c.Kind {
	case styles.ColorANSI, styles.Color256:
		return append(words, fmt.Sprintf("ansi-%s=%d", property, c.Value))
	}
	return append(words, fmt.Sprintf("%s=#%06x", property, c.Value&0xffffff))
}

// editOf describes the edit that turns old into next, as one change between the
// text that they share at the start and at the end. The line editor hands over
// the whole text and not the edit.
func editOf(old, next []byte) transit.InputEdit {
	prefix := 0
	for prefix < len(old) && prefix < len(next) && old[prefix] == next[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(old)-prefix && suffix < len(next)-prefix &&
		old[len(old)-1-suffix] == next[len(next)-1-suffix] {
		suffix++
	}
	oldEnd, newEnd := len(old)-suffix, len(next)-suffix
	return transit.InputEdit{
		StartByte:   prefix,
		OldEndByte:  oldEnd,
		NewEndByte:  newEnd,
		StartPoint:  pointAt(old, prefix),
		OldEndPoint: pointAt(old, oldEnd),
		NewEndPoint: pointAt(next, newEnd),
	}
}

// pointAt returns the row and the column, in bytes, of offset in src.
func pointAt(src []byte, offset int) transit.Point {
	row := bytes.Count(src[:offset], []byte{'\n'})
	return transit.Point{Row: row, Column: offset - (bytes.LastIndexByte(src[:offset], '\n') + 1)}
}

// placeholder replaces a variable of usql with a text of the same length that a
// SQL grammar accepts: a name for :name, a string for :'name', a quoted name
// for :"name", and TRUE for :{?name}.
func placeholder(_ string, n transit.Node, src []byte) ([]byte, bool) {
	if n.Kind() != "variable" {
		return nil, false
	}
	name, ok := n.ChildByFieldName("name")
	if !ok {
		return nil, false
	}
	text := src[n.StartByte():n.EndByte()]
	id := "_" + string(src[name.StartByte():name.EndByte()])
	switch {
	case bytes.HasPrefix(text, []byte(":{?")):
		return append([]byte("TRUE"), bytes.Repeat([]byte(" "), len(text)-4)...), true
	case bytes.HasPrefix(text, []byte(":'")):
		return []byte("'" + id + "'"), true
	case bytes.HasPrefix(text, []byte(`:"`)):
		return []byte(`"` + id + `"`), true
	}
	return []byte(id), true
}
