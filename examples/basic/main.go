package main

import (
	"fmt"

	"github.com/iceisfun/gopretext"
)

func main() {
	engine := gopretext.NewEngine(gopretext.FakeMeasurer{})

	text := "The quick brown fox jumps over the lazy dog. This is a longer text to demonstrate line wrapping behavior."
	font := "16px Inter"

	// Phase 1: Prepare (expensive, once per text)
	prepared := engine.PrepareWithSegments(text, font)

	// Phase 2: Layout at different widths (cheap, on every resize)
	for _, width := range []float64{200, 300, 500} {
		result := engine.LayoutWithLines(prepared, width, 19)
		fmt.Printf("--- Width: %.0f → %d lines, height: %.0f ---\n", width, result.LineCount, result.Height)
		for i, line := range result.Lines {
			fmt.Printf("  Line %d (w=%.1f): %q\n", i+1, line.Width, line.Text)
		}
	}
}
