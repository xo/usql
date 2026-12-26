package zuzu

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/xo/usql/metacmd/charts"
)

// TestRegistered checks that importing this package registers the renderer.
// Nothing else does: usql reaches the renderer only through the generated file
// internal/charts.go, so a registration that stopped happening would show up
// as \chart reporting that the build has no renderer.
func TestRegistered(t *testing.T) {
	if !charts.Available() {
		t.Fatal("importing the package did not register a renderer")
	}
}

// TestDraw draws a chart of two series as SVG and as an image, because those
// are the two steps that the handler calls.
func TestDraw(t *testing.T) {
	cfg, err := charts.ParseArgs(map[string]string{"title": "Rain", "size": "320x240"})
	if err != nil {
		t.Fatal(err)
	}
	cols := []string{"month", "rain", "sun"}
	rows := [][]string{{"Jan", "Feb", "Mar"}, {"2", "4.9", "7"}, {"9", "8", "6.5"}}
	c, err := charts.Build(cfg, cols, rows)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := c.Filled()
	if err != nil {
		t.Fatal(err)
	}
	svg, err := charts.SVG(context.Background(), spec)
	if err != nil {
		t.Fatalf("drawing the SVG: %v", err)
	}
	for _, s := range []string{"<svg", "Rain", "Feb", "rain", "sun"} {
		if !strings.Contains(string(svg), s) {
			t.Errorf("the SVG does not hold %q", s)
		}
	}
	img, err := charts.Image(context.Background(), spec)
	if err != nil {
		t.Fatalf("drawing the image: %v", err)
	}
	if b := img.Bounds(); b.Dx() != cfg.W || b.Dy() != cfg.H {
		t.Errorf("the image is %dx%d, want %dx%d", b.Dx(), b.Dy(), cfg.W, cfg.H)
	}
}

// TestDrawTypes draws a chart of each type, because the renderer can refuse a
// spec that Build makes.
func TestDrawTypes(t *testing.T) {
	cols := []string{"day", "who", "open", "high", "low", "close", "volume"}
	rows := [][]string{
		{"2026-01-01", "2026-01-02", "2026-01-05"}, {"a", "b", "a"},
		{"10", "12", "11"}, {"13", "14", "12"}, {"9", "10", "8"}, {"12", "11", "9"}, {"100", "200", ""},
	}
	options := map[string]map[string]string{
		charts.TypeBar:       {"x": "day", "y": "open,close", "stack": "share", "orient": "horizontal"},
		charts.TypeLine:      {"x": "day", "y": "open,close"},
		charts.TypeArea:      {"x": "day", "y": "open", "color": "who"},
		charts.TypeScatter:   {"x": "open", "y": "close", "color": "volume"},
		charts.TypeHistogram: {"x": "open", "color": "who"},
		charts.TypeHeatmap:   {"x": "day", "y": "who", "value": "open"},
		charts.TypeBoxplot:   {"x": "who", "y": "open"},
	}
	for _, typ := range charts.Types {
		opts := map[string]string{"type": typ, "title": "Prices"}
		for k, v := range options[typ] {
			opts[k] = v
		}
		cfg, err := charts.ParseArgs(opts)
		if err != nil {
			t.Fatal(err)
		}
		c, err := charts.Build(cfg, cols, rows)
		if err != nil {
			t.Errorf("%s: %v", typ, err)
			continue
		}
		spec, err := c.Filled()
		if err != nil {
			t.Errorf("%s: %v", typ, err)
			continue
		}
		if svg, err := charts.SVG(context.Background(), spec); err != nil || !strings.Contains(string(svg), "Prices") {
			t.Errorf("%s: SVG = %.80s, %v, want a chart with its title", typ, svg, err)
		}
	}
}

// TestDrawZeroLabel checks that zero=on gives an axis that crosses zero a
// label at zero, which it does not have without the option.
func TestDrawZeroLabel(t *testing.T) {
	for zero, want := range map[string]bool{"off": false, "on": true} {
		cfg, err := charts.ParseArgs(map[string]string{"type": "line", "size": "400x150", "zero": zero})
		if err != nil {
			t.Fatal(err)
		}
		c, err := charts.Build(cfg, []string{"x", "n"}, [][]string{{"1", "2", "3"}, {"-0.6", "0.5", "1.4"}})
		if err != nil {
			t.Fatal(err)
		}
		spec, err := c.Filled()
		if err != nil {
			t.Fatal(err)
		}
		svg, err := charts.SVG(context.Background(), spec)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(svg), ">0.0<"); got != want {
			t.Errorf("zero=%s: the chart has a label at zero: %t, want %t", zero, got, want)
		}
	}
}

