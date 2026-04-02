package main

import (
	"fmt"
	"math"
	"os"

	"github.com/iceisfun/gocanvas"
	"github.com/iceisfun/gopretext"
	"golang.org/x/image/font/gofont/goregular"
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
		fontSize   = 14.0
		lineHeight = 20.0
		canvasW    = 700.0
		margin     = 20.0
		labelH     = 20.0
		lineNumW   = 24.0
	)

	// Write the embedded font to a temp file for gocanvas.
	tmpFile, err := os.CreateTemp("", "goregular-*.ttf")
	if err != nil {
		panic(fmt.Sprintf("CreateTemp: %v", err))
	}
	tmpFile.Write(goregular.TTF)
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	f, err := gocanvas.LoadFontFile(tmpFile.Name())
	if err != nil {
		panic(fmt.Sprintf("LoadFontFile: %v", err))
	}

	faceText, err := f.NewFace(fontSize)
	if err != nil {
		panic(fmt.Sprintf("NewFace: %v", err))
	}
	faceLabel, err := f.NewFace(11)
	if err != nil {
		panic(fmt.Sprintf("NewFace: %v", err))
	}
	faceLineNum, err := f.NewFace(10)
	if err != nil {
		panic(fmt.Sprintf("NewFace: %v", err))
	}

	// Create a temporary canvas for measurement.
	measureCanvas := gocanvas.New(1, 1)
	measureCanvas.SetFont(faceText)

	// Set up the gopretext engine with the canvas measurer.
	measurer := &CanvasMeasurer{canvas: measureCanvas}
	engine := gopretext.NewEngine(measurer)

	text := "The quick brown fox jumps over the lazy dog. Performance is critical " +
		"for this kind of library \u2014 if you can\u2019t measure hundreds of text blocks " +
		"per frame, it\u2019s not useful for real applications."
	fontStr := fmt.Sprintf("%.0fpx GoRegular", fontSize)

	widths := []float64{150, 250, 400, 600}

	// Prepare text once, then lay out at each width.
	prepared := engine.PrepareWithSegments(text, fontStr)

	type block struct {
		width     float64
		lines     []gopretext.LayoutLine
		lineCount int
		height    float64
		blockH    float64 // total block height including padding
	}

	var blocks []block
	totalH := margin // top margin
	for _, w := range widths {
		result := engine.LayoutWithLines(prepared, w, lineHeight)
		textH := float64(result.LineCount) * lineHeight
		bh := labelH + 8 + textH + 12 // label + gap + text + bottom pad
		blocks = append(blocks, block{
			width:     w,
			lines:     result.Lines,
			lineCount: result.LineCount,
			height:    result.Height,
			blockH:    bh,
		})
		totalH += bh + margin
	}

	canvasH := totalH
	c := gocanvas.New(int(canvasW), int(math.Ceil(canvasH)))

	y := margin
	for _, b := range blocks {
		// Label above the container.
		c.SetFont(faceLabel)
		c.SetFillColor(gocanvas.RGB(77, 77, 77))
		c.SetTextAlign(gocanvas.TextAlignLeft)
		c.SetTextBaseline(gocanvas.TextBaselineMiddle)
		label := fmt.Sprintf("Width: %.0fpx \u2192 %d lines, height: %.0fpx", b.width, b.lineCount, b.height)
		c.FillText(label, margin, y+labelH*0.5)
		y += labelH + 4

		boxX := margin + lineNumW
		boxY := y
		boxW := b.width
		boxH := float64(b.lineCount)*lineHeight + 8

		// Light gray container rectangle.
		c.SetFillColor(gocanvas.RGB(240, 240, 240))
		c.FillRect(boxX, boxY, boxW, boxH)

		// Draw each line of text.
		c.SetTextBaseline(gocanvas.TextBaselineAlphabetic)
		for i, line := range b.lines {
			lineY := boxY + 4 + float64(i)*lineHeight + lineHeight*0.75

			// Line number in the left margin.
			c.SetFont(faceLineNum)
			c.SetFillColor(gocanvas.RGB(153, 153, 153))
			c.SetTextAlign(gocanvas.TextAlignRight)
			c.FillText(fmt.Sprintf("%d", i+1), boxX-4, lineY)

			// Text content.
			c.SetFont(faceText)
			c.SetFillColor(gocanvas.RGB(26, 26, 26))
			c.SetTextAlign(gocanvas.TextAlignLeft)
			c.FillText(line.Text, boxX+4, lineY)

			// Red line-break boundary at the bottom of each line (except last).
			if i < len(b.lines)-1 {
				breakY := boxY + 4 + float64(i+1)*lineHeight
				c.SetStrokeColor(gocanvas.RGB(230, 51, 51))
				c.SetLineWidth(0.5)
				c.BeginPath()
				c.MoveTo(boxX, breakY)
				c.LineTo(boxX+boxW, breakY)
				c.Stroke()
			}
		}

		// Container outline.
		c.SetStrokeColor(gocanvas.RGB(204, 204, 204))
		c.SetLineWidth(1)
		c.StrokeRect(boxX, boxY, boxW, boxH)

		y += boxH + margin
	}

	if err := c.SavePNG("wrap-comparison.png"); err != nil {
		panic(fmt.Sprintf("SavePNG: %v", err))
	}
	fmt.Println("Generated wrap-comparison.png")
}
