package gopretext

import "testing"

func TestInlineFlow_BasicTwoItems(t *testing.T) {
	e := newTestEngine()
	flow := e.PrepareInlineFlow([]InlineFlowItem{
		{Text: "hello ", Font: testFont},
		{Text: " world", Font: testFont},
	})
	result := e.MeasureInlineFlow(flow, 500, testLineHeight)
	if result.LineCount != 1 {
		t.Errorf("expected 1 line, got %d", result.LineCount)
	}
}

func TestInlineFlow_AtomicItem(t *testing.T) {
	e := newTestEngine()
	flow := e.PrepareInlineFlow([]InlineFlowItem{
		{Text: "hello", Font: testFont, Break: "never"},
		{Text: " world", Font: testFont},
	})
	result := e.MeasureInlineFlow(flow, 500, testLineHeight)
	if result.LineCount != 1 {
		t.Errorf("expected 1 line, got %d", result.LineCount)
	}
}

func TestInlineFlow_NarrowWidthWraps(t *testing.T) {
	e := newTestEngine()
	flow := e.PrepareInlineFlow([]InlineFlowItem{
		{Text: "hello ", Font: testFont},
		{Text: " world", Font: testFont},
	})
	// Very narrow — should wrap
	result := e.MeasureInlineFlow(flow, 30, testLineHeight)
	if result.LineCount < 2 {
		t.Errorf("expected at least 2 lines at narrow width, got %d", result.LineCount)
	}
}

func TestInlineFlow_ExtraWidth(t *testing.T) {
	e := newTestEngine()
	flow := e.PrepareInlineFlow([]InlineFlowItem{
		{Text: "hello", Font: testFont, ExtraWidth: 100},
		{Text: "world", Font: testFont},
	})
	// With extraWidth=100, first item is wider
	var lines []*InlineFlowLine
	e.WalkInlineFlowLines(flow, 200, func(line *InlineFlowLine) {
		lines = append(lines, line)
	})
	if len(lines) == 0 {
		t.Fatal("expected at least 1 line")
	}
	// First fragment should have occupied width including extra
	if len(lines[0].Fragments) > 0 {
		frag := lines[0].Fragments[0]
		if frag.OccupiedWidth <= 100 {
			t.Errorf("expected occupied width > 100 with extraWidth, got %f", frag.OccupiedWidth)
		}
	}
}

func TestInlineFlow_EmptyItems(t *testing.T) {
	e := newTestEngine()
	flow := e.PrepareInlineFlow([]InlineFlowItem{
		{Text: "  ", Font: testFont},
		{Text: "hello", Font: testFont},
	})
	result := e.MeasureInlineFlow(flow, 500, testLineHeight)
	if result.LineCount != 1 {
		t.Errorf("expected 1 line, got %d", result.LineCount)
	}
}

func TestInlineFlow_WalkLineCount(t *testing.T) {
	e := newTestEngine()
	flow := e.PrepareInlineFlow([]InlineFlowItem{
		{Text: "hello ", Font: testFont},
		{Text: " world ", Font: testFont},
		{Text: " foo", Font: testFont},
	})
	walkCount := e.WalkInlineFlowLines(flow, 500, func(_ *InlineFlowLine) {})
	measure := e.MeasureInlineFlow(flow, 500, testLineHeight)
	if walkCount != measure.LineCount {
		t.Errorf("walk=%d measure=%d", walkCount, measure.LineCount)
	}
}
