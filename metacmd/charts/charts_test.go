package charts

import (
	"encoding/json"
	"image/color"
	"math"
	"testing"
)

// TestMakeChartNull checks that an empty value, which is how a NULL reaches
// the chart, is a gap in its series, and does not turn the column into text.
func TestMakeChartNull(t *testing.T) {
	cols := []string{"month", "coffee", "cocoa"}
	transposed := [][]string{
		{"Jan", "Feb", "Mar"},
		{"820", "790", "860"},
		{"410", "", "470"},
	}
	c, err := MakeChart(ChartConfig{Type: "line"}, cols, transposed)
	if err != nil {
		t.Fatalf("MakeChart: %v", err)
	}
	if len(c.Series) != 2 {
		t.Fatalf("the chart has %d series, want 2: %v", len(c.Series), c.Legend)
	}
	cocoa, _ := c.Series[1].Data.([]float64)
	if len(cocoa) != 3 || cocoa[0] != 410 || !math.IsNaN(cocoa[1]) || cocoa[2] != 470 {
		t.Errorf("cocoa holds %v, want [410 NaN 470]", cocoa)
	}
	spec, err := c.ToVegaLite(400, 300)
	if err != nil {
		t.Fatalf("ToVegaLite: %v", err)
	}
	var v struct {
		Data struct {
			Values []struct {
				X      string   `json:"x"`
				Series string   `json:"series"`
				Value  *float64 `json:"value"`
			} `json:"values"`
		} `json:"data"`
	}
	if err := json.Unmarshal(spec, &v); err != nil {
		t.Fatalf("reading the spec: %v", err)
	}
	var nulls int
	for _, row := range v.Data.Values {
		if row.Value == nil {
			nulls++
			if row.Series != "cocoa" || row.X != "Feb" {
				t.Errorf("the null value is %s of %s, want Feb of cocoa", row.X, row.Series)
			}
		}
	}
	if nulls != 1 {
		t.Errorf("the spec has %d null values, want 1", nulls)
	}
}

// TestMakeChartText checks that a column with a value that is not a number,
// or with no number at all, is not a series.
func TestMakeChartText(t *testing.T) {
	for _, col := range [][]string{{"1", "x"}, {"", ""}} {
		if got := numbers(col, 0); got != nil {
			t.Errorf("numbers(%q) = %v, want nil", col, got)
		}
	}
}

// TestToVegaLiteBackground checks that the color of bg reaches the spec, so
// that the renderer draws it behind the chart.
func TestToVegaLiteBackground(t *testing.T) {
	tests := []struct {
		bg   color.Color
		want string
	}{
		{color.Black, "#000000"},
		{color.White, "#ffffff"},
		{color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0x80}, "rgba(17, 34, 51, 0.502)"},
		{nil, ""},
	}
	for _, test := range tests {
		c := Chart{
			XAxis:      Series{Data: []string{"a"}},
			Series:     []Series{{Name: "n", Type: "bar", Data: []float64{1}}},
			Background: test.bg,
		}
		spec, err := c.ToVegaLite(100, 100)
		if err != nil {
			t.Fatalf("ToVegaLite: %v", err)
		}
		var v struct {
			Background string `json:"background"`
		}
		if err := json.Unmarshal(spec, &v); err != nil {
			t.Fatalf("reading the spec: %v", err)
		}
		if v.Background != test.want {
			t.Errorf("bg %v: the spec has background %q, want %q", test.bg, v.Background, test.want)
		}
	}
}
