package charts

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xo/usql/text"
)

// The types of the charts that usql makes.
const (
	TypeBar         = "bar"
	TypeLine        = "line"
	TypeArea        = "area"
	TypeScatter     = "scatter"
	TypeHistogram   = "histogram"
	TypeHeatmap     = "heatmap"
	TypeBoxplot     = "boxplot"
	TypeCandlestick = "candlestick"
)

// chartTypes holds the options of each type of chart, apart from the options
// that every type takes.
var chartTypes = map[string][]string{
	TypeBar:         {"x", "y", "color", "stack", "orient"},
	TypeLine:        {"x", "y", "color"},
	TypeArea:        {"x", "y", "color", "stack"},
	TypeScatter:     {"x", "y", "color"},
	TypeHistogram:   {"x", "color", "bins"},
	TypeHeatmap:     {"x", "y", "value"},
	TypeBoxplot:     {"x", "y", "orient"},
	TypeCandlestick: {"x", "open", "high", "low", "close", "volume"},
}

// Types are the types of the charts that usql makes, in the order of the
// help.
var Types = []string{
	TypeBar, TypeLine, TypeArea, TypeScatter,
	TypeHistogram, TypeHeatmap, TypeBoxplot, TypeCandlestick,
}

// columnOptions are the options that name a column of the result.
var columnOptions = []string{"x", "y", "color", "value", "open", "high", "low", "close", "volume"}

// typeOptions are the options that only some types take.
var typeOptions = append(slices.Clone(columnOptions), "stack", "orient", "bins")

// obj is an object of a Vega-Lite spec.
type obj map[string]any

// Built is a chart that usql makes from the result of a query.
type Built struct {
	// Spec is the Vega-Lite spec of the chart, without its data and its size.
	Spec []byte

	cfg  ChartConfig
	rows []map[string]any
}

