package charts

import (
	"context"
	"image"
	"image/color"

	"github.com/xo/usql/text"
)

// Renderer draws a chart.
//
// A renderer is not part of every usql build. The build tag no_charts leaves
// it out. Register is called from the init of the implementation package,
// which the generated file internal/charts.go imports unless the build leaves
// it out.
type Renderer interface {
	// SVG draws the Vega-Lite spec as an SVG document.
	SVG(ctx context.Context, spec []byte) ([]byte, error)

	// Image draws the Vega-Lite spec as an image.
	Image(ctx context.Context, spec []byte) (image.Image, error)

	// DiagramSVG draws the source of a diagram as an SVG document.
	DiagramSVG(ctx context.Context, src []byte, lang Language, opts DiagramOptions) ([]byte, error)

	// DiagramImage draws the source of a diagram as an image.
	DiagramImage(ctx context.Context, src []byte, lang Language, opts DiagramOptions) (image.Image, error)
}

// Language is the language of the source of a diagram.
type Language int

// The languages of a diagram.
const (
	// Mermaid is a diagram of Mermaid.
	Mermaid Language = iota + 1
	// DOT is a graph in the DOT language of Graphviz.
	DOT
)

// DiagramOptions are the options of the drawing of a diagram.
type DiagramOptions struct {
	// Background is the color behind the diagram, or nil for the background
	// of the renderer.
	Background color.Color
	// Width and Height are the largest size of the image of a diagram, in
	// pixels, or 0 for the size that the layout of the diagram gives. The
	// image keeps the shape of the layout. An SVG document has a view box,
	// so that a viewer scales it, and the size does not change it.
	Width, Height int
}

// renderer is the registered renderer. It is nil when the build left the
// charts out.
var renderer Renderer

// Register registers the chart renderer. It panics when a renderer is already
// registered, because two implementations in one binary means the build gated
// them wrongly.
func Register(r Renderer) {
	if r == nil {
		panic("charts: Register called with a nil renderer")
	}
	if renderer != nil {
		panic("charts: a renderer is already registered")
	}
	renderer = r
}

// Available reports whether usql was built with a chart renderer.
func Available() bool {
	return renderer != nil
}

// SVG draws the Vega-Lite spec as an SVG document. It returns
// text.ErrChartsNotSupported when usql was built without a renderer.
func SVG(ctx context.Context, spec []byte) ([]byte, error) {
	if renderer == nil {
		return nil, text.ErrChartsNotSupported
	}
	return renderer.SVG(ctx, spec)
}

// Image draws the Vega-Lite spec as an image. It returns
// text.ErrChartsNotSupported when usql was built without a renderer.
func Image(ctx context.Context, spec []byte) (image.Image, error) {
	if renderer == nil {
		return nil, text.ErrChartsNotSupported
	}
	return renderer.Image(ctx, spec)
}

// DiagramSVG draws the source of a diagram as an SVG document. It returns
// text.ErrChartsNotSupported when usql was built without a renderer.
func DiagramSVG(ctx context.Context, src []byte, lang Language, opts DiagramOptions) ([]byte, error) {
	if renderer == nil {
		return nil, text.ErrChartsNotSupported
	}
	return renderer.DiagramSVG(ctx, src, lang, opts)
}

// DiagramImage draws the source of a diagram as an image. It returns
// text.ErrChartsNotSupported when usql was built without a renderer.
func DiagramImage(ctx context.Context, src []byte, lang Language, opts DiagramOptions) (image.Image, error) {
	if renderer == nil {
		return nil, text.ErrChartsNotSupported
	}
	return renderer.DiagramImage(ctx, src, lang, opts)
}
