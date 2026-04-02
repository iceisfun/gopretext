package gopretext

import (
	"fmt"
	"math"
)

// FitConstraints configures a FitText search for the largest font size that
// makes text fit within a rectangular region. At minimum, MaxWidth and
// MaxHeight must be set; all other fields have usable defaults.
type FitConstraints struct {
	// MinSize is the smallest font size to consider (default 1).
	MinSize float64

	// MaxSize is the largest font size to consider (default 200).
	MaxSize float64

	// MaxWidth is the container width in pixels. Required.
	MaxWidth float64

	// MaxHeight is the container height in pixels. Required.
	MaxHeight float64

	// MaxLines limits the number of wrapped lines regardless of whether the
	// text would fit vertically. Zero means no line-count limit.
	MaxLines int

	// Precision controls the binary search granularity in points. The search
	// stops when the candidate range is narrower than Precision. Default 0.5.
	Precision float64

	// LineHeight derives the CSS line-height from the current candidate font
	// size. If nil, defaults to fontSize * 1.2.
	LineHeight func(fontSize float64) float64

	// Font builds the font string passed to TextMeasurer.MeasureText from
	// the current candidate font size. If nil, defaults to producing
	// "Xpx sans-serif" where X is the size.
	Font func(fontSize float64) string

	// WhiteSpace selects the white-space mode. Defaults to WhiteSpaceNormal.
	WhiteSpace WhiteSpaceMode
}

// FitResult holds the outcome of a FitText search.
type FitResult struct {
	// FontSize is the largest font size that satisfies the constraints.
	FontSize float64

	// Font is the font string produced by the constraints' Font function at
	// the winning FontSize.
	Font string

	// LineCount is the number of wrapped lines at the winning size.
	LineCount int

	// Height is the total block height at the winning size.
	Height float64

	// NaturalWidth is the intrinsic width of the widest line at the winning
	// size, useful for horizontal centering within the container.
	NaturalWidth float64

	// Prepared is the PreparedTextWithSegments at the winning font size,
	// ready for immediate rendering without re-preparation.
	Prepared *PreparedTextWithSegments
}

func (c *FitConstraints) defaults() {
	if c.MinSize <= 0 {
		c.MinSize = 1
	}
	if c.MaxSize <= 0 {
		c.MaxSize = 200
	}
	if c.Precision <= 0 {
		c.Precision = 0.5
	}
	if c.LineHeight == nil {
		c.LineHeight = func(s float64) float64 { return math.Round(s * 1.2) }
	}
	if c.Font == nil {
		c.Font = func(s float64) string { return fmt.Sprintf("%.1fpx sans-serif", s) }
	}
}

// FitText finds the largest font size that makes text fit within the
// constraints' MaxWidth and MaxHeight (and optional MaxLines), using a binary
// search over font sizes between MinSize and MaxSize. Each candidate size
// triggers a Prepare + Layout cycle through the engine's TextMeasurer.
//
// The returned FitResult includes the winning font size, layout metrics, and
// a ready-to-use PreparedTextWithSegments so the caller can render immediately
// without re-preparing.
//
// A typical label/kiosk usage:
//
//	result := engine.FitText("HELLO WORLD", gopretext.FitConstraints{
//	    MaxWidth:  300,
//	    MaxHeight: 80,
//	    MaxLines:  1,
//	    Font:      func(s float64) string { return fmt.Sprintf("%.1fpx bold Helvetica", s) },
//	})
//	// result.FontSize, result.Prepared are ready to use
func (e *Engine) FitText(text string, c FitConstraints) FitResult {
	c.defaults()

	var opts []PrepareOptions
	if c.WhiteSpace != "" && c.WhiteSpace != WhiteSpaceNormal {
		opts = append(opts, PrepareOptions{WhiteSpace: c.WhiteSpace})
	}

	// fits returns true if the text fits the constraints at the given size.
	fits := func(size float64) (*PreparedTextWithSegments, LayoutResult, bool) {
		font := c.Font(size)
		lh := c.LineHeight(size)
		p := e.PrepareWithSegments(text, font, opts...)
		r := e.Layout(&p.PreparedText, c.MaxWidth, lh)
		if r.Height > c.MaxHeight {
			return p, r, false
		}
		if c.MaxLines > 0 && r.LineCount > c.MaxLines {
			return p, r, false
		}
		return p, r, true
	}

	// Quick check: if MaxSize fits, use it directly.
	if p, r, ok := fits(c.MaxSize); ok {
		return buildFitResult(e, p, r, c.MaxSize, c)
	}

	// Quick check: if MinSize doesn't fit, return it as the best effort.
	if p, r, ok := fits(c.MinSize); !ok {
		return buildFitResult(e, p, r, c.MinSize, c)
	}

	// Binary search: invariant lo fits, hi does not.
	lo := c.MinSize
	hi := c.MaxSize
	var lastGoodP *PreparedTextWithSegments
	var lastGoodR LayoutResult
	var lastGoodSize float64

	// Seed with MinSize which we know fits.
	if p, r, ok := fits(lo); ok {
		lastGoodP = p
		lastGoodR = r
		lastGoodSize = lo
	}

	for hi-lo > c.Precision {
		mid := math.Floor((lo+hi)/c.Precision) * c.Precision / 2
		// Simpler: just take the midpoint rounded to precision
		mid = math.Round((lo+hi)/2/c.Precision) * c.Precision
		if mid <= lo {
			mid = lo + c.Precision
		}
		if mid >= hi {
			break
		}

		p, r, ok := fits(mid)
		if ok {
			lo = mid
			lastGoodP = p
			lastGoodR = r
			lastGoodSize = mid
		} else {
			hi = mid
		}
	}

	return buildFitResult(e, lastGoodP, lastGoodR, lastGoodSize, c)
}

func buildFitResult(e *Engine, p *PreparedTextWithSegments, r LayoutResult, size float64, c FitConstraints) FitResult {
	nw := e.MeasureNaturalWidth(p)
	return FitResult{
		FontSize:     size,
		Font:         c.Font(size),
		LineCount:    r.LineCount,
		Height:       r.Height,
		NaturalWidth: nw,
		Prepared:     p,
	}
}
