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
	face *opentype.Face
}

func (m GoFontMeasurer) MeasureText(text string, fontStr string) float64 {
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

type scriptBlock struct {
	label string
	text  string
}

func main() {
	const (
		fontSize   = 14.0
		lineHeight = 20.0
		boxWidth   = 300.0
		canvasW    = 380.0
		margin     = 20.0
		boxPadX    = 8.0
		boxPadY    = 6.0
		headerH    = 22.0
		noteH      = 48.0
	)

	// Parse the Go Regular font.
	otFont, err := opentype.Parse(goregular.TTF)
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

	ttHeaderFace := truetype.NewFace(ttFont, &truetype.Options{
		Size:    12,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	defer ttHeaderFace.Close()

	ttNoteFace := truetype.NewFace(ttFont, &truetype.Options{
		Size:    10,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	defer ttNoteFace.Close()

	// Set up gopretext engine.
	measurer := GoFontMeasurer{face: face}
	engine := gopretext.NewEngine(measurer)
	fontStr := fmt.Sprintf("%.0fpx GoRegular", fontSize)

	blocks := []scriptBlock{
		{"Latin", "The quick brown fox jumps over the lazy dog. Performance is critical for this kind of library."},
		{"CJK (Chinese)", "这是一段中文文本，用于测试文本布局库对中日韩字符的支持。每个字符之间都可以断行。"},
		{"CJK (Japanese)", "これはテキストレイアウトライブラリのテストです。日本語のテキストを正しく処理できるか確認します。"},
		{"Arabic", "هذا النص باللغة العربية لاختبار دعم الاتجاه من اليمين إلى اليسار في مكتبة تخطيط النص"},
		{"Mixed (EN+AR+CJK)", "Hello مرحبا 你好 こんにちは — a greeting in four scripts!"},
		{"Soft Hyphens", "trans\u00ADport\u00ADa\u00ADtion in\u00ADfra\u00ADstruc\u00ADture im\u00ADple\u00ADmen\u00ADta\u00ADtion"},
	}

	// Prepare all blocks and compute total canvas height.
	type renderedBlock struct {
		label     string
		lines     []gopretext.LayoutLine
		lineCount int
	}

	var rendered []renderedBlock
	totalH := margin + noteH // top margin + bottom note
	for _, b := range blocks {
		prepared := engine.PrepareWithSegments(b.text, fontStr)
		result := engine.LayoutWithLines(prepared, boxWidth-2*boxPadX, lineHeight)
		rb := renderedBlock{
			label:     b.label,
			lines:     result.Lines,
			lineCount: result.LineCount,
		}
		rendered = append(rendered, rb)
		blockH := headerH + boxPadY + float64(rb.lineCount)*lineHeight + boxPadY
		totalH += blockH + margin
	}

	canvasH := totalH
	dc := gg.NewContext(int(canvasW), int(math.Ceil(canvasH)))

	// White background.
	dc.SetRGB(1, 1, 1)
	dc.Clear()

	boxX := (canvasW - boxWidth) / 2.0
	y := margin

	for _, rb := range rendered {
		// Header label.
		dc.SetFontFace(ttHeaderFace)
		dc.SetRGB(0.2, 0.2, 0.2)
		headerText := fmt.Sprintf("%s — %d line(s)", rb.label, rb.lineCount)
		dc.DrawString(headerText, boxX, y+headerH*0.75)
		y += headerH

		// Light background box.
		boxH := boxPadY + float64(rb.lineCount)*lineHeight + boxPadY
		dc.SetHexColor("#F5F5F5")
		dc.DrawRoundedRectangle(boxX, y, boxWidth, boxH, 3)
		dc.Fill()

		// Box outline.
		dc.SetHexColor("#DDDDDD")
		dc.SetLineWidth(1)
		dc.DrawRoundedRectangle(boxX, y, boxWidth, boxH, 3)
		dc.Stroke()

		// Draw each line.
		for i, line := range rb.lines {
			lineY := y + boxPadY + float64(i)*lineHeight + lineHeight*0.75

			// Text.
			dc.SetFontFace(ttFace)
			dc.SetRGB(0.1, 0.1, 0.1)
			dc.DrawString(line.Text, boxX+boxPadX, lineY)

			// Separator line between text lines (not after the last).
			if i < rb.lineCount-1 {
				sepY := y + boxPadY + float64(i+1)*lineHeight
				dc.SetHexColor("#E0E0E0")
				dc.SetLineWidth(0.5)
				dc.DrawLine(boxX+boxPadX, sepY, boxX+boxWidth-boxPadX, sepY)
				dc.Stroke()
			}
		}

		y += boxH + margin
	}

	// Note at bottom about non-Latin rendering.
	dc.SetFontFace(ttNoteFace)
	dc.SetRGB(0.5, 0.5, 0.5)
	dc.DrawStringWrapped(
		"Note: Non-Latin scripts render as .notdef glyphs (Go Regular lacks CJK/Arabic coverage), "+
			"but the line breaks and measured widths are correct.",
		canvasW/2, y, 0.5, 0, canvasW-2*margin, 1.4, gg.AlignCenter,
	)

	if err := dc.SavePNG("scripts.png"); err != nil {
		panic(fmt.Sprintf("SavePNG: %v", err))
	}
	fmt.Println("Generated scripts.png")
}
