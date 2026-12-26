package charts

import (
	"encoding/json"
	"fmt"
	"image/color"
	"reflect"
	"strings"
	"testing"
)

// build makes a chart from the options, as \chart does, and returns its spec
// with the data.
func build(t *testing.T, opts map[string]string, cols []string, transposed [][]string) (map[string]any, error) {
	t.Helper()
	cfg, err := ParseArgs(opts)
	if err != nil {
		return nil, err
	}
	c, err := Build(cfg, cols, transposed)
	if err != nil {
		return nil, err
	}
	b, err := c.Filled()
	if err != nil {
		return nil, err
	}
	var spec map[string]any
	if err := json.Unmarshal(b, &spec); err != nil {
		t.Fatalf("reading the spec: %v", err)
	}
	return spec, nil
}

// at returns the value at the path in the spec, or nil.
func at(v any, path string) any {
	for _, k := range strings.Split(path, "/") {
		switch x := v.(type) {
		case map[string]any:
			v = x[k]
		case []any:
			var i int
			if _, err := fmt.Sscan(k, &i); err != nil || i >= len(x) {
				return nil
			}
			v = x[i]
		default:
			return nil
		}
	}
	return v
}

var (
	drinkCols = []string{"month", "coffee", "cocoa"}
	drinks    = [][]string{{"Jan", "Feb", "Mar"}, {"820", "790", "860"}, {"410", "", "470"}}
	dayCols   = []string{"day", "n"}
	days      = [][]string{{"2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z"}, {"1", "2"}}
	priceCols = []string{"day", "Open", "High", "Low", "Close", "Volume"}
	prices    = [][]string{{"2026-01-01", "2026-01-02"}, {"10", "12"}, {"13", "14"}, {"9", "10"}, {"12", "11"}, {"100", "200"}}
)

