package gopretext

import (
	"reflect"
	"strings"
	"testing"
)

// testAnalyze runs analyzeText with default profile (no browser quirks).
func testAnalyze(text string, ws WhiteSpaceMode) textAnalysis {
	return analyzeText(text, analysisProfile{}, ws)
}

func assertSegments(t *testing.T, a textAnalysis, want []string) {
	t.Helper()
	if !reflect.DeepEqual(a.texts[:a.len], want) {
		t.Errorf("segments:\n  got  %q\n  want %q", a.texts[:a.len], want)
	}
}

func assertKinds(t *testing.T, a textAnalysis, want []SegmentBreakKind) {
	t.Helper()
	if !reflect.DeepEqual(a.kinds[:a.len], want) {
		t.Errorf("kinds:\n  got  %v\n  want %v", a.kinds[:a.len], want)
	}
}

// --- whitespace normalization ---

func TestAnalysis_WhitespaceOnlyStaysEmpty(t *testing.T) {
	a := testAnalyze("  \t\n  ", WhiteSpaceNormal)
	if a.len != 0 {
		t.Errorf("expected empty, got %d segments", a.len)
	}
}

func TestAnalysis_CollapsesWhitespaceRuns(t *testing.T) {
	a := testAnalyze("  Hello\t \n  World  ", WhiteSpaceNormal)
	assertSegments(t, a, []string{"Hello", " ", "World"})
}

func TestAnalysis_PreWrapKeepsOrdinarySpaces(t *testing.T) {
	a := testAnalyze("  Hello   World  ", WhiteSpacePreWrap)
	assertSegments(t, a, []string{"  ", "Hello", "   ", "World", "  "})
	assertKinds(t, a, []SegmentBreakKind{KindPreservedSpace, KindText, KindPreservedSpace, KindText, KindPreservedSpace})
}

func TestAnalysis_PreWrapKeepsHardBreaks(t *testing.T) {
	a := testAnalyze("Hello\nWorld", WhiteSpacePreWrap)
	assertSegments(t, a, []string{"Hello", "\n", "World"})
	assertKinds(t, a, []SegmentBreakKind{KindText, KindHardBreak, KindText})
}

func TestAnalysis_PreWrapNormalizesCRLF(t *testing.T) {
	a := testAnalyze("Hello\r\nWorld", WhiteSpacePreWrap)
	assertSegments(t, a, []string{"Hello", "\n", "World"})
	assertKinds(t, a, []SegmentBreakKind{KindText, KindHardBreak, KindText})
}

func TestAnalysis_PreWrapKeepsTabs(t *testing.T) {
	a := testAnalyze("Hello\tWorld", WhiteSpacePreWrap)
	assertSegments(t, a, []string{"Hello", "\t", "World"})
	assertKinds(t, a, []SegmentBreakKind{KindText, KindTab, KindText})
}

// --- glue characters ---

func TestAnalysis_NBSPAsGlue(t *testing.T) {
	a := testAnalyze("Hello\u00A0world", WhiteSpaceNormal)
	assertSegments(t, a, []string{"Hello\u00A0world"})
	assertKinds(t, a, []SegmentBreakKind{KindText})
}

func TestAnalysis_StandaloneNBSPVisible(t *testing.T) {
	a := testAnalyze("\u00A0", WhiteSpaceNormal)
	assertSegments(t, a, []string{"\u00A0"})
}

func TestAnalysis_NarrowNBSPAsGlue(t *testing.T) {
	a := testAnalyze("10\u202F000", WhiteSpaceNormal)
	assertSegments(t, a, []string{"10\u202F000"})
	assertKinds(t, a, []SegmentBreakKind{KindText})
}

func TestAnalysis_WordJoinerAsGlue(t *testing.T) {
	a := testAnalyze("foo\u2060bar", WhiteSpaceNormal)
	assertSegments(t, a, []string{"foo\u2060bar"})
	assertKinds(t, a, []SegmentBreakKind{KindText})
}

// --- ZWSP and soft hyphen ---

func TestAnalysis_ZWSPAsBreakOpportunity(t *testing.T) {
	a := testAnalyze("alpha\u200Bbeta", WhiteSpaceNormal)
	assertSegments(t, a, []string{"alpha", "\u200B", "beta"})
	assertKinds(t, a, []SegmentBreakKind{KindText, KindZeroWidthBreak, KindText})
}

