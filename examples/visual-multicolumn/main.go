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

func (m *GoFontMeasurer) MeasureText(text string, _ string) float64 {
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

// circleIntersection returns the left and right x-edges where a horizontal
// line at the given y intersects a circle at (cx, cy) with radius r.
func circleIntersection(y, cx, cy, r float64) (leftEdge, rightEdge float64, intersects bool) {
	dy := y - cy
	if math.Abs(dy) >= r {
		return 0, 0, false
	}
	dx := math.Sqrt(r*r - dy*dy)
	return cx - dx, cx + dx, true
}

func main() {
	const (
		fontSize   = 13.0
		lineHeight = 18.0
		canvasW    = 700.0
		canvasH    = 500.0

		// Column geometry.
		leftColX  = 30.0
		leftColW  = 290.0
		rightColX = 380.0
		rightColW = 290.0
		topY      = 50.0
		bottomY   = 480.0

		// Circle obstacle.
		circleCX = 350.0
		circleCY = 200.0
		circleR  = 80.0
	)

	text := "Typography is the art and technique of arranging type to make written language legible, " +
		"readable and appealing when displayed. The arrangement of type involves selecting typefaces, " +
		"point sizes, line lengths, line-spacing, and letter-spacing, and adjusting the space between " +
		"pairs of letters. The term typography is also applied to the style, arrangement, and appearance " +
		"of the letters, numbers, and symbols created by the process. Type design is a closely related " +
		"craft, sometimes considered part of typography; most typographers do not design typefaces, and " +
		"some type designers do not consider themselves typographers. Typography also may be used as an " +
		"ornamental and decorative device, unrelated to the communication of information."

	// Set up font and engine.
	otFont, err := opentype.Parse(goregular.TTF)
	if err != nil {
		panic(err)
	}
	face, err := opentype.NewFace(otFont, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic(err)
	}
	defer face.Close()

	measurer := &GoFontMeasurer{face: face}
	engine := gopretext.NewEngine(measurer)
	fontStr := fmt.Sprintf("%.0fpx GoRegular", fontSize)
	prepared := engine.PrepareWithSegments(text, fontStr)

	// Lay out lines across two columns using LayoutNextLine with variable widths.
	type drawnLine struct {
		text   string
		x, y   float64
		column int // 0 = left, 1 = right
	}

	var lines []drawnLine
	cursor := gopretext.LayoutCursor{}
	column := 0
	y := topY

	for {
		if column == 0 && y+lineHeight > bottomY {
			// Left column full, switch to right.
			column = 1
			y = topY
		}
		if column == 1 && y+lineHeight > bottomY {
			break // both columns full
		}

		// Calculate available width at this y, accounting for the circle.
		var maxWidth float64
		lineCenter := y + lineHeight/2.0

		if column == 0 {
			maxWidth = leftColW
			if leftEdge, _, ok := circleIntersection(lineCenter, circleCX, circleCY, circleR); ok {
				if leftEdge < leftColX+leftColW {
					avail := leftEdge - leftColX
					if avail < 20 {
						// Too narrow, skip this line position.
						y += lineHeight
						continue
					}
					maxWidth = avail
				}
			}
		} else {
			maxWidth = rightColW
			if _, rightEdge, ok := circleIntersection(lineCenter, circleCX, circleCY, circleR); ok {
				if rightEdge > rightColX {
					avail := rightColX + rightColW - rightEdge
					if avail < 20 {
						y += lineHeight
						continue
					}
					maxWidth = avail
				}
			}
		}

		line := engine.LayoutNextLine(prepared, cursor, maxWidth)
		if line == nil {
			break
		}

		var x float64
		if column == 0 {
			x = leftColX
		} else {
			if _, rightEdge, ok := circleIntersection(lineCenter, circleCX, circleCY, circleR); ok && rightEdge > rightColX {
				x = rightEdge
			} else {
				x = rightColX
			}
		}

		lines = append(lines, drawnLine{
			text:   line.Text,
			x:      x,
			y:      y,
			column: column,
		})

		cursor = line.End
		y += lineHeight
	}

	// Draw everything.
	dc := gg.NewContext(int(canvasW), int(canvasH))

	// White background.
	dc.SetColor(color.White)
	dc.Clear()

	// Title.
	titleFace, _ := opentype.NewFace(otFont, &opentype.FaceOptions{
		Size: 16, DPI: 72, Hinting: font.HintingFull,
	})
	dc.SetFontFace(titleFace)
	dc.SetColor(color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 0xFF})
	dc.DrawStringAnchored("Two-Column Layout with Obstacle", canvasW/2, 28, 0.5, 0.5)

	// Column outlines (light gray).
	dc.SetColor(color.NRGBA{R: 0xCC, G: 0xCC, B: 0xCC, A: 0xFF})
	dc.SetLineWidth(1)
	dc.DrawRectangle(leftColX, topY, leftColW, bottomY-topY)
	dc.Stroke()
	dc.DrawRectangle(rightColX, topY, rightColW, bottomY-topY)
	dc.Stroke()

	// Circle obstacle: fill then stroke.
	dc.SetColor(color.NRGBA{R: 0xFF, G: 0xF3, B: 0xE0, A: 0xFF}) // light orange fill
	dc.DrawCircle(circleCX, circleCY, circleR)
	dc.Fill()
	dc.SetColor(color.NRGBA{R: 0xFF, G: 0x98, B: 0x00, A: 0xFF}) // orange stroke
	dc.SetLineWidth(2)
	dc.DrawCircle(circleCX, circleCY, circleR)
	dc.Stroke()

	// Draw text lines.
	textFace, _ := opentype.NewFace(otFont, &opentype.FaceOptions{
		Size: fontSize, DPI: 72, Hinting: font.HintingFull,
	})
	dc.SetFontFace(textFace)

	leftColor := color.NRGBA{R: 0x15, G: 0x65, B: 0xC0, A: 0xFF}  // blue
	rightColor := color.NRGBA{R: 0x2E, G: 0x7D, B: 0x32, A: 0xFF} // green

	for _, l := range lines {
		if l.column == 0 {
			dc.SetColor(leftColor)
		} else {
			dc.SetColor(rightColor)
		}
		dc.DrawString(l.text, l.x, l.y+lineHeight*0.75)
	}

	// Footer.
	footerFace, _ := opentype.NewFace(otFont, &opentype.FaceOptions{
		Size: 10, DPI: 72, Hinting: font.HintingFull,
	})
	dc.SetFontFace(footerFace)
	dc.SetColor(color.NRGBA{R: 0x99, G: 0x99, B: 0x99, A: 0xFF})
	dc.DrawStringAnchored("Generated with gopretext LayoutNextLine", canvasW/2, canvasH-10, 0.5, 0.5)

	if err := dc.SavePNG("multicolumn.png"); err != nil {
		panic(err)
	}
	fmt.Println("Generated multicolumn.png")
}