// TestBuild checks the columns and the marks that Build gives each type of
// chart, from the types of the columns and from the options.
func TestBuild(t *testing.T) {
	type opts = map[string]string
	tests := []struct {
		name string
		opts opts
		cols []string
		rows [][]string
		want map[string]any
	}{
		{"labels give bars side by side", nil, drinkCols, drinks, map[string]any{
			"mark": "bar", "encoding/x/field": "month", "encoding/xOffset/field": "series",
			"transform/0/fold": []any{"coffee", "cocoa"}, "encoding/y/title": nil,
		}},
		{"one series has no legend", nil, []string{"month", "n"}, [][]string{{"Jan"}, {"1"}}, map[string]any{
			"mark": "bar", "encoding/y/field": "n", "encoding/y/title": "n", "encoding/color": nil,
		}},
		{"numbers give a line", nil, []string{"hour", "n"}, [][]string{{"1", "2"}, {"3", "4"}}, map[string]any{
			"mark": "line", "encoding/x/field": "hour", "encoding/x/type": "quantitative",
		}},
		{"a line of rows that go back keeps their order", nil, []string{"hour", "n"}, [][]string{{"2", "1"}, {"3", "4"}}, map[string]any{
			"mark": "line", "encoding/x/type": "nominal",
		}},
		{"the type is in any case", opts{"type": "LINE"}, drinkCols, drinks, map[string]any{"mark": "line"}},
		{"a line of dates has an axis of time", opts{"type": "line"}, dayCols, days, map[string]any{
			"encoding/x/type": "temporal", "encoding/x/scale/type": "utc",
		}},
		{"bars of dates have short labels", nil, dayCols, days, map[string]any{
			"encoding/x/type": "nominal", "encoding/x/axis/labelExpr": "utcFormat(toDate(datum.value), '%Y-%m-%d')",
		}},
		{"a stack", opts{"stack": "on"}, drinkCols, drinks, map[string]any{
			"encoding/y/stack": "zero", "encoding/xOffset": nil, "encoding/order/field": "order",
		}},
		{"shares, from left to right", opts{"stack": "share", "orient": "horizontal"}, drinkCols, drinks, map[string]any{
			"encoding/x/stack": "normalize", "encoding/x/axis/format": "%", "encoding/y/field": "month",
		}},
		{"areas are on top of each other", opts{"type": "area"}, drinkCols, drinks, map[string]any{
			"mark": "area", "encoding/y/stack": "zero",
		}},
		{"y names some columns", opts{"y": "cocoa"}, drinkCols, drinks, map[string]any{
			"encoding/y/field": "cocoa", "transform": nil,
		}},
		{"y names two columns", opts{"y": "cocoa, coffee"}, drinkCols, drinks, map[string]any{
			"transform/0/fold": []any{"cocoa", "coffee"},
		}},
		{"a series for each value of a column", opts{"type": "line", "x": "year", "y": "n", "color": "who"},
			[]string{"who", "year", "n"}, [][]string{{"a", "b", "a", "b"}, {"2024", "2024", "2025", "2025"}, {"1", "2", "3", "4"}}, map[string]any{
				"encoding/x/type": "quantitative", "encoding/x/axis/format": "d", "encoding/color/field": "who",
			}},
		{"a stack of the values of a column", opts{"color": "who", "stack": "on"},
			[]string{"city", "who", "n"}, [][]string{{"x", "x"}, {"a", "b"}, {"1", "2"}}, map[string]any{
				"encoding/x/field": "city", "encoding/order/field": "who", "encoding/xOffset": nil,
			}},
		{"a scatter chart of two numbers", opts{"type": "scatter"}, []string{"a", "b", "who"}, [][]string{{"1"}, {"2"}, {"x"}}, map[string]any{
			"mark/type": "point", "encoding/x/field": "a", "encoding/y/field": "b", "encoding/color/field": "who",
		}},
		{"a scatter chart over time", opts{"type": "scatter"}, dayCols, days, map[string]any{
			"encoding/x/field": "day", "encoding/x/type": "temporal", "encoding/y/field": "n",
		}},
		{"a histogram", opts{"type": "histogram", "bins": "7"}, []string{"who", "n"}, [][]string{{"x"}, {"2"}}, map[string]any{
			"mark": "bar", "encoding/x/field": "n", "encoding/x/bin/maxbins": 7.0, "encoding/y/aggregate": "count",
		}},
		{"a heatmap", opts{"type": "heatmap"}, []string{"d", "h", "n"}, [][]string{{"Mo", "Tu"}, {"x", "x"}, {"1", "2"}}, map[string]any{
			"mark": "rect", "encoding/x/field": "d", "encoding/y/field": "h", "encoding/color/field": "n",
		}},
		{"a heatmap of numbers", opts{"type": "heatmap", "x": "h", "y": "d"}, []string{"d", "h", "n"}, [][]string{{"1", "1"}, {"5", "4"}, {"1", "2"}}, map[string]any{
			"encoding/x/type": "ordinal", "encoding/color/field": "n",
		}},
		{"a box for each label", opts{"type": "boxplot"}, []string{"who", "n"}, [][]string{{"b", "a", "b"}, {"1", "2", "3"}}, map[string]any{
			"mark": "boxplot", "encoding/x/field": "who", "encoding/x/sort": []any{"b", "a"}, "encoding/y/field": "n",
		}},
		{"prices with their names", opts{"type": "candlestick"}, priceCols, prices, map[string]any{
			"vconcat/0/encoding/x/field": "day", "vconcat/0/layer/1/encoding/y/field": "Open",
			"vconcat/1/encoding/y/field": "Volume", "width": nil,
		}},
		{"prices with other names and no volume", opts{"type": "candlestick", "open": "o", "high": "h", "low": "l", "close": "c"},
			[]string{"day", "o", "h", "l", "c"}, prices[:5], map[string]any{
				"layer/0/encoding/y/field": "l", "vconcat": nil, "width": 800.0,
			}},
		{"the name of a column is not a path", nil, []string{"who", "sum(t.n)"}, [][]string{{"x"}, {"1"}}, map[string]any{
			"encoding/y/field": `sum(t\.n)`, "encoding/y/title": "sum(t.n)",
		}},
		{"two columns of one name", nil, []string{"who", "n", "n"}, [][]string{{"x"}, {"1"}, {"2"}}, map[string]any{
			"transform/0/fold": []any{"n", "n_2"},
		}},
		{"a column has the name of a new field", nil, []string{"series", "a", "b"}, [][]string{{"x"}, {"1"}, {"2"}}, map[string]any{
			"encoding/x/field": "series", "encoding/color/field": "series_",
		}},
		{"no label at zero", opts{"zero": "off"}, drinkCols, drinks, map[string]any{"config": nil}},
		{"a label at zero", opts{"zero": "on"}, drinkCols, drinks, map[string]any{"config/zuzu.zeroLabel": true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			spec, err := build(t, test.opts, test.cols, test.rows)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			for path, want := range test.want {
				if got := at(spec, path); !reflect.DeepEqual(got, want) {
					t.Errorf("%s = %v, want %v", path, got, want)
				}
			}
		})
	}
}