func TestAnalysis_SoftHyphenAsDiscretionaryBreak(t *testing.T) {
	a := testAnalyze("trans\u00ADatlantic", WhiteSpaceNormal)
	assertSegments(t, a, []string{"trans", "\u00AD", "atlantic"})
	assertKinds(t, a, []SegmentBreakKind{KindText, KindSoftHyphen, KindText})
}

// --- punctuation attachment ---

func TestAnalysis_ClosingPunctuationAttached(t *testing.T) {
	a := testAnalyze("hello.", WhiteSpaceNormal)
	assertSegments(t, a, []string{"hello."})
}

func TestAnalysis_ArabicPunctuationAttached(t *testing.T) {
	a := testAnalyze("\u0645\u0631\u062D\u0628\u0627\u060C \u0639\u0627\u0644\u0645\u061F", WhiteSpaceNormal)
	assertSegments(t, a, []string{"\u0645\u0631\u062D\u0628\u0627\u060C", " ", "\u0639\u0627\u0644\u0645\u061F"})
}

func TestAnalysis_ArabicPunctuationPlusMarkClusters(t *testing.T) {
	a := testAnalyze("\u0648\u062D\u0648\u0627\u0631\u0649 \u0628\u0643\u0634\u0621\u060C\u064D \u0645\u0646 \u0642\u0648\u0644\u0647\u0645", WhiteSpaceNormal)
	assertSegments(t, a, []string{
		"\u0648\u062D\u0648\u0627\u0631\u0649", " ",
		"\u0628\u0643\u0634\u0621\u060C\u064D", " ",
		"\u0645\u0646", " ",
		"\u0642\u0648\u0644\u0647\u0645",
	})
}

func TestAnalysis_ArabicNoSpacePunctuationClusters(t *testing.T) {
	a := testAnalyze("\u0641\u064A\u0642\u0648\u0644:\u0648\u0639\u0644\u064A\u0643 \u0627\u0644\u0633\u0644\u0627\u0645", WhiteSpaceNormal)
	assertSegments(t, a, []string{
		"\u0641\u064A\u0642\u0648\u0644:\u0648\u0639\u0644\u064A\u0643", " ",
		"\u0627\u0644\u0633\u0644\u0627\u0645",
	})
}

func TestAnalysis_ArabicCommaFollowedText(t *testing.T) {
	a := testAnalyze("\u0647\u0645\u0632\u0629\u064C\u060C\u0645\u0627 \u0643\u0627\u0646", WhiteSpaceNormal)
	assertSegments(t, a, []string{
		"\u0647\u0645\u0632\u0629\u064C\u060C\u0645\u0627", " ",
		"\u0643\u0627\u0646",
	})
}

func TestAnalysis_LeadingArabicCombiningMarks(t *testing.T) {
	a := testAnalyze("\u0643\u0644 \u0650\u0651\u0648\u0627\u062D\u062F\u0629\u064D", WhiteSpaceNormal)
	assertSegments(t, a, []string{
		"\u0643\u0644", " ",
		"\u0650\u0651\u0648\u0627\u062D\u062F\u0629\u064D",
	})
}

func TestAnalysis_DevanagariDandaPunctuation(t *testing.T) {
	a := testAnalyze("\u0928\u092E\u0938\u094D\u0924\u0947\u0964 \u0926\u0941\u0928\u093F\u092F\u093E\u0965", WhiteSpaceNormal)
	assertSegments(t, a, []string{
		"\u0928\u092E\u0938\u094D\u0924\u0947\u0964", " ",
		"\u0926\u0941\u0928\u093F\u092F\u093E\u0965",
	})
}

func TestAnalysis_MyanmarPunctuationAttached(t *testing.T) {
	// Note: uniseg splits Myanmar at different syllable boundaries than
	// browser Intl.Segmenter. We verify that punctuation (။ ၊ ၍ ၏) still
	// attaches to the preceding text and spaces are preserved.
	a := testAnalyze("\u1016\u103C\u1005\u103A\u101E\u100A\u103A\u104B \u1014\u1031\u102C\u1000\u103A\u1010\u1005\u103A\u1001\u102F\u104A \u1000\u102D\u102F\u1000\u103A\u1001\u103B\u102E\u104D \u101A\u102F\u1036\u1000\u103C\u100A\u103A\u1019\u102D\u1000\u103C\u104F\u104B", WhiteSpaceNormal)
	segs := a.texts[:a.len]
	// Verify Myanmar punctuation ။ (104B) attaches to preceding text
	last := segs[len(segs)-1]
	if !strings.HasSuffix(last, "\u104B") {
		t.Errorf("last segment should end with ။ (U+104B), got %q", last)
	}
	// Verify spaces are separate segments
	spaceCount := 0
	for _, s := range segs {
		if s == " " {
			spaceCount++
		}
	}
	if spaceCount != 3 {
		t.Errorf("expected 3 space segments, got %d in %q", spaceCount, segs)
	}
}

