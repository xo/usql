package charts

import (
	"encoding/json"
	"image/color"
	"reflect"
	"strings"
	"testing"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-billy/v5/util"
)

// TestFillSpec checks that the rows of the result become the data of the
// spec, with numbers as numbers, a NULL as null and text as text, and that
// the rest of the spec does not change.
func TestFillSpec(t *testing.T) {
	cols := []string{"month", "coffee", "cocoa", "code"}
	transposed := [][]string{
		{"Jan", "Feb"},
		{"820.456", "790"},
		{"", "470"},
		{"7", "x"},
	}
	src := `{"mark": "bar", "data": {"url": "old.csv"}, "encoding": {"x": {"field": "month"}}}`
	b, err := FillSpec("bars.json", []byte(src), ChartConfig{W: 400, H: 300, Prec: 1}, cols, transposed)
	if err != nil {
		t.Fatalf("FillSpec: %v", err)
	}
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("reading the spec: %v", err)
	}
	want := map[string]any{
		"values": []any{
			map[string]any{"month": "Jan", "coffee": 820.5, "cocoa": nil, "code": "7"},
			map[string]any{"month": "Feb", "coffee": 790.0, "cocoa": 470.0, "code": "x"},
		},
	}
	if !reflect.DeepEqual(v["data"], want) {
		t.Errorf("data = %v, want %v", v["data"], want)
	}
	if v["mark"] != "bar" {
		t.Errorf("mark = %v, want bar", v["mark"])
	}
	enc, _ := v["encoding"].(map[string]any)
	if x, _ := enc["x"].(map[string]any); x["field"] != "month" {
		t.Errorf("encoding = %v, want the encoding of the file", v["encoding"])
	}
}

// TestFillSpecNoRows checks that a result with no rows gives an empty list
// of values, and not null.
func TestFillSpecNoRows(t *testing.T) {
	b, err := FillSpec("s", []byte(`{"mark": "bar"}`), ChartConfig{}, []string{"a"}, [][]string{nil})
	if err != nil {
		t.Fatalf("FillSpec: %v", err)
	}
	if !strings.Contains(string(b), `"data":{"values":[]}`) {
		t.Errorf("FillSpec = %s, want an empty list of values", b)
	}
}

// TestFillSpecSize checks that the size and the background of the options
// apply only when the spec has none.
func TestFillSpecSize(t *testing.T) {
	cfg := ChartConfig{W: 400, H: 300, Background: color.Black}
	tests := []struct {
		src  string
		want map[string]any
	}{
		{`{}`, map[string]any{
			"width":      400.0,
			"height":     300.0,
			"autosize":   map[string]any{"type": "fit", "contains": "padding"},
			"background": "#000000",
		}},
		{`{"width": 100, "background": "red"}`, map[string]any{
			"width":      100.0,
			"height":     nil,
			"autosize":   nil,
			"background": "red",
		}},
		{`{"height": 50, "autosize": "pad"}`, map[string]any{
			"width":    nil,
			"height":   50.0,
			"autosize": "pad",
		}},
	}
	for _, test := range tests {
		b, err := FillSpec("s", []byte(test.src), cfg, []string{"a"}, [][]string{{"1"}})
		if err != nil {
			t.Fatalf("FillSpec(%s): %v", test.src, err)
		}
		var v map[string]any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatalf("reading the spec: %v", err)
		}
		for k, want := range test.want {
			if !reflect.DeepEqual(v[k], want) {
				t.Errorf("%s: %s = %v, want %v", test.src, k, v[k], want)
			}
		}
	}
}

// TestFillSpecInvalid checks that a file that is not a JSON object is an
// error that names the file.
func TestFillSpecInvalid(t *testing.T) {
	for _, src := range []string{`nope`, `null`, `[1]`} {
		_, err := FillSpec("bars.json", []byte(src), ChartConfig{}, nil, nil)
		if err == nil || !strings.HasPrefix(err.Error(), `\chart: spec bars.json is not a Vega-Lite spec: `) {
			t.Errorf("FillSpec(%s) = %v, want an error that names bars.json", src, err)
		}
	}
}