// TestBuildErrors checks that a chart whose columns are not clear is an error
// that says what to do, and not a chart of a guess.
func TestBuildErrors(t *testing.T) {
	type opts = map[string]string
	three := []string{"a", "b", "c"}
	nums := [][]string{{"1"}, {"2"}, {"3"}}
	tests := []struct {
		opts opts
		cols []string
		rows [][]string
		want string
	}{
		{opts{"type": "pie"}, three, nums, `\chart: unknown type "pie": the types are bar, line, area, scatter, histogram, heatmap, boxplot, candlestick`},
		{opts{"colour": "a"}, three, nums, `\chart: unknown option "colour": \chart help lists the options`},
		{opts{"type": "scatter", "x": "d"}, three, nums, `\chart: x=d: no column "d": the columns are a, b, c`},
		{opts{"type": "scatter"}, three, nums, `\chart: type=scatter needs x and y: `},
		{opts{"type": "histogram"}, three, nums, `\chart: type=histogram needs x: `},
		{opts{"type": "boxplot"}, three, nums, `\chart: type=boxplot needs y: `},
		{opts{"type": "heatmap"}, three, nums, `\chart: type=heatmap needs x, y and value: `},
		{opts{"type": "candlestick"}, three, nums, `\chart: type=candlestick needs x, open, high, low and close: `},
		{opts{"type": "histogram", "y": "a"}, three, nums, `\chart: "y" cannot be used with type=histogram, which takes x, color, bins`},
		{opts{"stack": "yes"}, drinkCols, drinks, `\chart: invalid argument for "stack": use on, off or share`},
		{opts{"orient": "up"}, drinkCols, drinks, `\chart: invalid argument for "orient": use vertical or horizontal`},
		{opts{"type": "histogram", "bins": "0"}, three, nums, `\chart: invalid argument for "bins": use a number from 1`},
		{opts{"zero": "yes"}, drinkCols, drinks, `\chart: invalid argument for "zero": use on or off`},
		{opts{"y": "month"}, drinkCols, drinks, `\chart: y needs numbers, and column "month" holds "Jan"`},
		{opts{"color": "month"}, []string{"month", "who", "a", "b"}, [][]string{{"x"}, {"y"}, {"1"}, {"2"}}, `\chart: type=bar needs one column for y when color has a column: `},
		{opts{"type": "heatmap"}, []string{"d", "h", "n"}, [][]string{{"Mo", "Mo"}, {"x", "x"}, {"1", "2"}}, `\chart: type=heatmap needs one row for each cell, and more than one has d "Mo" and h "x"`},
		{opts{"type": "candlestick"}, priceCols, [][]string{{"2026-01-01"}, {"10"}, {"9"}, {"8"}, {"9"}, {"1"}}, `\chart: type=candlestick: the row with day "2026-01-01" has a price that is not between low and high`},
		{opts{"spec": "mine", "x": "a"}, three, nums, `\chart: "x" cannot be used with "spec"`},
		{nil, []string{"a"}, [][]string{{"x"}}, `\chart: no numeric columns found`},
	}
	for _, test := range tests {
		_, err := build(t, test.opts, test.cols, test.rows)
		if err == nil || !strings.HasPrefix(err.Error(), test.want) {
			t.Errorf("%v = %v, want an error that starts with %q", test.opts, err, test.want)
		}
	}
}

