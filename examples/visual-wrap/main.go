package main

import (
	"fmt"
	"math"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	"github.com/iceisfun/gopretext"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// GoFontMeasurer implements gopretext.TextMeasurer using an opentype font face.
type GoFontMeasurer struct {
	face font.Face
}

func (m *GoFontMeasurer) MeasureText(text string, _ string) float64 {
	advance := font.MeasureString(m.face, text)
	return fixedToFloat(advance)
}

func fixedToFloat(v fixed.Int26_6) float64 {
	return float64(v) / 64.0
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

	// Parse the Go Regular font for use with both gg and gopretext.
	otFont, err := opentype.Parse(goregular.TTF)
	if err != nil {
		panic(fmt.Sprintf("opentype.Parse: %v", err))
	}
	face, err := opentype.NewFace(otFont, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic(fmt.Sprintf("opentype.NewFace: %v", err))
	}
	defer face.Close()

	// truetype face for gg (it needs *truetype.Font for SetFontFace).
	ttFont, err := truetype.Parse(goregular.TTF)
	if err != nil {
		panic(fmt.Sprintf("truetype.Parse: %v", err))
	}
	ttFace := truetype.NewFace(ttFont, &truetype.Options{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	defer ttFace.Close()

	// Small font for labels and line numbers.
	ttLabelFace := truetype.NewFace(ttFont, &truetype.Options{
		Size:    11,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	defer ttLabelFace.Close()

	ttLineNumFace := truetype.NewFace(ttFont, &truetype.Options{
		Size:    10,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	defer ttLineNumFace.Close()

	// Set up the gopretext engine with the real font measurer.
	measurer := &GoFontMeasurer{face: face}
	engine := gopretext.NewEngine(measurer)

	text := "The quick brown fox jumps over the lazy dog. Performance is critical " +
		"for this kind of library \u2014 if you can\u2019t measure hundreds of text blocks " +
		"per frame, it\u2019s not useful for real applications."
	fontStr := fmt.Sprintf("%.0fpx GoRegular", fontSize)

	widths := []float64{150, 250, 400, 600}

	// Prepare text once, then lay out at each width.
	prepared := engine.PrepareWithSegments(text, fontStr)

	type block struct {
		width      float64
		lines      []gopretext.LayoutLine
		lineCount  int
		height     float64
		blockH     float64 // total block height including padding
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
	dc := gg.NewContext(int(canvasW), int(math.Ceil(canvasH)))

	// White background.
	dc.SetRGB(1, 1, 1)
	dc.Clear()

	y := margin
	for _, b := range blocks {
		// Label above the container.
		dc.SetFontFace(ttLabelFace)
		dc.SetRGB(0.3, 0.3, 0.3)
		label := fmt.Sprintf("Width: %.0fpx \u2192 %d lines, height: %.0fpx", b.width, b.lineCount, b.height)
		dc.DrawStringAnchored(label, margin, y+labelH*0.75, 0, 0.5)
		y += labelH + 4

		boxX := margin + lineNumW
		boxY := y
		boxW := b.width
		boxH := float64(b.lineCount)*lineHeight + 8

		// Light gray container rectangle.
		dc.SetRGB(0.941, 0.941, 0.941) // #f0f0f0
		dc.DrawRectangle(boxX, boxY, boxW, boxH)
		dc.Fill()

		// Draw each line of text.
		for i, line := range b.lines {
			lineY := boxY + 4 + float64(i)*lineHeight + lineHeight*0.75

			// Line number in the left margin.
			dc.SetFontFace(ttLineNumFace)
			dc.SetRGB(0.6, 0.6, 0.6)
			dc.DrawStringAnchored(fmt.Sprintf("%d", i+1), boxX-4, lineY, 1, 0.5)

			// Text content.
			dc.SetFontFace(ttFace)
			dc.SetRGB(0.1, 0.1, 0.1)
			dc.DrawString(line.Text, boxX+4, lineY)

			// Red line-break boundary at the bottom of each line (except last).
			if i < len(b.lines)-1 {
				breakY := boxY + 4 + float64(i+1)*lineHeight
				dc.SetRGB(0.9, 0.2, 0.2)
				dc.SetLineWidth(0.5)
				dc.DrawLine(boxX, breakY, boxX+boxW, breakY)
				dc.Stroke()
			}
		}

		// Container outline.
		dc.SetRGB(0.8, 0.8, 0.8)
		dc.SetLineWidth(1)
		dc.DrawRectangle(boxX, boxY, boxW, boxH)
		dc.Stroke()

		y += boxH + margin
	}

	if err := dc.SavePNG("wrap-comparison.png"); err != nil {
		panic(fmt.Sprintf("SavePNG: %v", err))
	}
	fmt.Println("Generated wrap-comparison.png")
}
