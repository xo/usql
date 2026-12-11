// Package highlight draws the input of usql in color as it is typed.
//
// The line editor hands the text to a [Highlighter]. The highlighter parses the
// text with the usql grammar of transit, parses each statement with the SQL
// grammar of the dialect, and runs the highlight query of each grammar. A
// build links the SQL grammar of a dialect only with a driver for that
// dialect, and leaves the SQL of a dialect with no grammar plain. The
// SQL grammar hands on the code in a string, such as the body of a function in
// PL/pgSQL or the SQL of EXECUTE IMMEDIATE, to the grammar of its language,
// when usql links that grammar (transit's D153). The capture names that the
// queries give find their colors in a style of transit's styles module.
//
// The section editor of the configuration controls it, as
// github.com/xo/rline/config reads it: editor.color turns it on and off,
// editor.style names the style, and editor.styles holds the style of a capture
// name over the style. The highlighter reads them each time that it draws, so
// that a change of \config shows at once. The text that usql prints has the
// colors of the palette that rline finds for the terminal.
package highlight

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/xo/rline"
	"github.com/xo/rline/ansi"
	"github.com/xo/transit"
	"github.com/xo/transit/grammars/usql"
	"github.com/xo/transit/inject"
	"github.com/xo/usql/env"
)

// Highlighter marks up the text that the line editor holds. It keeps the parse
// of the last text, so that the next key parses with the old tree.
type Highlighter struct {
	prompt *rline.Prompt

	mu    sync.Mutex
	usql  *inject.Config
	usqlQ *transit.Query
	// the configuration of each language name that an injection gives
	configs map[string]*inject.Config
	// the highlight query of each configuration of configs, or nil for a
	// grammar with none
	queries map[*inject.Config]*transit.Query
	parser  *transit.Parser
	cursor  *transit.QueryCursor
	src     []byte
	tree    *transit.Tree
	colors  *colors
	defined map[string]string
}

// New returns a highlighter that defines its styles on the prompt. Its
// language is the one of PostgreSQL, when the build has it, until SetDialect
// changes it.
func New(prompt *rline.Prompt) (*Highlighter, error) {
	h := &Highlighter{
		prompt:  prompt,
		defined: make(map[string]string),
	}
	h.parser, h.cursor = newParser()
	if err := h.SetDialect("", usql.Language()); err != nil {
		return nil, err
	}
	return h, nil
}

// newParser returns the parser and the query cursor that a highlighter keeps.
func newParser() (*transit.Parser, *transit.QueryCursor) {
	return transit.NewParser(), transit.NewQueryCursor()
}

// SetDialect changes the dialect of the highlighter. lang is the usql grammar
// for the dialect, with the options that the input reads with, so that the
// highlighter splits statements as the input does.
func (h *Highlighter) SetDialect(dialect string, lang *transit.Language) error {
	u, err := inject.NewConfig(lang, "usql", query(usql.Queries, "injections.scm"))
	if err != nil {
		return fmt.Errorf("compiling the injection query of usql: %w", err)
	}
	uq, err := transit.NewQuery(lang, query(usql.Queries, "highlights.scm"))
	if err != nil {
		return fmt.Errorf("compiling the highlight query of usql: %w", err)
	}
	configs := make(map[string]*inject.Config)
	queries := make(map[*inject.Config]*transit.Query)
	add := func(g Grammar, names ...string) error {
		c, q, err := g.compile(names[0])
		if err != nil {
			return err
		}
		for _, name := range names {
			configs[name] = c
		}
		queries[c] = q
		return nil
	}
	// the grammar of the dialect names its own code, such as the SQL of
	// EXECUTE IMMEDIATE, by the name of its language, and the usql grammar
	// names the SQL of a statement "sql". A build with no grammar for the
	// dialect leaves the SQL plain.
	if g, ok := grammarFor(dialect); ok {
		if err := add(g, g.Language().Name(), "sql"); err != nil {
			return err
		}
	}
	for name, e := range embedded {
		if err := add(e, name); err != nil {
			return err
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.usql, h.usqlQ, h.configs, h.queries = u, uq, configs, queries
	// the old tree is of another language
	h.src, h.tree = nil, nil
	return nil
}

// Highlight marks up the text of the line editor. It satisfies
// [rline.Highlighter]. A setting that turns highlighting off, or a text that
// does not parse, leaves the text plain.
func (h *Highlighter) Highlight(l *rline.LineStyle) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.settings()
	if c == nil {
		return
	}
	src := []byte(l.Text())
	names, err := h.capture(context.Background(), src)
	if err != nil {
		return
	}
	for i := 0; i < len(src); {
		j := next(names, i)
		if spec := c.spec(names[i]); spec != "" {
			l.Style(i, j-i, h.define(spec))
		}
		i = j
	}
}

// Text returns src in the colors of the style, as the escape sequences of a
// terminal with the palette p, for text that usql prints, such as the query
// buffer of \p and the definition of \sv. No color runs past the end of a
// line, so a caller can split the result into lines. A setting that turns
// highlighting off, a palette with no color, or a text that does not parse,
// returns src as it is.
func (h *Highlighter) Text(src string, p ansi.Palette) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.settings()
	if c == nil || p == ansi.PaletteMono || src == "" {
		return src
	}
	ctx, b := context.Background(), []byte(src)
	// a tree of its own, so that the tree of the line editor stays
	tree, err := h.parse(ctx, b, nil)
	if err != nil {
		return src
	}
	defer tree.Close()
	names, err := h.names(ctx, tree, b)
	if err != nil {
		return src
	}
	var sb strings.Builder
	for i := 0; i < len(src); {
		j := next(names, i)
		on := c.sgr(names[i], p)
		for k, line := range strings.Split(src[i:j], "\n") {
			if k != 0 {
				sb.WriteByte('\n')
			}
			if on != "" && line != "" {
				sb.WriteString(on + line + "\x1b[0m")
			} else {
				sb.WriteString(line)
			}
		}
		i = j
	}
	return sb.String()
}

