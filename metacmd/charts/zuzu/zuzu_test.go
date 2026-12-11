package zuzu

import (
	"context"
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
	c, err := charts.MakeChart(cfg, cols, rows)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := c.ToVegaLite(cfg.W, cfg.H)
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