func TestAnalysis_MyanmarPossessiveMarker(t *testing.T) {
	// Note: uniseg splits Myanmar differently than browser Intl.Segmenter.
	// We verify that the medial glue marker ၏ (U+104F) keeps adjacent text
	// together rather than asserting exact segmentation boundaries.
	a := testAnalyze("\u1000\u103B\u103D\u1014\u103A\u102F\u1015\u103A\u104F\u101C\u1000\u103A\u1019\u1016\u103C\u1004\u103A\u1037\u103A", WhiteSpaceNormal)
	segs := a.texts[:a.len]
	// The text should not be a single segment — the medial glue should cause
	// some grouping but ဖြင့် should be a separate break unit
	if len(segs) < 2 {
		t.Errorf("expected at least 2 segments, got %d: %q", len(segs), segs)
	}
	// Verify ၏ does not appear at a segment boundary start
	for i := 1; i < len(segs); i++ {
		for _, r := range segs[i] {
			if r == '\u104F' {
				// ၏ should be merged into preceding text, not start a new segment
				t.Errorf("segment %d starts with or contains ၏ at start: %q", i, segs[i])
			}
			break // only check first rune
		}
	}
}

// --- quote attachment ---

func TestAnalysis_OpeningQuoteAttached(t *testing.T) {
	a := testAnalyze("\u201CWhenever", WhiteSpaceNormal)
	assertSegments(t, a, []string{"\u201CWhenever"})
}

func TestAnalysis_ApostropheElisions(t *testing.T) {
	a := testAnalyze("\u201CTake \u2018em downstairs", WhiteSpaceNormal)
	assertSegments(t, a, []string{"\u201CTake", " ", "\u2018em", " ", "downstairs"})
}

func TestAnalysis_StackedOpeningQuotes(t *testing.T) {
	a := testAnalyze("invented, \u201C\u2018George B. Wilson", WhiteSpaceNormal)
	assertSegments(t, a, []string{"invented,", " ", "\u201C\u2018George", " ", "B.", " ", "Wilson"})
}

func TestAnalysis_AsciiQuoteContext(t *testing.T) {
	a := testAnalyze("said \"hello\" there", WhiteSpaceNormal)
	assertSegments(t, a, []string{"said", " ", "\"hello\"", " ", "there"})
}

func TestAnalysis_EscapedAsciiQuotes(t *testing.T) {
	a := testAnalyze("say \\\"hello\\\" there", WhiteSpaceNormal)
	assertSegments(t, a, []string{"say", " ", "\\\"hello\\\"", " ", "there"})
}

// --- URL and punctuation chain merging ---

func TestAnalysis_URLLikeRuns(t *testing.T) {
	a := testAnalyze("see https://example.com/reports/q3?lang=ar&mode=full now", WhiteSpaceNormal)
	assertSegments(t, a, []string{
		"see", " ",
		"https://example.com/reports/q3?", "lang=ar&mode=full",
		" ", "now",
	})
}

func TestAnalysis_AsciiPunctuationChains(t *testing.T) {
	a := testAnalyze("foo;bar foo:bar foo,bar as;lkdfjals;k", WhiteSpaceNormal)
	assertSegments(t, a, []string{
		"foo;bar", " ", "foo:bar", " ", "foo,bar", " ", "as;lkdfjals;k",
	})
}

func TestAnalysis_NumericTimeRanges(t *testing.T) {
	a := testAnalyze("window 7:00-9:00 only", WhiteSpaceNormal)
	assertSegments(t, a, []string{"window", " ", "7:00-", "9:00", " ", "only"})
}

func TestAnalysis_HyphenatedNumericIdentifiers(t *testing.T) {
	a := testAnalyze("SSN 420-69-8008 filed", WhiteSpaceNormal)
	assertSegments(t, a, []string{"SSN", " ", "420-", "69-", "8008", " ", "filed"})
}