// TestBuildRows checks the values of the rows: a NULL is null and does not
// turn a column of numbers into text, and a time keeps the clock time that the
// result shows, whatever its zone.
func TestBuildRows(t *testing.T) {
	cols := []string{"at", "n", "who"}
	rows := [][]string{
		{"2026-03-01T23:30:00-05:00", "", "2026-03-02 00:00:00+02"},
		{"1.25", "", "2"},
		{"x", "", "7"},
	}
	spec, err := build(t, map[string]string{"prec": "1"}, cols, rows)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	want := []any{
		map[string]any{"at": "2026-03-01T23:30:00Z", "n": 1.3, "who": "x"},
		map[string]any{"at": nil, "n": nil, "who": ""},
		map[string]any{"at": "2026-03-02T00:00:00Z", "n": 2.0, "who": "7"},
	}
	if got := at(spec, "data/values"); !reflect.DeepEqual(got, want) {
		t.Errorf("rows = %v, want %v", got, want)
	}
}

// TestNumbers checks that a column with a value that is not a number, or with
// no number at all, is not a column of numbers.
func TestNumbers(t *testing.T) {
	for _, col := range [][]string{{"1", "x"}, {"", ""}} {
		if got := numbers(col, 0); got != nil {
			t.Errorf("numbers(%q) = %v, want nil", col, got)
		}
	}
}

// TestTimes checks which columns hold times, and the layout of their labels.
func TestTimes(t *testing.T) {
	tests := []struct {
		col    []string
		layout string
	}{
		{[]string{"2026-01-01", ""}, "%Y-%m-%d"},
		{[]string{"2026-01-01T00:00:00Z", "2026-01-01T07:30:00Z"}, "%Y-%m-%d %H:%M"},
		{[]string{"2026-01-01 07:30:12.5"}, "%Y-%m-%d %H:%M:%S"},
		{[]string{"2026-01-01", "soon"}, ""},
		{[]string{"", ""}, ""},
		{[]string{"Jan"}, ""},
	}
	for _, test := range tests {
		if got, layout := times(test.col); layout != test.layout || (got == nil) != (test.layout == "") {
			t.Errorf("times(%q) = %v, %q, want the layout %q", test.col, got, layout, test.layout)
		}
	}
}

// TestBuiltBackground checks that the color of bg reaches the spec, so that
// the renderer draws it behind the chart.
func TestBuiltBackground(t *testing.T) {
	tests := []struct {
		bg   color.Color
		want any
	}{
		{color.Black, "#000000"},
		{color.White, "#ffffff"},
		{color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0x80}, "rgba(17, 34, 51, 0.502)"},
		{nil, nil},
	}
	for _, test := range tests {
		c, err := Build(ChartConfig{Background: test.bg, W: 100, H: 100}, []string{"x", "n"}, [][]string{{"a"}, {"1"}})
		if err != nil {
			t.Fatalf("Build: %v", err)
		}
		spec, err := c.Filled()
		if err != nil {
			t.Fatalf("Filled: %v", err)
		}
		var v map[string]any
		if err := json.Unmarshal(spec, &v); err != nil {
			t.Fatalf("reading the spec: %v", err)
		}
		if v["background"] != test.want {
			t.Errorf("bg %v: the spec has background %v, want %v", test.bg, v["background"], test.want)
		}
	}
}
