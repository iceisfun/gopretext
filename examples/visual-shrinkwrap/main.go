package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/fogleman/gg"
	"github.com/iceisfun/gopretext"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

// GoFontMeasurer measures text using the Go Regular font via opentype.
type GoFontMeasurer struct {
	face font.Face
}

func NewGoFontMeasurer(size float64) *GoFontMeasurer {
	f, err := opentype.Parse(goregular.TTF)
	if err != nil {
		panic(err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: 0,
	})
	if err != nil {
		panic(err)
	}
	return &GoFontMeasurer{face: face}
}

func (m *GoFontMeasurer) MeasureText(text string, fontStr string) float64 {
	var width float64
	prev := rune(-1)
	for _, r := range text {
		if prev >= 0 {
			width += float64(m.face.Kern(prev, r)) / 64
		}
		adv, ok := m.face.GlyphAdvance(r)
		if ok {
			width += float64(adv) / 64
		}
		prev = r
	}
	return width
}

type message struct {
	text    string
	fromMe  bool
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

	fontStr := fmt.Sprintf("%.0fpx GoRegular", fontSize)
	measurer := NewGoFontMeasurer(fontSize)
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

	// Draw.
	dc := gg.NewContext(int(canvasW), int(canvasH))

	// White background.
	dc.SetColor(color.White)
	dc.Clear()

	// Load font for drawing.
	otFont, _ := opentype.Parse(goregular.TTF)
	face, _ := opentype.NewFace(otFont, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: 0,
	})
	dc.SetFontFace(face)

	annotFace, _ := opentype.NewFace(otFont, &opentype.FaceOptions{
		Size:    10,
		DPI:     72,
		Hinting: 0,
	})

	bubbleColor := color.NRGBA{R: 0xe3, G: 0xf2, B: 0xfd, A: 0xff}
	textColor := color.NRGBA{R: 0x21, G: 0x21, B: 0x21, A: 0xff}
	annotColor := color.NRGBA{R: 0x99, G: 0x99, B: 0x99, A: 0xff}

	y := margin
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
		dc.SetColor(bubbleColor)
		dc.DrawRoundedRectangle(x, y, bubbleW, bubbleH, radius)
		dc.Fill()

		// Draw text lines.
		dc.SetColor(textColor)
		dc.SetFontFace(face)
		for i, line := range b.lines {
			tx := x + padding
			ty := y + padding + float64(i)*lineHeight + lineHeight*0.75
			dc.DrawString(line.Text, tx, ty)
		}

		// Annotate with shrinkwrap width.
		dc.SetColor(annotColor)
		dc.SetFontFace(annotFace)
		annotation := fmt.Sprintf("%.0fpx", b.optimalWidth)
		if b.fromMe {
			dc.DrawString(annotation, x-50, y+bubbleH/2+4)
		} else {
			dc.DrawString(annotation, x+bubbleW+6, y+bubbleH/2+4)
		}

		y += bubbleH + bubbleGap
	}

	if err := dc.SavePNG("shrinkwrap.png"); err != nil {
		panic(err)
	}
	fmt.Println("Generated shrinkwrap.png")
}
