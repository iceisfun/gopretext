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
	faceTitle, err := f.NewFace(16)
	if err != nil {
		panic(fmt.Sprintf("NewFace: %v", err))
	}
	faceFooter, err := f.NewFace(10)
	if err != nil {
		panic(fmt.Sprintf("NewFace: %v", err))
	}

	// Create a measurement canvas.
	measureCanvas := gocanvas.New(1, 1)
	measureCanvas.SetFont(faceText)

	measurer := &CanvasMeasurer{canvas: measureCanvas}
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
	c := gocanvas.New(int(canvasW), int(canvasH))

	// Title.
	c.SetFont(faceTitle)
	c.SetFillColor(gocanvas.RGB(0x33, 0x33, 0x33))
	c.SetTextAlign(gocanvas.TextAlignCenter)
	c.SetTextBaseline(gocanvas.TextBaselineMiddle)
	c.FillText("Two-Column Layout with Obstacle", canvasW/2, 28)

	// Column outlines (light gray).
	c.SetStrokeColor(gocanvas.RGB(0xCC, 0xCC, 0xCC))
	c.SetLineWidth(1)
	c.StrokeRect(leftColX, topY, leftColW, bottomY-topY)
	c.StrokeRect(rightColX, topY, rightColW, bottomY-topY)

	// Circle obstacle: fill then stroke.
	c.SetFillColor(gocanvas.RGB(0xFF, 0xF3, 0xE0)) // light orange fill
	c.BeginPath()
	c.Arc(circleCX, circleCY, circleR, 0, 2*math.Pi)
	c.Fill()
	c.SetStrokeColor(gocanvas.RGB(0xFF, 0x98, 0x00)) // orange stroke
	c.SetLineWidth(2)
	c.BeginPath()
	c.Arc(circleCX, circleCY, circleR, 0, 2*math.Pi)
	c.Stroke()

	// Draw text lines.
	c.SetFont(faceText)
	c.SetTextAlign(gocanvas.TextAlignLeft)
	c.SetTextBaseline(gocanvas.TextBaselineAlphabetic)

	leftColor := gocanvas.RGB(0x15, 0x65, 0xC0)  // blue
	rightColor := gocanvas.RGB(0x2E, 0x7D, 0x32) // green

	for _, l := range lines {
		if l.column == 0 {
			c.SetFillColor(leftColor)
		} else {
			c.SetFillColor(rightColor)
		}
		c.FillText(l.text, l.x, l.y+lineHeight*0.75)
	}

	// Footer.
	c.SetFont(faceFooter)
	c.SetFillColor(gocanvas.RGB(0x99, 0x99, 0x99))
	c.SetTextAlign(gocanvas.TextAlignCenter)
	c.SetTextBaseline(gocanvas.TextBaselineMiddle)
	c.FillText("Generated with gopretext LayoutNextLine", canvasW/2, canvasH-10)

	if err := c.SavePNG("multicolumn.png"); err != nil {
		panic(err)
	}
	fmt.Println("Generated multicolumn.png")
}
