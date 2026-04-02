package gopretext

import (
	"fmt"
	"math"
	"testing"
)

func newFitEngine() *Engine {
	return NewEngine(FakeMeasurer{})
}

func fitFont(size float64) string {
	return fmt.Sprintf("%.1fpx Test Sans", size)
}

func TestFitText_MaxSizeFitsDirectly(t *testing.T) {
	e := newFitEngine()
	r := e.FitText("Hi", FitConstraints{
		MaxWidth:  500,
		MaxHeight: 500,
		MaxSize:   72,
		Font:      fitFont,
	})
	if r.FontSize != 72 {
		t.Errorf("expected max size 72, got %.1f", r.FontSize)
	}
	if r.LineCount != 1 {
		t.Errorf("expected 1 line, got %d", r.LineCount)
	}
	if r.Prepared == nil {
		t.Error("expected non-nil Prepared")
	}
}

func TestFitText_SingleLineMaximized(t *testing.T) {
	e := newFitEngine()
	r := e.FitText("HELLO WORLD", FitConstraints{
		MaxWidth:  200,
		MaxHeight: 100,
		MaxLines:  1,
		Font:      fitFont,
		Precision: 0.5,
	})
	// Should find the largest size where "HELLO WORLD" fits on 1 line within 200px
	if r.LineCount != 1 {
		t.Errorf("expected 1 line, got %d", r.LineCount)
	}
	if r.FontSize < 1 {
		t.Errorf("expected positive font size, got %.1f", r.FontSize)
	}
	// Verify the next step up would NOT fit on 1 line
	bigger := r.FontSize + 1
	font := fitFont(bigger)
	p := e.PrepareWithSegments("HELLO WORLD", font)
	lh := math.Round(bigger * 1.2)
	result := e.Layout(&p.PreparedText, 200, lh)
	if result.LineCount <= 1 && result.Height <= 100 {
		t.Errorf("font size %.1f+1 should overflow, but got %d lines, height %.0f",
			r.FontSize, result.LineCount, result.Height)
	}
}

func TestFitText_MultiLineConstraint(t *testing.T) {
	e := newFitEngine()
	text := "The quick brown fox jumps over the lazy dog and keeps on going forever."
	r := e.FitText(text, FitConstraints{
		MaxWidth:  150,
		MaxHeight: 200,
		Font:      fitFont,
		Precision: 0.5,
	})
	if r.FontSize < 1 {
		t.Errorf("expected positive font size, got %.1f", r.FontSize)
	}
	if r.Height > 200 {
		t.Errorf("height %.1f exceeds max 200", r.Height)
	}
	// Prepared should be usable
	if r.Prepared == nil {
		t.Fatal("expected non-nil Prepared")
	}
	lines := e.LayoutWithLines(r.Prepared, 150, r.Height/float64(r.LineCount))
	if lines.LineCount != r.LineCount {
		t.Errorf("prepared layout gives %d lines, FitResult says %d", lines.LineCount, r.LineCount)
	}
}

func TestFitText_MaxLinesEnforced(t *testing.T) {
	e := newFitEngine()
	text := "Label text that might wrap"
	r := e.FitText(text, FitConstraints{
		MaxWidth:  100,
		MaxHeight: 500,
		MaxLines:  2,
		Font:      fitFont,
		Precision: 0.5,
	})
	if r.LineCount > 2 {
		t.Errorf("expected at most 2 lines, got %d", r.LineCount)
	}
}

func TestFitText_MinSizeFallback(t *testing.T) {
	e := newFitEngine()
	// Tiny container — even MinSize won't fit, should return MinSize as best effort
	r := e.FitText("This text cannot possibly fit", FitConstraints{
		MaxWidth:  5,
		MaxHeight: 5,
		MinSize:   6,
		MaxSize:   72,
		Font:      fitFont,
	})
	if r.FontSize != 6 {
		t.Errorf("expected min size 6 as fallback, got %.1f", r.FontSize)
	}
}

func TestFitText_DefaultConstraints(t *testing.T) {
	e := newFitEngine()
	// Use all defaults
	r := e.FitText("Test", FitConstraints{
		MaxWidth:  300,
		MaxHeight: 100,
	})
	if r.FontSize < 1 || r.FontSize > 200 {
		t.Errorf("font size %.1f outside default range [1, 200]", r.FontSize)
	}
	if r.Font == "" {
		t.Error("expected non-empty font string")
	}
}

