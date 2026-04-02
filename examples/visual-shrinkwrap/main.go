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

type message struct {
	text   string
	fromMe bool
}

func main() {
	const (
		fontSize   = 14.0
		lineHeight = 20.0
		maxWidth   = 500.0
		padding    = 12.0
		radius     = 12.0
		margin     = 20.0
		canvasW    = 600.0
		bubbleGap  = 10.0
	)

	messages := []message{
		{"Hey!", false},
		{"Did you see the new release?", true},
		{"The key insight is that you can cache word measurements separately from layout results. This gives you the best of both worlds.", false},
		{"Nice 👍", true},
		{"Performance is critical for this kind of library.", false},
	}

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
	faceAnnot, err := f.NewFace(10)
	if err != nil {
		panic(fmt.Sprintf("NewFace: %v", err))
	}

	// Create a measurement canvas.
	measureCanvas := gocanvas.New(1, 1)
	measureCanvas.SetFont(faceText)

	fontStr := fmt.Sprintf("%.0fpx GoRegular", fontSize)
	measurer := &CanvasMeasurer{canvas: measureCanvas}
	engine := gopretext.NewEngine(measurer)

	// Prepare all messages and compute shrinkwrap widths.
	type bubble struct {
		prepared     *gopretext.PreparedTextWithSegments
		optimalWidth float64
		lines        []gopretext.LayoutLine
		fromMe       bool
	}

	var bubbles []bubble
	for _, msg := range messages {
		prepared := engine.PrepareWithSegments(msg.text, fontStr)
		result := engine.Layout(&prepared.PreparedText, maxWidth, lineHeight)
		targetLineCount := result.LineCount

		// Binary search for narrowest width preserving line count.
		lo, hi := 1.0, maxWidth
		for lo < hi {
			mid := math.Floor((lo + hi) / 2)
			if engine.Layout(&prepared.PreparedText, mid, lineHeight).LineCount == targetLineCount {
				hi = mid
			} else {
				lo = mid + 1
			}
		}
		optimalWidth := lo

		linesResult := engine.LayoutWithLines(prepared, optimalWidth, lineHeight)
		bubbles = append(bubbles, bubble{
			prepared:     prepared,
			optimalWidth: optimalWidth,
			lines:        linesResult.Lines,
			fromMe:       msg.fromMe,
		})
	}

	// Calculate canvas height.
	totalH := margin
	for _, b := range bubbles {
		bubbleH := padding*2 + float64(len(b.lines))*lineHeight
		totalH += bubbleH + bubbleGap
	}
	totalH += margin - bubbleGap // remove last gap, add bottom margin
	canvasH := totalH

	c := gocanvas.New(int(canvasW), int(math.Ceil(canvasH)))

	bubbleColor := gocanvas.RGB(0xe3, 0xf2, 0xfd)
	textColor := gocanvas.RGB(0x21, 0x21, 0x21)
	annotColor := gocanvas.RGB(0x99, 0x99, 0x99)

	y := float64(margin)
	for _, b := range bubbles {
		bubbleW := b.optimalWidth + padding*2
		bubbleH := padding*2 + float64(len(b.lines))*lineHeight

		var x float64
		if b.fromMe {
			x = canvasW - margin - bubbleW
		} else {
			x = margin
		}

		// Draw rounded rectangle bubble.
		c.SetFillColor(bubbleColor)
		c.FillRoundRect(x, y, bubbleW, bubbleH, radius)

		// Draw text lines.
		c.SetFillColor(textColor)
		c.SetFont(faceText)
		c.SetTextAlign(gocanvas.TextAlignLeft)
		c.SetTextBaseline(gocanvas.TextBaselineAlphabetic)
		for i, line := range b.lines {
			tx := x + padding
			ty := y + padding + float64(i)*lineHeight + lineHeight*0.75
			c.FillText(line.Text, tx, ty)
		}

		// Annotate with shrinkwrap width.
		c.SetFillColor(annotColor)
		c.SetFont(faceAnnot)
		c.SetTextAlign(gocanvas.TextAlignLeft)
		c.SetTextBaseline(gocanvas.TextBaselineAlphabetic)
		annotation := fmt.Sprintf("%.0fpx", b.optimalWidth)
		if b.fromMe {
			c.FillText(annotation, x-50, y+bubbleH/2+4)
		} else {
			c.FillText(annotation, x+bubbleW+6, y+bubbleH/2+4)
		}

		y += bubbleH + bubbleGap
	}

	if err := c.SavePNG("shrinkwrap.png"); err != nil {
		panic(err)
	}
	fmt.Println("Generated shrinkwrap.png")
}
