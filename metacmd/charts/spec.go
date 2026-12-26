package charts

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/util"
	"github.com/xo/usql/text"
)

// specExts are the endings that ReadSpec adds to the name of a spec, in the
// order that it tries them. The first one is the name as given.
var specExts = []string{"", ".json", ".vl.json"}

// ReadSpec reads the Vega-Lite spec of the name in fs, the directory of
// charts.path. It tries the name, then the name with .json, then the name
// with .vl.json, and returns the name of the file that it read. A name that
// is not a file name in fs, such as an absolute path or a path with "..", is
// an error.
func ReadSpec(fs billy.Basic, name string) (string, []byte, error) {
	if !filepath.IsLocal(name) {
		return "", nil, fmt.Errorf(text.ChartSpecNotLocal, name)
	}
	tried := make([]string, len(specExts))
	for i, ext := range specExts {
		tried[i] = name + ext
	}
	if fs == nil {
		return "", nil, fmt.Errorf(text.ChartSpecNotFound, name, strings.Join(tried, ", "))
	}
	for _, file := range tried {
		switch fi, err := fs.Stat(file); {
		case errors.Is(err, os.ErrNotExist):
			continue
		case err != nil:
			return "", nil, fmt.Errorf(text.ChartSpecReadFailed, file, err)
		case fi.IsDir():
			continue
		}
		b, err := util.ReadFile(fs, file)
		if err != nil {
			return "", nil, fmt.Errorf(text.ChartSpecReadFailed, file, err)
		}
		return file, b, nil
	}
	return "", nil, fmt.Errorf(text.ChartSpecNotFound, name, strings.Join(tried, ", "))
}

// FillSpec returns the Vega-Lite spec read from the file with the rows of the
// result, as columns, as its data. The data of the spec becomes a list of
// values, with one object for each row and the column names as its keys. A
// value of a column of numbers is a number, as in Build. An empty value in
// that column, which is how a NULL reaches the chart, is null, and so is an
// infinite value, which JSON cannot hold. A value of any other column is a
// string.
//
// The width and the height of cfg apply only when the spec has neither. Then
// they are the size of the whole chart, as for a chart that usql makes. The
// background of cfg applies only when the spec has none, and so does its label
// at zero. The rest of the spec does not change.
func FillSpec(file string, spec []byte, cfg ChartConfig, cols []string, transposed [][]string) ([]byte, error) {
	return fill(file, spec, cfg, specValues(cols, transposed, cfg.Prec))
}

// fill returns the spec of the name with the rows as its data, and with the
// size and the background of cfg, as FillSpec says.
func fill(file string, spec []byte, cfg ChartConfig, rows []map[string]any) ([]byte, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(spec, &m); err != nil {
		return nil, fmt.Errorf(text.ChartSpecInvalid, file, err)
	}
	if m == nil {
		return nil, fmt.Errorf(text.ChartSpecInvalid, file, errors.New("the file holds null"))
	}
	set := func(k string, v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf(text.ChartSpecFillFailed, file, err)
		}
		m[k] = b
		return nil
	}
	if err := set("data", specData{Values: rows}); err != nil {
		return nil, err
	}
	_, hasW := m["width"]
	_, hasH := m["height"]
	// the charts of a vconcat, an hconcat or a facet have sizes of their own
	if !hasW && !hasH && !composed(m) {
		if err := set("width", cfg.W); err != nil {
			return nil, err
		}
		if err := set("height", cfg.H); err != nil {
			return nil, err
		}
		// the size holds the axes, the title and the legend, as for a chart
		// that usql makes
		if _, ok := m["autosize"]; !ok {
			if err := set("autosize", obj{"type": "fit", "contains": "padding"}); err != nil {
				return nil, err
			}
		}
	}
	if _, ok := m["background"]; !ok && cfg.Background != nil {
		if err := set("background", cssColor(cfg.Background)); err != nil {
			return nil, err
		}
	}
	if cfg.Zero {
		config := make(map[string]json.RawMessage)
		if raw, ok := m["config"]; ok {
			if err := json.Unmarshal(raw, &config); err != nil {
				return nil, fmt.Errorf(text.ChartSpecInvalid, file, err)
			}
		}
		if _, ok := config[zeroLabel]; !ok {
			if config == nil {
				config = make(map[string]json.RawMessage)
			}
			config[zeroLabel] = json.RawMessage("true")
			if err := set("config", config); err != nil {
				return nil, err
			}
		}
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf(text.ChartSpecFillFailed, file, err)
	}
	return b, nil
}

// composed reports whether the spec is made of other charts, for which
// Vega-Lite has no width and no height.
func composed(spec map[string]json.RawMessage) bool {
	for _, k := range []string{"vconcat", "hconcat", "concat", "facet", "repeat"} {
		if _, ok := spec[k]; ok {
			return true
		}
	}
	return false
}

// specData is the data of a spec that FillSpec fills.
type specData struct {
	Values []map[string]any `json:"values"`
}

// specValues returns the rows of the result, as columns, with one object for
// each row.
func specValues(cols []string, transposed [][]string, prec int) []map[string]any {
	nums := make([][]float64, len(cols))
	var n int
	for i := range cols {
		nums[i] = numbers(transposed[i], prec)
		n = max(n, len(transposed[i]))
	}
	values := make([]map[string]any, n)
	for r := range values {
		row := make(map[string]any, len(cols))
		for i, col := range cols {
			switch {
			case nums[i] == nil:
				row[col] = transposed[i][r]
			default:
				// a NULL in a column of numbers, and a value that JSON
				// cannot hold, are null
				row[col] = jsonNumber(nums[i][r])
			}
		}
		values[r] = row
	}
	return values
}