// settings returns the colors of the section editor, or nil when
// editor.color turns them off. It keeps the colors until the section
// changes, because a style file is read each time that it is loaded. h.mu
// must be held.
func (h *Highlighter) settings() *colors {
	e := env.Vars().Line().Editor
	if !e.Color {
		return nil
	}
	if h.colors == nil || !h.colors.of(e) {
		h.colors = newColors(e, env.Vars().LineProgram())
	}
	return h.colors
}

// capture is the capture name of a byte, and the name of the grammar whose
// highlight query gave it, such as postgres. A style can color a capture of
// one grammar apart, as onedark colors the keywords of SQL (transit's
// styles.Style.LookupLanguage).
type capture struct {
	name, language string
}

// next returns the end of the run of bytes from i that have the capture of
// byte i.
func next(names []capture, i int) int {
	j := i + 1
	for j < len(names) && names[j] == names[i] {
		j++
	}
	return j
}

// define gives the line editor a name for a style spec, once, and returns the
// name.
func (h *Highlighter) define(spec string) string {
	if name, ok := h.defined[spec]; ok {
		return name
	}
	name := fmt.Sprintf("sqlhl%d", len(h.defined))
	h.prompt.DefineStyle(name, spec)
	h.defined[spec] = name
	return name
}

// capture parses src with the tree of the last text, and returns the capture
// of each byte of src. A byte that no capture names has the empty capture.
// It keeps the tree for the next text.
func (h *Highlighter) capture(ctx context.Context, src []byte) ([]capture, error) {
	if h.tree != nil {
		h.tree.Edit(editOf(h.src, src))
	}
	tree, err := h.parse(ctx, src, h.tree)
	if err != nil {
		return nil, err
	}
	h.src, h.tree = append(h.src[:0], src...), tree
	return h.names(ctx, tree, src)
}

// parse parses src with the usql grammar, from the old tree when it is not
// nil.
func (h *Highlighter) parse(ctx context.Context, src []byte, old *transit.Tree) (*transit.Tree, error) {
	if err := h.parser.SetLanguage(h.usql.Language()); err != nil {
		return nil, fmt.Errorf("setting the language of usql: %w", err)
	}
	tree, err := h.parser.Parse(ctx, src, old)
	if err != nil {
		return nil, fmt.Errorf("parsing: %w", err)
	}
	return tree, nil
}

// names returns the capture of each byte of src, whose parse is tree.
func (h *Highlighter) names(ctx context.Context, tree *transit.Tree, src []byte) ([]capture, error) {
	layers, err := h.usql.Layers(ctx, h.parser, src, h.lookup, inject.WithReplacer(placeholder), inject.WithOffset())
	if err != nil {
		return nil, fmt.Errorf("finding the layers: %w", err)
	}
	names := make([]capture, len(src))
	h.mark(ctx, h.usqlQ, tree.RootNode(), src, names)
	// a layer paints over the layer that holds it, so the layers go in the
	// order of their depth, and the root layer, which is tree, comes first
	layers = layers[1:]
	slices.SortStableFunc(layers, func(a, b inject.Layer) int {
		return cmp.Compare(a.Depth, b.Depth)
	})
	for _, l := range layers {
		q := h.queries[l.Config]
		if q == nil {
			// a grammar with no highlight query keeps the colors of the layer
			// that holds it
			continue
		}
		if l.Depth > 1 {
			// the code in a string of SQL loses the color of the string, and
			// the quotes keep it
			for _, r := range l.Ranges {
				clear(names[min(r.StartByte, len(names)):min(r.EndByte, len(names))])
			}
		}
		h.mark(ctx, q, l.Tree.RootNode(), l.Text, names)
	}
	return names, nil
}

// lookup returns the configuration of the language that an injection names,
// and false for a language whose grammar usql does not link, such as python.
// The code of that language keeps the colors of the layer that holds it.
func (h *Highlighter) lookup(name string) (*inject.Config, bool) {
	c, ok := h.configs[name]
	return c, ok
}

// mark runs the highlight query q on the tree of root, and writes the capture
// of each byte that a capture covers to names, with the name of the grammar of
// root. The innermost capture wins, and of two patterns that capture one node
// the last wins. A name that starts with an underscore belongs to a predicate
// and is not a highlight.
func (h *Highlighter) mark(ctx context.Context, q *transit.Query, root transit.Node, src []byte, names []capture) {
	captureNames := q.CaptureNames()
	language := root.Language().Name()
	h.cursor.SetByteRange(root.StartByte(), root.EndByte())
	for m, i := range h.cursor.Captures(ctx, q, root, src) {
		c := m.Captures[i]
		name := captureNames[c.Index]
		if strings.HasPrefix(name, "_") {
			continue
		}
		for b := c.Node.StartByte(); b < c.Node.EndByte() && b < len(names); b++ {
			names[b] = capture{name, language}
		}
	}
}