func TestFitText_CustomLineHeight(t *testing.T) {
	e := newFitEngine()
	// Tight line height: fontSize * 1.0 (no leading)
	tight := e.FitText("Hello World", FitConstraints{
		MaxWidth:   200,
		MaxHeight:  50,
		MaxLines:   1,
		Font:       fitFont,
		LineHeight: func(s float64) float64 { return s },
		Precision:  0.5,
	})
	// Loose line height: fontSize * 2.0
	loose := e.FitText("Hello World", FitConstraints{
		MaxWidth:   200,
		MaxHeight:  50,
		MaxLines:   1,
		Font:       fitFont,
		LineHeight: func(s float64) float64 { return s * 2 },
		Precision:  0.5,
	})
	// Tight should allow a bigger font since lineHeight is smaller
	if tight.FontSize <= loose.FontSize {
		t.Errorf("tight (%.1f) should be bigger than loose (%.1f)", tight.FontSize, loose.FontSize)
	}
}

func TestFitText_NaturalWidthReturned(t *testing.T) {
	e := newFitEngine()
	r := e.FitText("Short", FitConstraints{
		MaxWidth:  500,
		MaxHeight: 100,
		Font:      fitFont,
	})
	if r.NaturalWidth <= 0 {
		t.Errorf("expected positive natural width, got %.1f", r.NaturalWidth)
	}
	if r.NaturalWidth > 500 {
		t.Errorf("natural width %.1f exceeds container", r.NaturalWidth)
	}
}

func TestFitText_Monotonicity(t *testing.T) {
	e := newFitEngine()
	text := "Performance is critical for this kind of library."
	// Wider container should allow equal or larger font
	narrow := e.FitText(text, FitConstraints{
		MaxWidth:  100,
		MaxHeight: 200,
		Font:      fitFont,
		Precision: 0.5,
	})
	wide := e.FitText(text, FitConstraints{
		MaxWidth:  400,
		MaxHeight: 200,
		Font:      fitFont,
		Precision: 0.5,
	})
	if wide.FontSize < narrow.FontSize {
		t.Errorf("wider container (%.1f) should allow >= font than narrow (%.1f)",
			wide.FontSize, narrow.FontSize)
	}
}

func TestFitText_PreWrapMode(t *testing.T) {
	e := newFitEngine()
	r := e.FitText("line one\nline two\nline three", FitConstraints{
		MaxWidth:   300,
		MaxHeight:  200,
		Font:       fitFont,
		WhiteSpace: WhiteSpacePreWrap,
		Precision:  0.5,
	})
	if r.LineCount < 3 {
		t.Errorf("pre-wrap with 3 hard breaks should have >= 3 lines, got %d", r.LineCount)
	}
}

func TestFitText_EmptyText(t *testing.T) {
	e := newFitEngine()
	r := e.FitText("", FitConstraints{
		MaxWidth:  300,
		MaxHeight: 100,
		Font:      fitFont,
	})
	// Empty text should fit at max size with 0 lines
	if r.FontSize != 200 { // default MaxSize
		t.Errorf("empty text should use max size, got %.1f", r.FontSize)
	}
	if r.LineCount != 0 {
		t.Errorf("empty text should have 0 lines, got %d", r.LineCount)
	}
}

func TestFitText_CJKText(t *testing.T) {
	e := newFitEngine()
	r := e.FitText("这是中文测试文本用于验证字体大小适配", FitConstraints{
		MaxWidth:  200,
		MaxHeight: 150,
		Font:      fitFont,
		Precision: 0.5,
	})
	if r.FontSize < 1 {
		t.Errorf("expected positive font size for CJK, got %.1f", r.FontSize)
	}
	if r.Height > 150 {
		t.Errorf("CJK height %.1f exceeds max 150", r.Height)
	}
}

func BenchmarkFitText(b *testing.B) {
	e := NewEngine(FakeMeasurer{})
	text := "The quick brown fox jumps over the lazy dog."
	c := FitConstraints{
		MaxWidth:  200,
		MaxHeight: 100,
		MaxLines:  3,
		Font:      fitFont,
		Precision: 0.5,
	}
	for range b.N {
		e.FitText(text, c)
	}
}

func BenchmarkFitText_SingleLine(b *testing.B) {
	e := NewEngine(FakeMeasurer{})
	text := "PRICE TAG"
	c := FitConstraints{
		MaxWidth:  300,
		MaxHeight: 80,
		MaxLines:  1,
		Font:      fitFont,
		Precision: 0.5,
	}
	for range b.N {
		e.FitText(text, c)
	}
}