// Build makes the chart of the result of a query, given as columns. The
// options of cfg name the columns of the chart. Build finds a column that no
// option names from the types of the columns, and returns an error when more
// than one choice is possible.
//
// The spec uses the names of the columns, so that it also works as a file of
// charts.path with the same query.
func Build(cfg ChartConfig, cols []string, transposed [][]string) (*Built, error) {
	r := newResult(cols, transposed, cfg.Prec)
	if !slices.ContainsFunc(r.cols, func(c *column) bool { return c.kind == kindNumber }) {
		return nil, text.ErrNoNumericColumns
	}
	typ := cfg.Type
	if typ == "" {
		typ = r.defaultType(cfg)
	}
	if err := checkOptions(typ, cfg); err != nil {
		return nil, err
	}
	b := builder{result: r, cfg: cfg, typ: typ, used: make(map[*column]bool)}
	for _, name := range columnOptions {
		if err := b.name(name); err != nil {
			return nil, err
		}
	}
	var spec obj
	var err error
	switch typ {
	case TypeBar, TypeLine, TypeArea:
		spec, err = b.series()
	case TypeScatter:
		spec, err = b.scatter()
	case TypeHistogram:
		spec, err = b.histogram()
	case TypeHeatmap:
		spec, err = b.heatmap()
	case TypeBoxplot:
		spec, err = b.boxplot()
	case TypeCandlestick:
		spec, err = b.candlestick()
	}
	if err != nil {
		return nil, err
	}
	spec["$schema"] = "https://vega.github.io/schema/vega-lite/v6.json"
	spec["padding"] = padding
	if cfg.Title != "" || cfg.Subtitle != "" {
		title := obj{"text": cfg.Title}
		if cfg.Subtitle != "" {
			title["subtitle"] = cfg.Subtitle
		}
		spec["title"] = title
	}
	if cfg.Zero {
		spec["config"] = obj{zeroLabel: true}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(spec); err != nil {
		return nil, fmt.Errorf(`\chart: writing the spec: %w`, err)
	}
	return &Built{Spec: buf.Bytes(), cfg: cfg, rows: r.rows()}, nil
}

// Filled returns the spec with the rows of the result, and with the size and
// the background of the options.
func (b *Built) Filled() ([]byte, error) {
	return fill("the chart", b.Spec, b.cfg, b.rows)
}

// checkOptions returns an error for a type that does not exist, and for an
// option that the type does not take.
func checkOptions(typ string, cfg ChartConfig) error {
	opts, ok := chartTypes[typ]
	if !ok {
		return fmt.Errorf(text.ChartUnknownType, typ, strings.Join(Types, ", "))
	}
	for _, name := range typeOptions {
		if _, ok := cfg.Options[name]; ok && !slices.Contains(opts, name) {
			return fmt.Errorf(text.ChartOptionNotUsed, name, typ, strings.Join(opts, ", "))
		}
	}
	return nil
}

// kind is the kind of the values of a column.
type kind int

const (
	kindText kind = iota
	kindNumber
	kindTime
)

// column is one column of a result.
type column struct {
	name   string
	kind   kind
	text   []string
	nums   []float64
	times  []time.Time
	layout string // the layout of the labels of a time, in the form of strftime
}

// result is the result of a query, as columns.
type result struct {
	cols []*column
	n    int
}

// newResult reads the columns of a result.
func newResult(cols []string, transposed [][]string, prec int) *result {
	r := new(result)
	seen := make(map[string]bool, len(cols))
	for i, name := range cols {
		// two columns of a result can have one name, and a row of the spec
		// holds each name once
		unique := name
		for n := 2; seen[unique]; n++ {
			unique = name + "_" + strconv.Itoa(n)
		}
		seen[unique] = true
		c := &column{name: unique, text: transposed[i]}
		if c.nums = numbers(c.text, prec); c.nums != nil {
			c.kind = kindNumber
		} else if c.times, c.layout = times(c.text); c.times != nil {
			c.kind = kindTime
		}
		r.cols = append(r.cols, c)
		r.n = max(r.n, len(c.text))
	}
	return r
}

// rows returns one object for each row, with the names of the columns as the
// keys. A date or a time is its clock time, as the result shows it, with no
// zone of its own, so that a chart shows the same time on every machine.
func (r *result) rows() []map[string]any {
	rows := make([]map[string]any, r.n)
	for i := range rows {
		row := make(map[string]any, len(r.cols))
		for _, c := range r.cols {
			switch {
			case c.kind == kindNumber:
				row[c.name] = jsonNumber(c.nums[i])
			case c.kind == kindTime && c.times[i].IsZero():
				row[c.name] = nil
			case c.kind == kindTime:
				row[c.name] = c.times[i].Format("2006-01-02T15:04:05.999999999") + "Z"
			default:
				row[c.name] = c.text[i]
			}
		}
		rows[i] = row
	}
	return rows
}

// defaultType returns the type of a chart whose options name none. A result
// with a column of labels is a bar chart, and a result of numbers only is a
// line chart.
func (r *result) defaultType(cfg ChartConfig) string {
	if x := r.find(cfg.Options["x"]); x != nil {
		if x.kind == kindNumber {
			return TypeLine
		}
		return TypeBar
	}
	if slices.ContainsFunc(r.cols, func(c *column) bool { return c.kind != kindNumber }) {
		return TypeBar
	}
	return TypeLine
}

// find returns the column of the name, or nil. A name in another case matches
// when only one column has it.
func (r *result) find(name string) *column {
	if name == "" {
		return nil
	}
	var found *column
	for _, c := range r.cols {
		if c.name == name {
			return c
		}
	}
	for _, c := range r.cols {
		if strings.EqualFold(c.name, name) {
			if found != nil {
				return nil
			}
			found = c
		}
	}
	return found
}

// names returns the names of the columns, for an error.
func (r *result) names() string {
	names := make([]string, len(r.cols))
	for i, c := range r.cols {
		names[i] = c.name
	}
	return strings.Join(names, ", ")
}

// timeLayouts are the layouts of the values that a chart reads as a time.
var timeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05.999999999-07",
}

