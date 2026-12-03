package highlight

import (
	"bytes"
	"maps"
	"strconv"
	"strings"

	"github.com/xo/rline/ansi"
	"github.com/xo/rline/config"
	"github.com/xo/transit"
)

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

// spec returns the style spec of the line editor for the capture, or the
// empty string when the capture needs no style. A text that no capture
// names keeps the colors of the terminal. rline reduces a color to the
// colors of the terminal.
func (c *colors) spec(cp capture) string {
	if cp.name == "" || c.styles == nil {
		return ""
	}
	return c.styles.SpecLanguage(cp.name, cp.language)
}

// sgr returns the escape sequence of a terminal that turns on the style of
// the capture in the palette p, or the empty string when the capture needs
// no style. It writes the colors that rline writes for the same spec.
func (c *colors) sgr(cp capture, p ansi.Palette) string {
	return specSGR(c.spec(cp), p)
}

// specSGR returns the escape sequence of a terminal that turns on the spec
// of a style of rline in the palette p. It reads the words that
// rline/config writes for a style of transit. A spec with any other word,
// which an entry of editor.styles can give, has no escape sequence.
func specSGR(spec string, p ansi.Palette) string {
	if spec == "" || p == ansi.PaletteMono {
		return ""
	}
	var colors, attrs string
	for _, word := range strings.Fields(spec) {
		key, value, _ := strings.Cut(word, "=")
		switch key {
		case "bold":
			attrs += ansi.CSI + "1m"
		case "italic":
			attrs += ansi.CSI + "3m"
		case "underline":
			attrs += ansi.CSI + "4m"
		case "color", "bgcolor", "ansi-color", "ansi-bgcolor":
			code, ok := specColor(key, value)
			if !ok {
				return ""
			}
			colors += ansi.Format(p, code, strings.HasSuffix(key, "bgcolor"))
		default:
			return ""
		}
	}
	// The colors go first, because the sequence of eight colors for a dim
	// color turns bold off.
	return colors + attrs
}

// specColor returns the color of a property of a spec: an RGB value, as in
// color=#c678dd, or a number of the 256 colors, as in ansi-color=5.
func specColor(key, value string) (ansi.Code, bool) {
	if hex, ok := strings.CutPrefix(value, "#"); ok && !strings.HasPrefix(key, "ansi-") {
		n, err := strconv.ParseUint(hex, 16, 32)
		return ansi.RGBHex(uint32(n)), err == nil && len(hex) == 6
	}
	n, err := strconv.ParseUint(value, 10, 8)
	return ansi.FromANSI256(int(n)), err == nil && strings.HasPrefix(key, "ansi-")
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
