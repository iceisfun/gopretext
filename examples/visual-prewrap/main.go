package main

import (
	"fmt"
	"math"
	"os"

	"github.com/iceisfun/gocanvas"
	"github.com/iceisfun/gopretext"
	"golang.org/x/image/font/gofont/gomono"
)

// CanvasMeasurer implements gopretext.TextMeasurer using a gocanvas canvas.
type CanvasMeasurer struct {
	canvas *gocanvas.Canvas
}

func (m *CanvasMeasurer) MeasureText(text string, _ string) float64 {
	return m.canvas.MeasureText(text).Width
}

func main() {
	const (
		fontSize   = 13.0
		lineHeight = 20.0
		canvasW    = 500.0
		gutterW    = 40.0
		padX       = 12.0
		padY       = 8.0
		topBarH    = 28.0
	)

	codeText := "func fibonacci(n int) int {\n\tif n <= 1 {\n\t\treturn n\n\t}\n\treturn fibonacci(n-1) + fibonacci(n-2)\n}\n\nfunc main() {\n\tfor i := range 10 {\n\t\tfmt.Println(fibonacci(i))\n\t}\n}"

	// Write the embedded font to a temp file for gocanvas.
	tmpFile, err := os.CreateTemp("", "gomono-*.ttf")
	if err != nil {
		panic(fmt.Sprintf("CreateTemp: %v", err))
	}
	tmpFile.Write(gomono.TTF)
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	f, err := gocanvas.LoadFontFile(tmpFile.Name())
	if err != nil {
		panic(fmt.Sprintf("LoadFontFile: %v", err))
	}

	faceCode, err := f.NewFace(fontSize)
	if err != nil {
		panic(fmt.Sprintf("NewFace: %v", err))
	}
	faceLineNum, err := f.NewFace(11)
	if err != nil {
		panic(fmt.Sprintf("NewFace: %v", err))
	}
	faceTitle, err := f.NewFace(12)
	if err != nil {
		panic(fmt.Sprintf("NewFace: %v", err))
	}

	// Create a measurement canvas.
	measureCanvas := gocanvas.New(1, 1)
	measureCanvas.SetFont(faceCode)

	// Set up gopretext engine with pre-wrap mode.
	measurer := &CanvasMeasurer{canvas: measureCanvas}
	engine := gopretext.NewEngine(measurer)
	fontStr := fmt.Sprintf("%.0fpx GoMono", fontSize)

	contentWidth := canvasW - gutterW - 2*padX
	prepared := engine.PrepareWithSegments(codeText, fontStr, gopretext.PrepareOptions{
		WhiteSpace: gopretext.WhiteSpacePreWrap,
	})
	result := engine.LayoutWithLines(prepared, contentWidth, lineHeight)

	// Measure space width for tab stop markers.
	spaceWidth := measurer.MeasureText(" ", fontStr)
	tabStop := spaceWidth * 8

	// Calculate canvas height.
	codeAreaH := padY + float64(result.LineCount)*lineHeight + padY
	canvasH := topBarH + codeAreaH

	c := gocanvas.New(int(canvasW), int(math.Ceil(canvasH)))

	// Dark background.
	c.SetFillColor(gocanvas.Hex("#1E1E1E"))
	c.FillRect(0, 0, canvasW, canvasH)

	// Top bar.
	c.SetFillColor(gocanvas.Hex("#2D2D2D"))
	c.FillRect(0, 0, canvasW, topBarH)

	c.SetFont(faceTitle)
	c.SetFillColor(gocanvas.Hex("#CCCCCC"))
	c.SetTextAlign(gocanvas.TextAlignCenter)
	c.SetTextBaseline(gocanvas.TextBaselineMiddle)
	c.FillText("editor.go \u2014 pre-wrap mode", canvasW/2, topBarH/2)

	// Tab stop marker vertical lines.
	codeStartX := gutterW + padX
	c.SetStrokeColor(gocanvas.Hex("#333333"))
	c.SetLineWidth(0.5)
	for x := codeStartX + tabStop; x < canvasW-padX; x += tabStop {
		c.BeginPath()
		c.MoveTo(x, topBarH)
		c.LineTo(x, canvasH)
		c.Stroke()
	}

	// Gutter separator.
	c.SetStrokeColor(gocanvas.Hex("#333333"))
	c.SetLineWidth(1)
	c.BeginPath()
	c.MoveTo(gutterW, topBarH)
	c.LineTo(gutterW, canvasH)
	c.Stroke()

	// Draw lines.
	c.SetTextBaseline(gocanvas.TextBaselineAlphabetic)
	for i, line := range result.Lines {
		lineY := topBarH + padY + float64(i)*lineHeight + lineHeight*0.75

		// Line number.
		c.SetFont(faceLineNum)
		c.SetFillColor(gocanvas.Hex("#858585"))
		c.SetTextAlign(gocanvas.TextAlignRight)
		c.FillText(fmt.Sprintf("%d", i+1), gutterW-6, lineY)

		// Code text.
		c.SetFont(faceCode)
		c.SetFillColor(gocanvas.Hex("#D4D4D4"))
		c.SetTextAlign(gocanvas.TextAlignLeft)
		c.FillText(line.Text, codeStartX, lineY)
	}

	if err := c.SavePNG("prewrap-editor.png"); err != nil {
		panic(fmt.Sprintf("SavePNG: %v", err))
	}
	fmt.Printf("Generated prewrap-editor.png (%d lines)\n", result.LineCount)
}
