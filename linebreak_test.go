package gopretext

import "testing"

// makePreparedSimple builds a minimal PreparedText from text/space segments
// for testing the line-breaking engine directly.
func makePreparedSimple(segWidths []float64, segKinds []SegmentBreakKind) *PreparedText {
	n := len(segWidths)
	fitAdvances := make([]float64, n)
	paintAdvances := make([]float64, n)
	breakableW := make([][]float64, n)
	breakableP := make([][]float64, n)
	for i := 0; i < n; i++ {
		if segKinds[i] == KindSpace || segKinds[i] == KindZeroWidthBreak {
			fitAdvances[i] = 0
			paintAdvances[i] = 0
		} else {
			fitAdvances[i] = segWidths[i]
			paintAdvances[i] = segWidths[i]
		}
	}
	return &PreparedText{
		widths:               segWidths,
		lineEndFitAdvances:   fitAdvances,
		lineEndPaintAdvances: paintAdvances,
		kinds:                segKinds,
		simpleLineWalkFastPath: true,
		breakableWidths:      breakableW,
		breakablePrefixWidths: breakableP,
		chunks: []preparedLineChunk{{
			startSegmentIndex:       0,
			endSegmentIndex:         n,
			consumedEndSegmentIndex: n,
		}},
	}
}

func TestLinebreak_SimpleCountAndWalkAgree(t *testing.T) {
	// "hello world foo" — 3 words with spaces
	p := makePreparedSimple(
		[]float64{30, 5, 30, 5, 20},
		[]SegmentBreakKind{KindText, KindSpace, KindText, KindSpace, KindText},
	)
	profile := DefaultEngineProfile()

	for _, w := range []float64{100, 60, 35, 20} {
		counted := countPreparedLines(p, w, profile)
		walked := walkPreparedLines(p, w, profile, nil)
		if counted != walked {
			t.Errorf("width=%.0f: count=%d walk=%d", w, counted, walked)
		}
		if counted < 1 {
			t.Errorf("width=%.0f: expected at least 1 line, got %d", w, counted)
		}
	}
}

func TestLinebreak_CountGrowsAsWidthShrinks(t *testing.T) {
	p := makePreparedSimple(
		[]float64{30, 5, 30, 5, 30, 5, 20},
		[]SegmentBreakKind{KindText, KindSpace, KindText, KindSpace, KindText, KindSpace, KindText},
	)
	profile := DefaultEngineProfile()

	prev := 0
	for _, w := range []float64{200, 100, 60, 35} {
		n := countPreparedLines(p, w, profile)
		if n < prev {
			t.Errorf("width=%.0f: lineCount %d < previous %d", w, n, prev)
		}
		prev = n
	}
}

func TestLinebreak_EmptyPreparedText(t *testing.T) {
	p := &PreparedText{
		simpleLineWalkFastPath: true,
		chunks:                 nil,
	}
	profile := DefaultEngineProfile()
	if n := countPreparedLines(p, 100, profile); n != 0 {
		t.Errorf("expected 0 lines for empty text, got %d", n)
	}
}

func TestLinebreak_NormalizeLineStart(t *testing.T) {
	p := makePreparedSimple(
		[]float64{30, 5, 30},
		[]SegmentBreakKind{KindText, KindSpace, KindText},
	)
	// Start at space segment — should normalize to next text
	cursor := normalizeLineStart(p, LayoutCursor{SegmentIndex: 1, GraphemeIndex: 0})
	if cursor == nil {
		t.Fatal("expected non-nil cursor")
	}
	if cursor.SegmentIndex != 2 {
		t.Errorf("expected segmentIndex=2, got %d", cursor.SegmentIndex)
	}
}
