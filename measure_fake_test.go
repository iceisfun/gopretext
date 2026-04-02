package gopretext

import (
	"math"
	"testing"
)

func approxEqual(a, b float64) bool {
	return math.Abs(a-b) < 0.001
}

func TestFakeMeasurer_Space(t *testing.T) {
	m := FakeMeasurer{}
	w := m.MeasureText(" ", "16px Test Sans")
	if !approxEqual(w, 16*0.33) {
		t.Errorf("space: got %f, want %f", w, 16*0.33)
	}
}

func TestFakeMeasurer_Tab(t *testing.T) {
	m := FakeMeasurer{}
	w := m.MeasureText("\t", "16px Test Sans")
	if !approxEqual(w, 16*1.32) {
		t.Errorf("tab: got %f, want %f", w, 16*1.32)
	}
}

func TestFakeMeasurer_Emoji(t *testing.T) {
	m := FakeMeasurer{}
	// U+1F600 Grinning Face — Emoji_Presentation
	w := m.MeasureText("\U0001F600", "16px Test Sans")
	if !approxEqual(w, 16) {
		t.Errorf("emoji: got %f, want %f", w, 16.0)
	}
}

func TestFakeMeasurer_VariationSelector(t *testing.T) {
	m := FakeMeasurer{}
	// FE0F variation selector — treated as emoji width
	w := m.MeasureText("\uFE0F", "16px Test Sans")
	if !approxEqual(w, 16) {
		t.Errorf("FE0F: got %f, want %f", w, 16.0)
	}
}

func TestFakeMeasurer_CJK(t *testing.T) {
	m := FakeMeasurer{}
	w := m.MeasureText("\u4E16", "16px Test Sans") // 世
	if !approxEqual(w, 16) {
		t.Errorf("CJK: got %f, want %f", w, 16.0)
	}
}

func TestFakeMeasurer_Punctuation(t *testing.T) {
	m := FakeMeasurer{}
	for _, ch := range []string{".", ",", "!", "?", ";", ":", "-"} {
		w := m.MeasureText(ch, "16px Test Sans")
		if !approxEqual(w, 16*0.4) {
			t.Errorf("punct %q: got %f, want %f", ch, w, 16*0.4)
		}
	}
}

func TestFakeMeasurer_Regular(t *testing.T) {
	m := FakeMeasurer{}
	w := m.MeasureText("a", "16px Test Sans")
	if !approxEqual(w, 16*0.6) {
		t.Errorf("regular: got %f, want %f", w, 16*0.6)
	}
}

func TestFakeMeasurer_MultiChar(t *testing.T) {
	m := FakeMeasurer{}
	// "Hello" = 5 regular chars
	w := m.MeasureText("Hello", "16px Test Sans")
	if !approxEqual(w, 5*16*0.6) {
		t.Errorf("Hello: got %f, want %f", w, 5*16*0.6)
	}
}

func TestFakeMeasurer_FontSize(t *testing.T) {
	m := FakeMeasurer{}
	w := m.MeasureText("a", "24px Helvetica")
	if !approxEqual(w, 24*0.6) {
		t.Errorf("24px: got %f, want %f", w, 24*0.6)
	}
}

func TestFakeMeasurer_DefaultFontSize(t *testing.T) {
	m := FakeMeasurer{}
	w := m.MeasureText("a", "no-size-here")
	if !approxEqual(w, 16*0.6) {
		t.Errorf("default: got %f, want %f", w, 16*0.6)
	}
}

func TestParseFontSize(t *testing.T) {
	tests := []struct {
		font string
		want float64
	}{
		{"16px Test Sans", 16},
		{"24px Helvetica", 24},
		{"12.5px Inter", 12.5},
		{"bold 18px Arial", 18},
		{"no-size", 16},
	}
	for _, tt := range tests {
		got := parseFontSize(tt.font)
		if !approxEqual(got, tt.want) {
			t.Errorf("parseFontSize(%q) = %f, want %f", tt.font, got, tt.want)
		}
	}
}

func TestNextTabAdvance(t *testing.T) {
	spaceWidth := 16 * 0.33
	tabStop := spaceWidth * 8

	// From zero — full tab stop
	got := NextTabAdvance(0, spaceWidth, 8)
	if !approxEqual(got, tabStop) {
		t.Errorf("from 0: got %f, want %f", got, tabStop)
	}

	// From mid-tab — remainder
	got = NextTabAdvance(10, spaceWidth, 8)
	want := tabStop - 10.0
	if !approxEqual(got, want) {
		t.Errorf("from 10: got %f, want %f", got, want)
	}
}

func TestIsCJK(t *testing.T) {
	if !IsCJK('世') {
		t.Error("世 should be CJK")
	}
	if !IsCJK('あ') {
		t.Error("あ should be CJK")
	}
	if !IsCJK('ア') {
		t.Error("ア should be CJK")
	}
	if !IsCJK('한') {
		t.Error("한 should be CJK")
	}
	if IsCJK('A') {
		t.Error("A should not be CJK")
	}
}