// TestDrawDiagram draws a diagram of each language as SVG and as an image,
// and checks that an image and an SVG document with a size have that size.
func TestDrawDiagram(t *testing.T) {
	tests := []struct {
		lang charts.Language
		src  string
	}{
		{charts.Mermaid, "erDiagram\n    authors {\n        integer id PK\n    }\n    books {\n        integer author_id FK\n    }\n    books }o--|| authors : \"author_id\"\n"},
		{charts.DOT, "digraph erd {\n    authors [shape=box];\n    books [shape=box];\n    books -> authors [dir=both, arrowtail=crowodot, arrowhead=teetee];\n}\n"},
	}
	ctx := context.Background()
	for _, test := range tests {
		svg, err := charts.DiagramSVG(ctx, []byte(test.src), test.lang, charts.DiagramOptions{})
		if err != nil {
			t.Fatalf("drawing the SVG of %d: %v", test.lang, err)
		}
		for _, s := range []string{"<svg", "authors", "books"} {
			if !strings.Contains(string(svg), s) {
				t.Errorf("the SVG of %d does not hold %q", test.lang, s)
			}
		}
		img, err := charts.DiagramImage(ctx, []byte(test.src), test.lang, charts.DiagramOptions{})
		if err != nil {
			t.Fatalf("drawing the image of %d: %v", test.lang, err)
		}
		w, h := img.Bounds().Dx(), img.Bounds().Dy()
		small, err := charts.DiagramImage(ctx, []byte(test.src), test.lang, charts.DiagramOptions{Width: w / 2, Height: h})
		if err != nil {
			t.Fatalf("drawing the image of %d with a size: %v", test.lang, err)
		}
		if sw, sh := small.Bounds().Dx(), small.Bounds().Dy(); sw != w/2 || sh != h {
			t.Errorf("the image of %d with the size %dx%d is %dx%d", test.lang, w/2, h, sw, sh)
		}
		sized, err := charts.DiagramSVG(ctx, []byte(test.src), test.lang, charts.DiagramOptions{Width: 640, Height: 480})
		if err != nil {
			t.Fatalf("drawing the SVG of %d with a size: %v", test.lang, err)
		}
		for _, s := range []string{`width="640"`, `height="480"`} {
			if !strings.Contains(string(sized), s) {
				t.Errorf("the SVG of %d with the size 640x480 does not hold %s", test.lang, s)
			}
		}
	}
	if _, err := charts.DiagramSVG(ctx, []byte("erDiagram\n    a ||--\n"), charts.Mermaid, charts.DiagramOptions{}); err == nil {
		t.Error("drawing a diagram that is not valid = nil error, want an error")
	}
}

// TestDrawDiagramPacks draws 16 tables that no line joins, in each language,
// and checks that they are packed in rows and not drawn in one rank.
func TestDrawDiagramPacks(t *testing.T) {
	var mermaid, dot strings.Builder
	mermaid.WriteString("erDiagram\n")
	dot.WriteString("digraph erd {\n")
	for i := range 16 {
		fmt.Fprintf(&mermaid, "    t%02d {\n        integer id PK\n        text name\n    }\n", i)
		fmt.Fprintf(&dot, "    t%02d [shape=box, label=\"t%02d\\nid integer PK\\nname text\"];\n", i, i)
	}
	dot.WriteString("}\n")
	ctx := context.Background()
	for _, test := range []struct {
		lang charts.Language
		src  string
	}{
		{charts.Mermaid, mermaid.String()},
		{charts.DOT, dot.String()},
	} {
		img, err := charts.DiagramImage(ctx, []byte(test.src), test.lang, charts.DiagramOptions{})
		if err != nil {
			t.Fatalf("drawing the image of %d: %v", test.lang, err)
		}
		// one rank of 16 tables is about 16 times as wide as it is high, or
		// as high as it is wide
		if w, h := img.Bounds().Dx(), img.Bounds().Dy(); w > 4*h || h > 4*w {
			t.Errorf("the image of %d of 16 tables is %dx%d, want the tables packed in rows", test.lang, w, h)
		}
	}
}