func TestAnalysis_UnicodeDigitNumericExpressions(t *testing.T) {
	a := testAnalyze("\u092F\u0939 \u0968\u096A\u00D7\u096D \u0938\u092A\u094B\u0930\u094D\u091F \u0939\u0948", WhiteSpaceNormal)
	assertSegments(t, a, []string{
		"\u092F\u0939", " ",
		"\u0968\u096A\u00D7\u096D", " ",
		"\u0938\u092A\u094B\u0930\u094D\u091F", " ",
		"\u0939\u0948",
	})
}

// --- misc punctuation rules ---

func TestAnalysis_OpeningPunctuationNotAttachedToWhitespace(t *testing.T) {
	a := testAnalyze("\u201C hello", WhiteSpaceNormal)
	assertSegments(t, a, []string{"\u201C", " ", "hello"})
}

func TestAnalysis_JapaneseIterationMarks(t *testing.T) {
	a := testAnalyze("\u68C4\u3066\u309D\u884C\u304F", WhiteSpaceNormal)
	assertSegments(t, a, []string{"\u68C4", "\u3066\u309D", "\u884C", "\u304F"})
}

func TestAnalysis_CJKOpeningPunctuationCarry(t *testing.T) {
	a := testAnalyze("\u4F5C\u8005\u306F\u3055\u3064\u304D\u3001\u300C\u4E0B\u4EBA", WhiteSpaceNormal)
	assertSegments(t, a, []string{"\u4F5C", "\u8005", "\u306F", "\u3055", "\u3064", "\u304D\u3001", "\u300C\u4E0B", "\u4EBA"})
}

func TestAnalysis_EmDashesBreakable(t *testing.T) {
	a := testAnalyze("universe\u2014so", WhiteSpaceNormal)
	assertSegments(t, a, []string{"universe", "\u2014", "so"})
}

func TestAnalysis_RepeatedPunctuationCoalesced(t *testing.T) {
	a := testAnalyze("=== heading ===", WhiteSpaceNormal)
	assertSegments(t, a, []string{"===", " ", "heading", " ", "==="})
}

func TestAnalysis_CJKHangulPunctuationAttachment(t *testing.T) {
	a := testAnalyze("\u4E2D\u6587\uFF0C\u6D4B\u8BD5\u3002", WhiteSpaceNormal)
	assertSegments(t, a, []string{"\u4E2D", "\u6587\uFF0C", "\u6D4B", "\u8BD5\u3002"})

	// Note: uniseg treats Hangul words as single units (not per-syllable),
	// so the period attaches to the whole word. We verify punctuation sticks.
	a2 := testAnalyze("\uD14C\uC2A4\uD2B8\uC785\uB2C8\uB2E4.", WhiteSpaceNormal)
	segs := a2.texts[:a2.len]
	last := segs[len(segs)-1]
	if !strings.HasSuffix(last, ".") {
		t.Errorf("last segment should end with '.', got %q", last)
	}
}

func TestAnalysis_AstralCJKIdeographs(t *testing.T) {
	a := testAnalyze("\U00020000\U00020001", WhiteSpaceNormal)
	assertSegments(t, a, []string{"\U00020000", "\U00020001"})

	a2 := testAnalyze("\U00020000\u3002", WhiteSpaceNormal)
	assertSegments(t, a2, []string{"\U00020000\u3002"})
}

// --- pre-wrap whitespace-only ---

func TestAnalysis_PreWrapWhitespaceOnlyVisible(t *testing.T) {
	a := testAnalyze("   ", WhiteSpacePreWrap)
	if a.len == 0 {
		t.Error("expected non-empty for pre-wrap whitespace-only input")
	}
}

// --- normalization edge cases ---

func TestNormalizeWhitespaceNormal(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"hello world", "hello world"},
		{"  Hello\t \n  World  ", "Hello World"},
		{"  \t\n  ", ""},
		{"no change", "no change"},
	}
	for _, tt := range tests {
		got := normalizeWhitespaceNormal(tt.in)
		if got != tt.want {
			t.Errorf("normalizeWhitespaceNormal(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNormalizeWhitespacePreWrap(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"Hello\r\nWorld", "Hello\nWorld"},
		{"Hello\rWorld", "Hello\nWorld"},
		{"Hello\fWorld", "Hello\nWorld"},
		{"no change", "no change"},
	}
	for _, tt := range tests {
		got := normalizeWhitespacePreWrap(tt.in)
		if got != tt.want {
			t.Errorf("normalizeWhitespacePreWrap(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
