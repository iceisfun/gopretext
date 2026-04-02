package main

import (
	"fmt"
	"math"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	"github.com/iceisfun/gopretext"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// MonoMeasurer implements gopretext.TextMeasurer using an opentype monospace face.
type MonoMeasurer struct {
	face *opentype.Face
}

func (m MonoMeasurer) MeasureText(text string, fontStr string) float64 {
	var advance fixed.Int26_6
	prev := rune(-1)
	for _, r := range text {
		if prev >= 0 {
			advance += m.face.Kern(prev, r)
		}
		a, ok := m.face.GlyphAdvance(r)
		if ok {
			advance += a
		}
		prev = r
	}
	return float64(advance) / 64.0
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

	// Parse Go Mono font.
	otFont, err := opentype.Parse(gomono.TTF)
	if err != nil {
		panic(fmt.Sprintf("opentype.Parse: %v", err))
	}
	faceIface, err := opentype.NewFace(otFont, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic(fmt.Sprintf("opentype.NewFace: %v", err))
	}
	defer faceIface.Close()
	face := faceIface.(*opentype.Face)

	// truetype face for gg drawing.
	ttFont, err := truetype.Parse(gomono.TTF)
	if err != nil {
		panic(fmt.Sprintf("truetype.Parse: %v", err))
	}
	ttCodeFace := truetype.NewFace(ttFont, &truetype.Options{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	defer ttCodeFace.Close()

	ttLineNumFace := truetype.NewFace(ttFont, &truetype.Options{
		Size:    11,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	defer ttLineNumFace.Close()

	// Sans face for the top bar title (use Go Regular via gomono's truetype).
	// We'll just reuse the mono font for the title since we only have gomono.
	ttTitleFace := truetype.NewFace(ttFont, &truetype.Options{
		Size:    12,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	defer ttTitleFace.Close()

	// Set up gopretext engine with pre-wrap mode.
	measurer := MonoMeasurer{face: face}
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

	dc := gg.NewContext(int(canvasW), int(math.Ceil(canvasH)))

	// Dark background.
	dc.SetHexColor("#1E1E1E")
	dc.Clear()

	// Top bar.
	dc.SetHexColor("#2D2D2D")
	dc.DrawRectangle(0, 0, canvasW, topBarH)
	dc.Fill()

	dc.SetFontFace(ttTitleFace)
	dc.SetHexColor("#CCCCCC")
	dc.DrawStringAnchored("editor.go \u2014 pre-wrap mode", canvasW/2, topBarH/2, 0.5, 0.4)

	// Tab stop marker vertical lines.
	codeStartX := gutterW + padX
	dc.SetHexColor("#333333")
	dc.SetLineWidth(0.5)
	for x := codeStartX + tabStop; x < canvasW-padX; x += tabStop {
		dc.DrawLine(x, topBarH, x, canvasH)
		dc.Stroke()
	}

	// Gutter separator.
	dc.SetHexColor("#333333")
	dc.SetLineWidth(1)
	dc.DrawLine(gutterW, topBarH, gutterW, canvasH)
	dc.Stroke()

	// Draw lines.
	for i, line := range result.Lines {
		lineY := topBarH + padY + float64(i)*lineHeight + lineHeight*0.75

		// Line number.
		dc.SetFontFace(ttLineNumFace)
		dc.SetHexColor("#858585")
		dc.DrawStringAnchored(fmt.Sprintf("%d", i+1), gutterW-6, lineY, 1, 0.4)

		// Code text.
		dc.SetFontFace(ttCodeFace)
		dc.SetHexColor("#D4D4D4")
		dc.DrawString(line.Text, codeStartX, lineY)
	}

	if err := dc.SavePNG("prewrap-editor.png"); err != nil {
		panic(fmt.Sprintf("SavePNG: %v", err))
	}
	fmt.Printf("Generated prewrap-editor.png (%d lines)\n", result.LineCount)
}