// TestReadSpec checks the names that ReadSpec tries, in order, and that it
// refuses a name that leaves the directory.
func TestReadSpec(t *testing.T) {
	fs := memfs.New()
	for name, data := range map[string]string{
		"plain":          "1",
		"both":           "2",
		"both.json":      "3",
		"lite.vl.json":   "4",
		"dir/inner.json": "5",
		"shadow/x.json":  "6",
		"shadow.json":    "7",
	} {
		if err := util.WriteFile(fs, name, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name, file, data string
	}{
		{"plain", "plain", "1"},
		{"both", "both", "2"},
		{"lite", "lite.vl.json", "4"},
		{"dir/inner", "dir/inner.json", "5"},
		// a directory of the name is not a spec
		{"shadow", "shadow.json", "7"},
	}
	for _, test := range tests {
		file, b, err := ReadSpec(fs, test.name)
		if err != nil {
			t.Errorf("ReadSpec(%q): %v", test.name, err)
			continue
		}
		if file != test.file || string(b) != test.data {
			t.Errorf("ReadSpec(%q) = %q holding %q, want %q holding %q", test.name, file, b, test.file, test.data)
		}
	}
	errs := []struct {
		name, want string
	}{
		{"missing", `\chart: no spec "missing" in charts.path: tried missing, missing.json, missing.vl.json`},
		{"../outside", `\chart: spec "../outside" is not a file name in charts.path`},
		{"/plain", `\chart: spec "/plain" is not a file name in charts.path`},
	}
	for _, test := range errs {
		if _, _, err := ReadSpec(fs, test.name); err == nil || err.Error() != test.want {
			t.Errorf("ReadSpec(%q) = %v, want %q", test.name, err, test.want)
		}
	}
}

// TestParseArgsSpec checks that the options that shape the chart that usql
// makes are an error together with spec.
func TestParseArgsSpec(t *testing.T) {
	cfg, err := ParseArgs(map[string]string{"spec": "bars", "size": "400x300", "file": "out.svg"})
	if err != nil || cfg.Spec != "bars" || cfg.W != 400 {
		t.Errorf("ParseArgs = %+v, %v, want the spec bars at 400 wide", cfg, err)
	}
	for _, k := range []string{"title", "subtitle", "type"} {
		_, err := ParseArgs(map[string]string{"spec": "bars", k: "x"})
		if want := `\chart: "` + k + `" cannot be used with "spec"`; err == nil || err.Error() != want {
			t.Errorf("ParseArgs with %s = %v, want %q", k, err, want)
		}
	}
	if _, err := ParseArgs(map[string]string{"spec": ""}); err == nil {
		t.Error("ParseArgs with an empty spec succeeded, want an error")
	}
}

// TestFillSpecZero checks that a label at zero goes into the config of the
// spec, and that a config that sets it wins.
func TestFillSpecZero(t *testing.T) {
	tests := []struct{ spec, want string }{
		{`{}`, `{"zuzu.zeroLabel":true}`},
		{`{"config":null}`, `{"zuzu.zeroLabel":true}`},
		{`{"config":{"view":{"stroke":null}}}`, `{"view":{"stroke":null},"zuzu.zeroLabel":true}`},
		{`{"config":{"zuzu.zeroLabel":false}}`, `{"zuzu.zeroLabel":false}`},
	}
	for _, test := range tests {
		b, err := FillSpec("mine", []byte(test.spec), ChartConfig{Zero: true}, []string{"n"}, [][]string{{"1"}})
		if err != nil {
			t.Errorf("FillSpec(%s): %v", test.spec, err)
			continue
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		if got := string(m["config"]); got != test.want {
			t.Errorf("config of %s = %s, want %s", test.spec, got, test.want)
		}
	}
	if _, err := FillSpec("mine", []byte(`{"config":1}`), ChartConfig{Zero: true}, nil, nil); err == nil {
		t.Error("FillSpec with a config that is a number succeeded, want an error")
	}
}