// times returns the values of a column as times, with a zero time for an
// empty value, and the shortest layout that shows each of them. It returns nil
// when a value is not a time or no value is one.
func times(col []string) ([]time.Time, string) {
	res := make([]time.Time, len(col))
	found, clock, seconds := false, false, false
	for i, v := range col {
		if v == "" {
			continue
		}
		t, ok := parseTime(v)
		if !ok {
			return nil, ""
		}
		res[i], found = t, true
		clock = clock || t.Hour() != 0 || t.Minute() != 0
		seconds = seconds || t.Second() != 0
	}
	switch {
	case !found:
		return nil, ""
	case seconds:
		return res, "%Y-%m-%d %H:%M:%S"
	case clock:
		return res, "%Y-%m-%d %H:%M"
	}
	return res, "%Y-%m-%d"
}

// parseTime reads a value as a time.
func parseTime(s string) (time.Time, bool) {
	for _, layout := range timeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// builder makes the spec of one chart.
type builder struct {
	*result
	cfg   ChartConfig
	typ   string
	used  map[*column]bool
	roles map[string][]*column
}

// name finds the columns that the option names. Only y takes more than one.
func (b *builder) name(opt string) error {
	value, ok := b.cfg.Options[opt]
	if !ok {
		return nil
	}
	names := []string{value}
	// the name of a column can hold a comma
	if opt == "y" && b.find(value) == nil {
		names = strings.Split(value, ",")
	}
	if b.roles == nil {
		b.roles = make(map[string][]*column)
	}
	for _, name := range names {
		c := b.find(strings.TrimSpace(name))
		if c == nil {
			return fmt.Errorf(text.ChartUnknownColumn, opt, value, strings.TrimSpace(name), b.names())
		}
		b.roles[opt] = append(b.roles[opt], c)
		b.used[c] = true
	}
	return nil
}

// role returns the one column of the option, or nil.
func (b *builder) role(opt string) *column {
	if c := b.roles[opt]; len(c) != 0 {
		return c[0]
	}
	return nil
}

// free returns the columns that no option names and for which ok holds.
func (b *builder) free(ok func(*column) bool) []*column {
	var cols []*column
	for _, c := range b.cols {
		if !b.used[c] && ok(c) {
			cols = append(cols, c)
		}
	}
	return cols
}

func isNumber(c *column) bool { return c.kind == kindNumber }
func isLabel(c *column) bool  { return c.kind != kindNumber }
func isTime(c *column) bool   { return c.kind == kindTime }

// set gives the column to the option.
func (b *builder) set(opt string, c *column) *column {
	if b.roles == nil {
		b.roles = make(map[string][]*column)
	}
	b.roles[opt], b.used[c] = []*column{c}, true
	return c
}

// only gives the option the one free column for which ok holds. It returns
// nil when there is none or more than one.
func (b *builder) only(opt string, ok func(*column) bool) *column {
	if c := b.role(opt); c != nil {
		return c
	}
	if free := b.free(ok); len(free) == 1 {
		return b.set(opt, free[0])
	}
	return nil
}

// needs returns the error for a chart whose columns are not clear.
func (b *builder) needs(what string) error {
	return fmt.Errorf(text.ChartNeedsColumns, b.typ, what, b.names())
}

// number returns an error when the column of the option is not a column of
// numbers.
func (b *builder) number(opts ...string) error {
	for _, opt := range opts {
		for _, c := range b.roles[opt] {
			if c.kind == kindNumber {
				continue
			}
			for _, v := range c.text {
				if _, err := parseFloat(v, 0); v != "" && err != nil {
					return fmt.Errorf(text.ChartNotNumber, opt, c.name, v)
				}
			}
			return fmt.Errorf(text.ChartNotNumber, opt, c.name, "")
		}
	}
	return nil
}

// series makes a bar chart, a line chart or an area chart. Each column of y
// is a series, or each value of the column of color.
func (b *builder) series() (obj, error) {
	x, color := b.role("x"), b.role("color")
	if x == nil {
		// the first column of labels, or the first column of numbers when
		// there is no other
		free := b.free(isLabel)
		if len(free) == 0 {
			free = b.free(isNumber)
		}
		if len(free) == 0 {
			return nil, b.needs("x and y")
		}
		x = b.set("x", free[0])
	}
	ys := b.roles["y"]
	if ys == nil {
		if ys = b.free(isNumber); len(ys) == 0 {
			return nil, b.needs("x and y")
		}
		b.roles["y"] = ys
	}
	if err := b.number("y"); err != nil {
		return nil, err
	}
	if color != nil && len(ys) > 1 {
		return nil, b.needs("one column for y when color has a column")
	}
	horizontal, stack, err := b.layout()
	if err != nil {
		return nil, err
	}
	spec := obj{}
	xc, yc := b.discrete(x, false), obj{"field": escape(ys[0].name), "type": "quantitative", "title": ys[0].name}
	if b.typ != TypeBar && b.ordered(x, color) {
		xc = b.continuous(x)
	}
	enc := obj{}
	var offset obj
	switch {
	case color != nil:
		enc["color"] = b.legend(color)
		offset = obj{"field": escape(color.name), "sort": nil}
		if b.typ != TypeLine {
			// the first value is at the bottom of a stack
			enc["order"] = obj{"field": escape(color.name), "type": "ordinal"}
		}
	case len(ys) > 1:
		names, fields := make([]string, len(ys)), make([]string, len(ys))
		for i, c := range ys {
			names[i], fields[i] = c.name, escape(c.name)
		}
		series, value, order := b.unused("series"), b.unused("value"), b.unused("order")
		spec["transform"] = []any{
			obj{"fold": fields, "as": []string{series, value}},
			obj{"calculate": fmt.Sprintf("indexof(%s, datum[%s])", quote(names), quote(series)), "as": order},
		}
		yc["field"], yc["title"] = value, nil
		enc["color"] = obj{"field": series, "type": "nominal", "title": nil, "sort": names}
		offset = obj{"field": series, "sort": names}
		if b.typ != TypeLine {
			// the first column is at the bottom of a stack
			enc["order"] = obj{"field": order, "type": "quantitative"}
		}
	}
	// the areas of an area chart hide each other, so they are on top of each
	// other unless the options say something else
	if stack == "" {
		stack = "off"
		if b.typ == TypeArea && offset != nil {
			stack = "on"
		}
	}
	switch stack {
	case "off":
		if b.typ != TypeLine {
			yc["stack"] = nil
		}
	case "on":
		yc["stack"] = "zero"
	case "share":
		yc["stack"] = "normalize"
		yc["axis"] = obj{"format": "%"}
	}
	ch := [2]string{"x", "y"}
	if horizontal {
		ch = [2]string{"y", "x"}
	}
	enc[ch[0]], enc[ch[1]] = xc, yc
	if b.typ == TypeBar && offset != nil && stack == "off" {
		enc[ch[0]+"Offset"] = offset
	}
	spec["mark"], spec["encoding"] = b.typ, enc
	return spec, nil
}

// scatter makes a point for each row.
func (b *builder) scatter() (obj, error) {
	x, y := b.role("x"), b.role("y")
	if x == nil && y == nil {
		nums, times := b.free(isNumber), b.free(isTime)
		switch {
		case len(nums) == 2 && len(times) == 0:
			x, y = b.set("x", nums[0]), b.set("y", nums[1])
		case len(nums) == 1 && len(times) == 1:
			x, y = b.set("x", times[0]), b.set("y", nums[0])
		}
	}
	if x == nil {
		x = b.only("x", isNumber)
	}
	if y == nil {
		y = b.only("y", isNumber)
	}
	if x == nil || y == nil {
		return nil, b.needs("x and y")
	}
	if len(b.roles["y"]) > 1 {
		return nil, b.needs("one column for y")
	}
	if x.kind == kindText {
		return nil, b.number("x")
	}
	if y.kind == kindText {
		return nil, b.number("y")
	}
	enc := obj{"x": b.continuous(x), "y": b.continuous(y)}
	if color := b.only("color", isLabel); color != nil {
		if enc["color"] = b.legend(color); color.kind == kindNumber {
			enc["color"] = obj{"field": escape(color.name), "type": "quantitative", "title": color.name}
		}
	}
	return obj{"mark": obj{"type": "point", "filled": true, "opacity": 0.7}, "encoding": enc}, nil
}

// histogram counts the values of a column of numbers in steps of one size.
func (b *builder) histogram() (obj, error) {
	x := b.only("x", isNumber)
	if x == nil {
		return nil, b.needs("x")
	}
	if err := b.number("x"); err != nil {
		return nil, err
	}
	bins := cmp.Or(b.cfg.Bins, 20)
	enc := obj{
		"x": obj{"field": escape(x.name), "type": "quantitative", "title": x.name, "bin": obj{"maxbins": bins}},
		"y": obj{"aggregate": "count", "type": "quantitative", "title": "count"},
	}
	if color := b.role("color"); color != nil {
		enc["color"] = b.legend(color)
	}
	// a NULL is not a value of a step
	filter := fmt.Sprintf("isValid(datum[%s])", quote(x.name))
	return obj{"transform": []any{obj{"filter": filter}}, "mark": "bar", "encoding": enc}, nil
}

// heatmap makes a cell for each row, whose color shows a number.
func (b *builder) heatmap() (obj, error) {
	x, y := b.role("x"), b.role("y")
	if x == nil && y == nil {
		if labels := b.free(isLabel); len(labels) == 2 {
			x, y = b.set("x", labels[0]), b.set("y", labels[1])
		}
	}
	value := b.role("value")
	if x != nil && y != nil {
		value = b.only("value", isNumber)
	}
	if x == nil || y == nil || value == nil {
		return nil, b.needs("x, y and value")
	}
	if len(b.roles["y"]) > 1 {
		return nil, b.needs("one column for y")
	}
	if err := b.number("value"); err != nil {
		return nil, err
	}
	// two rows of one cell hide each other
	type cell struct{ x, y string }
	seen := make(map[cell]bool, b.n)
	for i := range b.n {
		c := cell{x.text[i], y.text[i]}
		if seen[c] {
			return nil, fmt.Errorf(text.ChartDuplicateCell, x.name, c.x, y.name, c.y)
		}
		seen[c] = true
	}
	return obj{"mark": "rect", "encoding": obj{
		"x":     b.discrete(x, true),
		"y":     b.discrete(y, true),
		"color": obj{"field": escape(value.name), "type": "quantitative", "title": value.name},
	}}, nil
}

// boxplot shows how the numbers of a column spread, for each value of
// another column.
func (b *builder) boxplot() (obj, error) {
	y := b.only("y", isNumber)
	if y == nil {
		return nil, b.needs("y")
	}
	if len(b.roles["y"]) > 1 {
		return nil, b.needs("one column for y")
	}
	if err := b.number("y"); err != nil {
		return nil, err
	}
	x := b.role("x")
	if x == nil {
		if free := b.free(isLabel); len(free) > 1 {
			return nil, b.needs("x")
		}
		x = b.only("x", isLabel)
	}
	horizontal, _, err := b.layout()
	if err != nil {
		return nil, err
	}
	ch := [2]string{"x", "y"}
	if horizontal {
		ch = [2]string{"y", "x"}
	}
	enc := obj{ch[1]: obj{
		"field": escape(y.name), "type": "quantitative", "title": y.name, "scale": obj{"zero": false},
	}}
	if x != nil {
		xc := b.discrete(x, true)
		if x.kind == kindText {
			// the parts of a box come from the rows in more than one order,
			// so the axis names its values
			xc["sort"] = x.values()
		}
		enc[ch[0]] = xc
	}
	return obj{"mark": "boxplot", "encoding": enc}, nil
}

// candlestick shows the first, the highest, the lowest and the last price of
// each period, with the volume below when the result has one.
func (b *builder) candlestick() (obj, error) {
	for _, opt := range []string{"open", "high", "low", "close", "volume"} {
		// the names of the prices are clear, so a column of that name needs no
		// option
		if c := b.find(opt); b.role(opt) == nil && c != nil && !b.used[c] {
			b.set(opt, c)
		}
	}
	x := b.role("x")
	if x == nil {
		if x = b.only("x", isTime); x == nil {
			x = b.only("x", isLabel)
		}
	}
	open, high, low, last := b.role("open"), b.role("high"), b.role("low"), b.role("close")
	if x == nil || open == nil || high == nil || low == nil || last == nil {
		return nil, b.needs("x, open, high, low and close")
	}
	if err := b.number("open", "high", "low", "close", "volume"); err != nil {
		return nil, err
	}
	for i := range b.n {
		o, h, l, c := open.nums[i], high.nums[i], low.nums[i], last.nums[i]
		if h < max(o, c) || l > min(o, c) {
			return nil, fmt.Errorf(text.ChartBadPrices, x.name, x.text[i])
		}
	}
	const up, down = "#1f6fb2", "#d9622b"
	move := b.unused("move")
	color := obj{
		"field": move, "type": "nominal", "legend": nil,
		"scale": obj{"domain": []string{"up", "down"}, "range": []string{up, down}},
	}
	price := func(c *column) obj {
		return obj{"field": escape(c.name), "type": "quantitative", "title": nil, "scale": obj{"zero": false}, "axis": obj{"orient": "right"}}
	}
	body := func(way string, fill obj) obj {
		mark := obj{"type": "bar", "strokeWidth": 1.4, "cornerRadius": 0}
		maps.Copy(mark, fill)
		return obj{
			"transform": []any{obj{"filter": fmt.Sprintf("datum[%s] == '%s'", quote(move), way)}},
			"mark":      mark,
			"encoding":  obj{"y": price(open), "y2": obj{"field": escape(last.name)}, "stroke": color},
		}
	}
	prices := obj{
		"encoding": obj{"x": b.discrete(x, true), "color": color},
		"layer": []any{
			obj{"mark": obj{"type": "rule", "strokeWidth": 1.2}, "encoding": obj{"y": price(low), "y2": obj{"field": escape(high.name)}}},
			// a hollow body is a rise, so that the color is not the only sign
			body("up", obj{"fill": "#ffffff"}),
			body("down", nil),
		},
	}
	transform := []any{obj{
		"calculate": fmt.Sprintf("datum[%s] >= datum[%s] ? 'up' : 'down'", quote(last.name), quote(open.name)),
		"as":        move,
	}}
	volume := b.role("volume")
	if volume == nil {
		prices["transform"] = transform
		return prices, nil
	}
	// a size does not fit two charts, so each one gets its part of it, less
	// the space of the axes and the title
	width, height := max(b.cfg.W-60, 60), max(b.cfg.H-110, 60)
	axis, _ := prices["encoding"].(obj)["x"].(obj)["axis"].(obj)
	axis["labels"], axis["ticks"] = false, false
	prices["encoding"].(obj)["x"].(obj)["title"] = nil
	prices["width"], prices["height"] = width, height*4/5
	return obj{
		"transform": transform,
		"spacing":   6,
		"vconcat": []any{prices, obj{
			"width": width, "height": height / 5,
			"mark": obj{"type": "bar", "cornerRadius": 0},
			"encoding": obj{
				"x":     b.discrete(x, true),
				"y":     obj{"field": escape(volume.name), "type": "quantitative", "title": volume.name, "axis": obj{"orient": "right", "format": "~s", "tickCount": 2}},
				"color": color,
			},
		}},
	}, nil
}

// layout reads the options stack and orient.
func (b *builder) layout() (horizontal bool, stack string, err error) {
	switch v := b.cfg.Options["orient"]; v {
	case "", "vertical":
	case "horizontal":
		horizontal = true
	default:
		return false, "", fmt.Errorf(text.ChartParseFailed, "orient", "use vertical or horizontal")
	}
	switch stack = b.cfg.Options["stack"]; stack {
	case "", "on", "off", "share":
	default:
		return false, "", fmt.Errorf(text.ChartParseFailed, "stack", "use on, off or share")
	}
	return horizontal, stack, nil
}

// discrete returns the channel of an axis with one place for each value. The
// places are in the order of the rows, or sorted when sort is true and the
// values are numbers or times.
func (b *builder) discrete(c *column, sort bool) obj {
	// the axis leaves out a label that does not fit
	axis := obj{"labelOverlap": "greedy"}
	ch := obj{"field": escape(c.name), "type": "nominal", "title": c.name, "sort": nil, "axis": axis}
	if sort && c.kind != kindText {
		ch["type"] = "ordinal"
		delete(ch, "sort")
	}
	if c.kind == kindTime {
		axis["labelExpr"], axis["labelAngle"], axis["labelSeparation"] = timeLabel(c), 0, 8
	}
	return ch
}

// continuous returns the channel of an axis of numbers or of time.
func (b *builder) continuous(c *column) obj {
	ch := obj{"field": escape(c.name), "title": c.name}
	if c.kind == kindTime {
		// the rows hold clock times, which are in UTC for the chart
		ch["type"], ch["scale"] = "temporal", obj{"type": "utc"}
		return ch
	}
	ch["type"], ch["scale"] = "quantitative", obj{"zero": false}
	if c.years() {
		ch["axis"] = obj{"format": "d"}
	}
	return ch
}

// legend returns the channel of the color for each value of the column.
func (b *builder) legend(c *column) obj {
	ch := obj{"field": escape(c.name), "type": "nominal", "title": c.name, "sort": nil}
	if c.kind == kindTime {
		ch["legend"] = obj{"labelExpr": timeLabel(c)}
	}
	return ch
}

// timeLabel returns the expression for the label of a time.
func timeLabel(c *column) string {
	return fmt.Sprintf("utcFormat(toDate(datum.value), '%s')", c.layout)
}

// values returns each value of the column once, in the order of the rows.
func (c *column) values() []string {
	var values []string
	seen := make(map[string]bool)
	for _, v := range c.text {
		if !seen[v] {
			seen[v] = true
			values = append(values, v)
		}
	}
	return values
}

// years reports whether each number of the column looks like a year, which
// has no comma.
func (c *column) years() bool {
	return !slices.ContainsFunc(c.nums, func(f float64) bool {
		return !math.IsNaN(f) && (f != math.Trunc(f) || f < 1000 || f >= 3000)
	})
}

// ordered reports whether the values of the column are numbers or times that
// do not go back from one row to the next, in each value of color. A line can
// then go along an axis of numbers or of time and keep the order of the rows.
func (b *builder) ordered(c, color *column) bool {
	if c.kind == kindText {
		return false
	}
	last := make(map[string]int)
	for i := range b.n {
		var group string
		if color != nil {
			group = color.text[i]
		}
		if c.text[i] == "" {
			return false
		}
		if j, ok := last[group]; ok {
			switch {
			case c.kind == kindNumber && c.nums[i] < c.nums[j],
				c.kind == kindTime && clock(c.times[i]).Before(clock(c.times[j])):
				return false
			}
		}
		last[group] = i
	}
	return true
}

// clock returns the clock time of t, with no zone of its own.
func clock(t time.Time) time.Time {
	_, offset := t.Zone()
	return t.UTC().Add(time.Duration(offset) * time.Second)
}

// unused returns a name for a new field that is not the name of a column.
func (b *builder) unused(name string) string {
	for slices.ContainsFunc(b.cols, func(c *column) bool { return c.name == name }) {
		name += "_"
	}
	return name
}

// fieldEscaper escapes the characters that Vega-Lite reads as a path.
var fieldEscaper = strings.NewReplacer(`\`, `\\`, `.`, `\.`, `[`, `\[`, `]`, `\]`)

// escape returns the name of a column as the field of a spec.
func escape(name string) string {
	return fieldEscaper.Replace(name)
}

// quote returns a string, or a list of strings, in the expression language of
// Vega, which writes both as JSON does.
func quote[T string | []string](v T) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// jsonNumber returns f, or nil for a number that JSON cannot hold.
func jsonNumber(f float64) any {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return nil
	}
	return f
}
