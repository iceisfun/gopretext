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
	faceHeader, err := f.NewFace(12)
	if err != nil {
		panic(fmt.Sprintf("NewFace: %v", err))
	}
	faceNote, err := f.NewFace(10)
	if err != nil {
		panic(fmt.Sprintf("NewFace: %v", err))
	}

	// Create a measurement canvas.
	measureCanvas := gocanvas.New(1, 1)
	measureCanvas.SetFont(faceText)

	measurer := &CanvasMeasurer{canvas: measureCanvas}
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
	c := gocanvas.New(int(canvasW), int(math.Ceil(canvasH)))

	boxX := (canvasW - boxWidth) / 2.0
	y := margin

	for _, rb := range rendered {
		// Header label.
		c.SetFont(faceHeader)
		c.SetFillColor(gocanvas.RGB(51, 51, 51))
		c.SetTextAlign(gocanvas.TextAlignLeft)
		c.SetTextBaseline(gocanvas.TextBaselineAlphabetic)
		headerText := fmt.Sprintf("%s — %d line(s)", rb.label, rb.lineCount)
		c.FillText(headerText, boxX, y+headerH*0.75)
		y += headerH

		// Light background box.
		boxH := boxPadY + float64(rb.lineCount)*lineHeight + boxPadY
		c.SetFillColor(gocanvas.RGB(0xF5, 0xF5, 0xF5))
		c.FillRoundRect(boxX, y, boxWidth, boxH, 3)

		// Box outline.
		c.SetStrokeColor(gocanvas.RGB(0xDD, 0xDD, 0xDD))
		c.SetLineWidth(1)
		c.StrokeRoundRect(boxX, y, boxWidth, boxH, 3)

		// Draw each line.
		for i, line := range rb.lines {
			lineY := y + boxPadY + float64(i)*lineHeight + lineHeight*0.75

			// Text.
			c.SetFont(faceText)
			c.SetFillColor(gocanvas.RGB(26, 26, 26))
			c.SetTextAlign(gocanvas.TextAlignLeft)
			c.SetTextBaseline(gocanvas.TextBaselineAlphabetic)
			c.FillText(line.Text, boxX+boxPadX, lineY)

			// Separator line between text lines (not after the last).
			if i < rb.lineCount-1 {
				sepY := y + boxPadY + float64(i+1)*lineHeight
				c.SetStrokeColor(gocanvas.RGB(0xE0, 0xE0, 0xE0))
				c.SetLineWidth(0.5)
				c.BeginPath()
				c.MoveTo(boxX+boxPadX, sepY)
				c.LineTo(boxX+boxWidth-boxPadX, sepY)
				c.Stroke()
			}
		}

		y += boxH + margin
	}

	// Note at bottom about non-Latin rendering.
	c.SetFont(faceNote)
	c.SetFillColor(gocanvas.RGB(128, 128, 128))
	c.SetTextAlign(gocanvas.TextAlignCenter)
	c.SetTextBaseline(gocanvas.TextBaselineAlphabetic)
	note1 := "Note: Non-Latin scripts render as .notdef glyphs (Go Regular lacks"
	note2 := "CJK/Arabic coverage), but the line breaks and measured widths are correct."
	c.FillText(note1, canvasW/2, y)
	c.FillText(note2, canvasW/2, y+14)

	if err := c.SavePNG("scripts.png"); err != nil {
		panic(fmt.Sprintf("SavePNG: %v", err))
	}
	fmt.Println("Generated scripts.png")
}
