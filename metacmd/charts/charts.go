package charts

import (
	"fmt"
	"image/color"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/kenshaw/colors"
	"github.com/xo/usql/text"
)

type ChartConfig struct {
	Title      string
	Subtitle   string
	W, H       int
	Background color.Color
	Type       string
	Prec       int

	// Spec is the name of a Vega-Lite spec in the directory of charts.path,
	// or empty for a chart that usql makes from the columns.
	Spec string
	File string

	// Options are the options that name the columns of the chart, and the
	// others that only some types take.
	Options map[string]string
	// Bins is the largest number of steps of a histogram, or 0 for the default.
	Bins int
	// Source writes the Vega-Lite spec, and does not draw it.
	Source bool
	// Zero gives each axis of numbers that crosses zero a label at zero.
	Zero bool
}

// commonOptions are the options that every type of chart takes.
var commonOptions = []string{
	"title", "subtitle", "size", "bg", "type", "prec", "file", "spec", "source", "zero",
}

// ParseArgs reads the options of \chart, by their names.
func ParseArgs(opts map[string]string) (ChartConfig, error) {
	for _, name := range slices.Sorted(maps.Keys(opts)) {
		if !slices.Contains(commonOptions, name) && !slices.Contains(typeOptions, name) {
			return ChartConfig{}, fmt.Errorf(text.ChartUnknownOption, name)
		}
	}
	cfg := ChartConfig{
		Title:      opts["title"],
		Subtitle:   opts["subtitle"],
		W:          800,
		H:          600,
		Background: color.White,
		Type:       strings.ToLower(opts["type"]),
		Options:    make(map[string]string),
	}
	for _, name := range typeOptions {
		if v, ok := opts[name]; ok {
			cfg.Options[name] = v
		}
	}
	_, cfg.Source = opts["source"]
	if bins, ok := opts["bins"]; ok {
		n, err := strconv.Atoi(bins)
		if err != nil || n < 1 {
			return ChartConfig{}, fmt.Errorf(text.ChartParseFailed, "bins", "use a number from 1")
		}
		cfg.Bins = n
	}
	if zero, ok := opts["zero"]; ok {
		if zero != "on" && zero != "off" {
			return ChartConfig{}, fmt.Errorf(text.ChartParseFailed, "zero", "use on or off")
		}
		cfg.Zero = zero == "on"
	}
	if size, ok := opts["size"]; ok {
		b, a, ok := strings.Cut(size, "x")
		if !ok {
			return ChartConfig{}, fmt.Errorf(text.ChartParseFailed, "size", "provide size as NxN")
		}
		var err error
		cfg.W, err = strconv.Atoi(b)
		if err != nil {
			return ChartConfig{}, fmt.Errorf(text.ChartParseFailed, "size", err)
		}
		cfg.H, err = strconv.Atoi(a)
		if err != nil {
			return ChartConfig{}, fmt.Errorf(text.ChartParseFailed, "size", err)
		}
	}
	if c, ok := opts["bg"]; ok {
		var err error
		cfg.Background, err = colors.Parse(c)
		if err != nil {
			return ChartConfig{}, fmt.Errorf(text.ChartParseFailed, "bg", err)
		}
	}
	if prec, ok := opts["prec"]; ok {
		p, err := strconv.Atoi(prec)
		if err != nil {
			return ChartConfig{}, fmt.Errorf(text.ChartParseFailed, "prec", err)
		}
		cfg.Prec = p
	}
	if file, ok := opts["file"]; ok {
		cfg.File = file
	}
	if spec, ok := opts["spec"]; ok {
		if spec == "" {
			return ChartConfig{}, fmt.Errorf(text.ChartParseFailed, "spec", "provide the name of a file in charts.path")
		}
		// these options shape the chart that usql makes, and a spec
		// already says how to draw the chart
		for _, k := range append([]string{"title", "subtitle", "type", "source"}, typeOptions...) {
			if _, ok := opts[k]; ok {
				return ChartConfig{}, fmt.Errorf(text.ChartSpecConflict, k)
			}
		}
		cfg.Spec = spec
	}
	if _, ok := chartTypes[cfg.Type]; !ok && cfg.Type != "" {
		return ChartConfig{}, fmt.Errorf(text.ChartUnknownType, cfg.Type, strings.Join(Types, ", "))
	}
	return cfg, nil
}

// zeroLabel is the key of the config of a spec that makes zuzu label zero on
// each axis of numbers that crosses it. Other programs that draw Vega-Lite
// ignore the key.
const zeroLabel = "zuzu.zeroLabel"

// padding is the space around the chart, in pixels, inside its width and
// height.
const padding = 5

// numbers returns the values of a column as numbers, with NaN for an empty
// value, or nil when a value is not a number or no value is one.
func numbers(col []string, prec int) []float64 {
	nums := make([]float64, 0, len(col))
	found := false
	for _, v := range col {
		if v == "" {
			nums = append(nums, math.NaN())
			continue
		}
		f, err := parseFloat(v, prec)
		if err != nil {
			return nil
		}
		nums = append(nums, f)
		found = true
	}
	if !found {
		return nil
	}
	return nums
}

// cssColor returns c as a CSS color, or an empty string for nil.
func cssColor(c color.Color) string {
	if c == nil {
		return ""
	}
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	if n.A == 0xff {
		return fmt.Sprintf("#%02x%02x%02x", n.R, n.G, n.B)
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %.3g)", n.R, n.G, n.B, float64(n.A)/0xff)
}

func parseFloat(v string, prec int) (f float64, err error) {
	f, err = strconv.ParseFloat(v, 64)
	if err != nil || prec == 0 {
		return
	}
	r := math.Pow(10, float64(prec))
	return math.Round(f*r) / r, nil
}
