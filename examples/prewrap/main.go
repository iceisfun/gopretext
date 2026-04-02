package main

import (
	"fmt"

	"github.com/iceisfun/gopretext"
)

func main() {
	engine := gopretext.NewEngine(gopretext.FakeMeasurer{})
	font := "16px Monospace"

	text := "function hello() {\n\treturn \"world\"\n}"

	prepared := engine.PrepareWithSegments(text, font, gopretext.PrepareOptions{
		WhiteSpace: gopretext.WhiteSpacePreWrap,
	})

	result := engine.LayoutWithLines(prepared, 400, 20)
	fmt.Printf("Pre-wrap mode: %d lines, height: %.0f\n\n", result.LineCount, result.Height)
	for i, line := range result.Lines {
		fmt.Printf("  Line %d: %q\n", i+1, line.Text)
	}
}
