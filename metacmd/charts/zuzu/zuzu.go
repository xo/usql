// Package zuzu defines and registers usql's chart renderer.
//
// The renderer draws a Vega-Lite spec with zuzu, which is pure Go. It is
// reached only through the generated file internal/charts.go, and the build
// tag no_charts leaves it out.
//
// See: https://github.com/xo/zuzu
package zuzu

import (
	"bytes"
	"context"
	"fmt"
	"image"

	"github.com/xo/usql/metacmd/charts"
	"github.com/xo/zuzu"
)

func init() {
	charts.Register(renderer{})
}

// renderer draws charts with zuzu.
type renderer struct{}

// SVG satisfies the charts.Renderer interface.
func (renderer) SVG(ctx context.Context, spec []byte) ([]byte, error) {
	c, err := parse(spec)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if _, err := c.SVG(ctx, &b); err != nil {
		return nil, fmt.Errorf("drawing the chart: %w", err)
	}
	return b.Bytes(), nil
}

// Image satisfies the charts.Renderer interface.
func (renderer) Image(ctx context.Context, spec []byte) (image.Image, error) {
	c, err := parse(spec)
	if err != nil {
		return nil, err
	}
	img, _, err := c.Image(ctx)
	if err != nil {
		return nil, fmt.Errorf("drawing the chart: %w", err)
	}
	return img, nil
}

// DiagramSVG satisfies the charts.Renderer interface.
func (renderer) DiagramSVG(ctx context.Context, src []byte, lang charts.Language, opts charts.DiagramOptions) ([]byte, error) {
	c, err := parseDiagram(src, lang)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if _, err := c.SVG(ctx, &b, diagramOptions(opts)...); err != nil {
		return nil, fmt.Errorf("drawing the diagram: %w", err)
	}
	return b.Bytes(), nil
}

// DiagramImage satisfies the charts.Renderer interface.
func (renderer) DiagramImage(ctx context.Context, src []byte, lang charts.Language, opts charts.DiagramOptions) (image.Image, error) {
	c, err := parseDiagram(src, lang)
	if err != nil {
		return nil, err
	}
	ropts := diagramOptions(opts)
	// zuzu lays out a diagram at its own size, so the image is scaled to
	// fit the size
	if opts.Width > 0 && opts.Height > 0 {
		sc, _, err := c.Render(ctx, ropts...)
		if err != nil {
			return nil, fmt.Errorf("drawing the diagram: %w", err)
		}
		if sc.Width > 0 && sc.Height > 0 {
			ropts = append(ropts, zuzu.WithScale(min(float64(opts.Width)/sc.Width, float64(opts.Height)/sc.Height)))
		}
	}
	img, _, err := c.Image(ctx, ropts...)
	if err != nil {
		return nil, fmt.Errorf("drawing the diagram: %w", err)
	}
	return img, nil
}

// parseDiagram reads the source of a diagram.
func parseDiagram(src []byte, lang charts.Language) (*zuzu.Chart, error) {
	var d zuzu.Dialect
	switch lang {
	case charts.Mermaid:
		d = zuzu.Mermaid
	case charts.DOT:
		d = zuzu.DOT
	default:
		return nil, fmt.Errorf("reading the diagram: unknown language %d", lang)
	}
	c, _, err := zuzu.Parse(src, zuzu.WithDialect(d))
	if err != nil {
		return nil, fmt.Errorf("reading the diagram: %w", err)
	}
	return c, nil
}

// diagramOptions returns the options of zuzu for the options of a diagram.
func diagramOptions(opts charts.DiagramOptions) []zuzu.RenderOption {
	var o []zuzu.RenderOption
	if opts.Background != nil {
		o = append(o, zuzu.WithBackground(opts.Background))
	}
	return o
}

// parse reads the Vega-Lite spec.
func parse(spec []byte) (*zuzu.Chart, error) {
	c, _, err := zuzu.Parse(spec, zuzu.WithDialect(zuzu.VegaLite))
	if err != nil {
		return nil, fmt.Errorf("reading the chart: %w", err)
	}
	return c, nil
}
