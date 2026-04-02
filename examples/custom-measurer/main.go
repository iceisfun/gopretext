package main

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/iceisfun/gopretext"
)

// ProportionalMeasurer is a simple measurer that assigns proportional
// widths based on a lookup table. Replace this with golang.org/x/image/font
// or freetype for real font measurement.
type ProportionalMeasurer struct {
	widths map[rune]float64
}

var fontSizeRe = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*px`)

func (m ProportionalMeasurer) MeasureText(text string, font string) float64 {
	fontSize := 16.0
	if match := fontSizeRe.FindStringSubmatch(font); match != nil {
		if v, err := strconv.ParseFloat(match[1], 64); err == nil {
			fontSize = v
		}
	}

	scale := fontSize / 16.0
	var width float64
	for _, r := range text {
		if w, ok := m.widths[r]; ok {
			width += w * scale
		} else {
			width += 8.0 * scale // default width
		}
	}
	return width
}

func main() {
	measurer := ProportionalMeasurer{
		widths: map[rune]float64{
			' ': 4, 'a': 8, 'b': 8, 'c': 7, 'd': 8, 'e': 8,
			'f': 5, 'g': 8, 'h': 8, 'i': 4, 'j': 4, 'k': 7,
			'l': 4, 'm': 12, 'n': 8, 'o': 8, 'p': 8, 'q': 8,
			'r': 5, 's': 7, 't': 5, 'u': 8, 'v': 7, 'w': 11,
			'x': 7, 'y': 7, 'z': 7, '.': 4, ',': 4, '!': 4,
		},
	}

	engine := gopretext.NewEngine(measurer)
	text := "implementing a custom text measurer is straightforward."
	font := "16px CustomFont"

	prepared := engine.PrepareWithSegments(text, font)
	result := engine.LayoutWithLines(prepared, 200, 20)

	fmt.Printf("Custom measurer: %d lines\n", result.LineCount)
	for i, line := range result.Lines {
		fmt.Printf("  Line %d (w=%.1f): %q\n", i+1, line.Width, line.Text)
	}
}
