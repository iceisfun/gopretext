package gopretext

import (
	"math"
	"strings"
	"testing"

	"github.com/rivo/uniseg"
)

const testFont = "16px Test Sans"
const testLineHeight = 19.0

func newTestEngine() *Engine {
	return NewEngine(FakeMeasurer{})
}

// measureWidth uses FakeMeasurer directly.
func measureWidth(text, font string) float64 {
	return FakeMeasurer{}.MeasureText(text, font)
}

// getSegmentGraphemesTest returns grapheme clusters using uniseg.
func getSegmentGraphemesTest(text string) []string {
	var gs []string
	remaining := text
	for len(remaining) > 0 {
		grapheme, rest, _, _ := uniseg.FirstGraphemeClusterInString(remaining, -1)
		gs = append(gs, grapheme)
		remaining = rest
	}
	return gs
}

// slicePreparedText reconstructs text between two cursors by iterating
// segments and slicing at grapheme boundaries.
func slicePreparedText(p *PreparedTextWithSegments, start, end LayoutCursor) string {
	if start.SegmentIndex == end.SegmentIndex {
		if start.SegmentIndex >= len(p.Segments) {
			return ""
		}
		seg := p.Segments[start.SegmentIndex]
		gs := getSegmentGraphemesTest(seg)
		endG := end.GraphemeIndex
		if endG > len(gs) {
			endG = len(gs)
		}
		return strings.Join(gs[start.GraphemeIndex:endG], "")
	}

	var b strings.Builder
	for segIdx := start.SegmentIndex; segIdx < end.SegmentIndex; segIdx++ {
		if segIdx >= len(p.Segments) {
			break
		}
		seg := p.Segments[segIdx]
		if segIdx == start.SegmentIndex && start.GraphemeIndex > 0 {
			gs := getSegmentGraphemesTest(seg)
			b.WriteString(strings.Join(gs[start.GraphemeIndex:], ""))
		} else {
			b.WriteString(seg)
		}
	}

	if end.GraphemeIndex > 0 && end.SegmentIndex < len(p.Segments) {
		seg := p.Segments[end.SegmentIndex]
		gs := getSegmentGraphemesTest(seg)
		endG := end.GraphemeIndex
		if endG > len(gs) {
			endG = len(gs)
		}
		b.WriteString(strings.Join(gs[:endG], ""))
	}

	return b.String()
}

// collectStreamedLines calls LayoutNextLine repeatedly to collect all lines.
func collectStreamedLines(e *Engine, p *PreparedTextWithSegments, width float64) []LayoutLine {
	return collectStreamedLinesFrom(e, p, width, LayoutCursor{})
}

func collectStreamedLinesFrom(e *Engine, p *PreparedTextWithSegments, width float64, start LayoutCursor) []LayoutLine {
	var lines []LayoutLine
	cursor := start
	for {
		line := e.LayoutNextLine(p, cursor, width)
		if line == nil {
			break
		}
		lines = append(lines, *line)
		cursor = line.End
	}
	return lines
}

// collectStreamedLinesWithWidths uses variable widths per line.
func collectStreamedLinesWithWidths(e *Engine, p *PreparedTextWithSegments, widths []float64) []LayoutLine {
	var lines []LayoutLine
	cursor := LayoutCursor{}
	widthIdx := 0
	for {
		if widthIdx >= len(widths) {
			break
		}
		line := e.LayoutNextLine(p, cursor, widths[widthIdx])
		if line == nil {
			break
		}
		lines = append(lines, *line)
		cursor = line.End
		widthIdx++
	}
	return lines
}

// reconstructFromLineBoundaries joins slicePreparedText for each line.
func reconstructFromLineBoundaries(p *PreparedTextWithSegments, lines []LayoutLine) string {
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(slicePreparedText(p, line.Start, line.End))
	}
	return b.String()
}

func reconstructFromWalkedRanges(e *Engine, p *PreparedTextWithSegments, width float64) string {
	var slices []string
	e.WalkLineRanges(p, width, func(line LayoutLineRange) {
		slices = append(slices, slicePreparedText(p, line.Start, line.End))
	})
	return strings.Join(slices, "")
}

// cursorEqual compares two cursors.
func cursorEqual(a, b LayoutCursor) bool {
	return a.SegmentIndex == b.SegmentIndex && a.GraphemeIndex == b.GraphemeIndex
}

// compareCursors returns <0, 0, or >0.
func compareCursors(a, b LayoutCursor) int {
	if a.SegmentIndex != b.SegmentIndex {
		return a.SegmentIndex - b.SegmentIndex
	}
	return a.GraphemeIndex - b.GraphemeIndex
}

// terminalCursor returns the cursor past the last segment.
func terminalCursor(p *PreparedTextWithSegments) LayoutCursor {
	return LayoutCursor{SegmentIndex: len(p.Segments), GraphemeIndex: 0}
}

// lineTexts extracts the text strings from layout lines.
func lineTexts(lines []LayoutLine) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l.Text
	}
	return out
}

// --- prepare invariants ---

func TestLayout_WhitespaceOnlyEmpty(t *testing.T) {
	e := newTestEngine()
	prepared := e.Prepare("  \t\n  ", testFont)
	result := e.Layout(prepared, 200, testLineHeight)
	if result.LineCount != 0 {
		t.Errorf("expected lineCount=0, got %d", result.LineCount)
	}
	if result.Height != 0 {
		t.Errorf("expected height=0, got %f", result.Height)
	}
}

func TestLayout_StandaloneNonBreakingSpaceVisible(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("\u00A0", testFont)
	result := e.Layout(&prepared.PreparedText, 200, testLineHeight)
	if result.LineCount != 1 {
		t.Errorf("expected lineCount=1, got %d", result.LineCount)
	}
	if result.Height != testLineHeight {
		t.Errorf("expected height=%f, got %f", testLineHeight, result.Height)
	}
}

func TestLayout_PreWrapKeepsWhitespaceOnlyVisible(t *testing.T) {
	e := newTestEngine()
	prepared := e.Prepare("   ", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	result := e.Layout(prepared, 200, testLineHeight)
	if result.LineCount != 1 {
		t.Errorf("expected lineCount=1, got %d", result.LineCount)
	}
	if result.Height != testLineHeight {
		t.Errorf("expected height=%f, got %f", testLineHeight, result.Height)
	}
}

func TestLayout_ZeroWidthSpaceBreakOpportunity(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("alpha\u200Bbeta", testFont)
	alphaWidth := prepared.widths[0]
	result := e.Layout(&prepared.PreparedText, alphaWidth+0.1, testLineHeight)
	if result.LineCount != 2 {
		t.Errorf("expected lineCount=2, got %d", result.LineCount)
	}
}

func TestLayout_SoftHyphenDiscretionaryBreak(t *testing.T) {
	e := newTestEngine()

	// Wide: no break
	prepared := e.PrepareWithSegments("trans\u00ADatlantic", testFont)
	wide := e.LayoutWithLines(prepared, 200, testLineHeight)
	if wide.LineCount != 1 {
		t.Errorf("wide: expected lineCount=1, got %d", wide.LineCount)
	}
	if len(wide.Lines) != 1 || wide.Lines[0].Text != "transatlantic" {
		t.Errorf("wide: expected ['transatlantic'], got %v", lineTexts(wide.Lines))
	}

	// Narrow: break at soft hyphen
	prefixed := e.PrepareWithSegments("foo trans\u00ADatlantic", testFont)
	softBreakWidth := math.Max(
		prefixed.widths[0]+prefixed.widths[1]+prefixed.widths[2]+prefixed.discretionaryHyphenWidth,
		prefixed.widths[4],
	) + 0.1
	narrow := e.LayoutWithLines(prefixed, softBreakWidth, testLineHeight)
	if narrow.LineCount != 2 {
		t.Errorf("narrow: expected lineCount=2, got %d", narrow.LineCount)
	}
	narrowTexts := lineTexts(narrow.Lines)
	if len(narrowTexts) != 2 || narrowTexts[0] != "foo trans-" || narrowTexts[1] != "atlantic" {
		t.Errorf("narrow: expected ['foo trans-', 'atlantic'], got %v", narrowTexts)
	}
	plainNarrow := e.Layout(&prefixed.PreparedText, softBreakWidth, testLineHeight)
	if plainNarrow.LineCount != narrow.LineCount {
		t.Errorf("narrow: plain lineCount %d != rich lineCount %d", plainNarrow.LineCount, narrow.LineCount)
	}

	// Continued: break inside word after soft hyphen
	continuedSoftBreakWidth := prefixed.widths[0] +
		prefixed.widths[1] +
		prefixed.widths[2] +
		prefixed.breakableWidths[4][0] +
		prefixed.discretionaryHyphenWidth +
		0.1
	continued := e.LayoutWithLines(prefixed, continuedSoftBreakWidth, testLineHeight)
	contTexts := lineTexts(continued.Lines)
	if len(contTexts) != 2 || contTexts[0] != "foo trans-a" || contTexts[1] != "tlantic" {
		t.Errorf("continued: expected ['foo trans-a', 'tlantic'], got %v", contTexts)
	}
	plainCont := e.Layout(&prefixed.PreparedText, continuedSoftBreakWidth, testLineHeight)
	if plainCont.LineCount != continued.LineCount {
		t.Errorf("continued: plain lineCount %d != rich lineCount %d", plainCont.LineCount, continued.LineCount)
	}
}

func TestLayout_AdjacentCJKBreakable(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo 世界 bar", testFont)
	width := prepared.widths[0] + prepared.widths[1] + prepared.widths[2] + 0.1

	batched := e.LayoutWithLines(prepared, width, testLineHeight)
	bTexts := lineTexts(batched.Lines)
	if len(bTexts) != 2 || bTexts[0] != "foo 世" || bTexts[1] != "界 bar" {
		t.Errorf("batched: expected ['foo 世', '界 bar'], got %v", bTexts)
	}

	streamed := collectStreamedLines(e, prepared, width)
	sTexts := lineTexts(streamed)
	if len(sTexts) != 2 || sTexts[0] != "foo 世" || sTexts[1] != "界 bar" {
		t.Errorf("streamed: expected ['foo 世', '界 bar'], got %v", sTexts)
	}

	plain := e.Layout(&prepared.PreparedText, width, testLineHeight)
	if plain.LineCount != 2 {
		t.Errorf("plain: expected lineCount=2, got %d", plain.LineCount)
	}
	if plain.Height != testLineHeight*2 {
		t.Errorf("plain: expected height=%f, got %f", testLineHeight*2, plain.Height)
	}
}

func TestLayout_PrepareAndPrepareWithSegmentsAgree(t *testing.T) {
	e := newTestEngine()
	plain := e.Prepare("Alpha beta gamma", testFont)
	rich := e.PrepareWithSegments("Alpha beta gamma", testFont)

	for _, width := range []float64{40, 80, 200} {
		plainResult := e.Layout(plain, width, testLineHeight)
		richResult := e.Layout(&rich.PreparedText, width, testLineHeight)
		if plainResult != richResult {
			t.Errorf("width=%f: plain=%+v rich=%+v", width, plainResult, richResult)
		}
	}
}

func TestLayout_LocaleResetWorks(t *testing.T) {
	e := newTestEngine()
	e.SetLocale("th")
	thai := e.Prepare("ภาษาไทยภาษาไทย", testFont)
	thaiResult := e.Layout(thai, 80, testLineHeight)
	if thaiResult.LineCount <= 0 {
		t.Errorf("thai: expected lineCount>0, got %d", thaiResult.LineCount)
	}

	e.SetLocale("")
	latin := e.Prepare("hello world", testFont)
	latinResult := e.Layout(latin, 200, testLineHeight)
	if latinResult.LineCount != 1 || latinResult.Height != testLineHeight {
		t.Errorf("latin: expected {1, %f}, got %+v", testLineHeight, latinResult)
	}
}

// --- layout invariants ---

func TestLayout_LineCountMonotonic(t *testing.T) {
	e := newTestEngine()
	prepared := e.Prepare("The quick brown fox jumps over the lazy dog", testFont)
	previous := 0
	for _, width := range []float64{320, 200, 140, 90} {
		result := e.Layout(prepared, width, testLineHeight)
		if result.LineCount < previous {
			t.Errorf("width=%f: lineCount %d < previous %d", width, result.LineCount, previous)
		}
		previous = result.LineCount
	}
}

func TestLayout_TrailingWhitespaceHangs(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("Hello ", testFont)
	widthOfHello := prepared.widths[0]

	plain := e.Layout(&prepared.PreparedText, widthOfHello, testLineHeight)
	if plain.LineCount != 1 {
		t.Errorf("plain: expected lineCount=1, got %d", plain.LineCount)
	}

	withLines := e.LayoutWithLines(prepared, widthOfHello, testLineHeight)
	if withLines.LineCount != 1 {
		t.Errorf("rich: expected lineCount=1, got %d", withLines.LineCount)
	}
	if len(withLines.Lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(withLines.Lines))
	}
	line := withLines.Lines[0]
	if line.Text != "Hello" {
		t.Errorf("expected text 'Hello', got %q", line.Text)
	}
	if line.Width != widthOfHello {
		t.Errorf("expected width %f, got %f", widthOfHello, line.Width)
	}
	if !cursorEqual(line.Start, LayoutCursor{0, 0}) {
		t.Errorf("expected start {0,0}, got %+v", line.Start)
	}
	if !cursorEqual(line.End, LayoutCursor{1, 0}) {
		t.Errorf("expected end {1,0}, got %+v", line.End)
	}
}

func TestLayout_BreaksLongWordsAtGraphemes(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("Superlongword", testFont)
	graphemeWidths := prepared.breakableWidths[0]
	maxWidth := graphemeWidths[0] + graphemeWidths[1] + graphemeWidths[2] + 0.1

	plain := e.Layout(&prepared.PreparedText, maxWidth, testLineHeight)
	rich := e.LayoutWithLines(prepared, maxWidth, testLineHeight)

	if plain.LineCount <= 1 {
		t.Errorf("expected lineCount>1, got %d", plain.LineCount)
	}
	if rich.LineCount != plain.LineCount {
		t.Errorf("rich lineCount %d != plain lineCount %d", rich.LineCount, plain.LineCount)
	}
	if rich.Height != plain.Height {
		t.Errorf("rich height %f != plain height %f", rich.Height, plain.Height)
	}
	joined := strings.Join(lineTexts(rich.Lines), "")
	if joined != "Superlongword" {
		t.Errorf("joined line texts = %q, want 'Superlongword'", joined)
	}
	if !cursorEqual(rich.Lines[0].Start, LayoutCursor{0, 0}) {
		t.Errorf("first line start = %+v, want {0,0}", rich.Lines[0].Start)
	}
	last := rich.Lines[len(rich.Lines)-1]
	if !cursorEqual(last.End, LayoutCursor{1, 0}) {
		t.Errorf("last line end = %+v, want {1,0}", last.End)
	}
}

func TestLayout_MixedDirectionSmokeTest(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("According to محمد الأحمد, the results improved.", testFont)
	result := e.LayoutWithLines(prepared, 120, testLineHeight)

	if result.LineCount < 1 {
		t.Errorf("expected lineCount>=1, got %d", result.LineCount)
	}
	if result.Height != float64(result.LineCount)*testLineHeight {
		t.Errorf("height %f != lineCount*lineHeight %f", result.Height, float64(result.LineCount)*testLineHeight)
	}
	joined := strings.Join(lineTexts(result.Lines), "")
	if joined != "According to محمد الأحمد, the results improved." {
		t.Errorf("joined = %q", joined)
	}
}

func TestLayout_LayoutNextLineReproducesLayoutWithLines(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo trans\u00ADatlantic said \u201Chello\u201D to 世界 and waved.", testFont)
	width := prepared.widths[0] + prepared.widths[1] + prepared.widths[2] + prepared.breakableWidths[4][0] + prepared.discretionaryHyphenWidth + 0.1
	expected := e.LayoutWithLines(prepared, width, testLineHeight)

	actual := collectStreamedLines(e, prepared, width)

	if len(actual) != len(expected.Lines) {
		t.Fatalf("streamed %d lines, expected %d", len(actual), len(expected.Lines))
	}
	for i := range actual {
		if actual[i] != expected.Lines[i] {
			t.Errorf("line %d: got %+v, want %+v", i, actual[i], expected.Lines[i])
		}
	}
}

func TestLayout_MixedScriptCanaryAligned(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("Hello 世界 مرحبا 🌍 test", testFont)
	width := 80.0
	expected := e.LayoutWithLines(prepared, width, testLineHeight)

	expectedTexts := []string{"Hello 世", "界 مرحبا ", "🌍 test"}
	gotTexts := lineTexts(expected.Lines)
	if len(gotTexts) != len(expectedTexts) {
		t.Fatalf("expected %d lines, got %d: %v", len(expectedTexts), len(gotTexts), gotTexts)
	}
	for i := range expectedTexts {
		if gotTexts[i] != expectedTexts[i] {
			t.Errorf("line %d: got %q, want %q", i, gotTexts[i], expectedTexts[i])
		}
	}

	actual := collectStreamedLines(e, prepared, width)
	if len(actual) != len(expected.Lines) {
		t.Fatalf("streamed %d lines, expected %d", len(actual), len(expected.Lines))
	}
	for i := range actual {
		if actual[i] != expected.Lines[i] {
			t.Errorf("streamed line %d: got %+v, want %+v", i, actual[i], expected.Lines[i])
		}
	}
}

func TestLayout_ZWSPNarrowGraphemeBreaking(t *testing.T) {
	e := newTestEngine()
	cases := []string{
		"alpha\u200Bbeta",
		"alpha\u200Bbeta\u200Cgamma",
	}
	for _, text := range cases {
		plain := e.Prepare(text, testFont)
		rich := e.PrepareWithSegments(text, testFont)
		width := 10.0
		plainLC := e.Layout(plain, width, testLineHeight).LineCount
		richLC := e.LayoutWithLines(rich, width, testLineHeight).LineCount
		if plainLC != richLC {
			t.Errorf("text=%q: plain lineCount %d != rich lineCount %d", text, plainLC, richLC)
		}
	}
}

func TestLayout_ZWSPLeadingSpaceStripping(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("生活就像海洋\u200B 只有意志坚定的人才能到达彼岸", testFont)
	width := prepared.widths[0] - 1

	batched := e.LayoutWithLines(prepared, width, testLineHeight)
	streamed := collectStreamedLines(e, prepared, width)

	if len(batched.Lines) != len(streamed) {
		t.Fatalf("batched %d lines, streamed %d lines", len(batched.Lines), len(streamed))
	}
	for i := range batched.Lines {
		if batched.Lines[i] != streamed[i] {
			t.Errorf("line %d: batched=%+v streamed=%+v", i, batched.Lines[i], streamed[i])
		}
	}
}

func TestLayout_LayoutNextLineResumeFromAnyStart(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo trans\u00ADatlantic said \u201Chello\u201D to 世界 and waved. alpha\u200Bbeta 🚀", testFont)
	width := 90.0
	expected := e.LayoutWithLines(prepared, width, testLineHeight)

	if len(expected.Lines) <= 2 {
		t.Fatalf("expected >2 lines, got %d", len(expected.Lines))
	}

	for i := 0; i < len(expected.Lines); i++ {
		suffix := collectStreamedLinesFrom(e, prepared, width, expected.Lines[i].Start)
		expectedSuffix := expected.Lines[i:]
		if len(suffix) != len(expectedSuffix) {
			t.Errorf("from line %d: got %d lines, want %d", i, len(suffix), len(expectedSuffix))
			continue
		}
		for j := range suffix {
			if suffix[j] != expectedSuffix[j] {
				t.Errorf("from line %d, sub-line %d: got %+v, want %+v", i, j, suffix[j], expectedSuffix[j])
			}
		}
	}

	if line := e.LayoutNextLine(prepared, terminalCursor(prepared), width); line != nil {
		t.Errorf("expected nil at terminal cursor, got %+v", line)
	}
}

func TestLayout_RichLineBoundaryReconstruction(t *testing.T) {
	e := newTestEngine()
	cases := []string{
		"a b c",
		"  Hello\t \n  World  ",
		"foo trans\u00ADatlantic said \u201Chello\u201D to 世界 and waved.",
		"According to محمد الأحمد, the results improved.",
		"see https://example.com/reports/q3?lang=ar&mode=full now",
		"alpha\u200Bbeta gamma",
	}
	widths := []float64{40, 80, 120, 200}

	for _, text := range cases {
		prepared := e.PrepareWithSegments(text, testFont)
		expected := strings.Join(prepared.Segments, "")

		for _, width := range widths {
			batched := e.LayoutWithLines(prepared, width, testLineHeight)
			streamed := collectStreamedLines(e, prepared, width)

			batchedRecon := reconstructFromLineBoundaries(prepared, batched.Lines)
			if batchedRecon != expected {
				t.Errorf("text=%q width=%f batched recon=%q want=%q", text, width, batchedRecon, expected)
			}
			streamedRecon := reconstructFromLineBoundaries(prepared, streamed)
			if streamedRecon != expected {
				t.Errorf("text=%q width=%f streamed recon=%q want=%q", text, width, streamedRecon, expected)
			}
			walkedRecon := reconstructFromWalkedRanges(e, prepared, width)
			if walkedRecon != expected {
				t.Errorf("text=%q width=%f walked recon=%q want=%q", text, width, walkedRecon, expected)
			}
		}
	}
}

func TestLayout_SoftHyphenRoundTrip(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo trans\u00ADatlantic", testFont)
	width := prepared.widths[0] +
		prepared.widths[1] +
		prepared.widths[2] +
		prepared.breakableWidths[4][0] +
		prepared.discretionaryHyphenWidth +
		0.1
	result := e.LayoutWithLines(prepared, width, testLineHeight)

	rendered := strings.Join(lineTexts(result.Lines), "")
	if rendered != "foo trans-atlantic" {
		t.Errorf("rendered = %q, want 'foo trans-atlantic'", rendered)
	}

	recon := reconstructFromLineBoundaries(prepared, result.Lines)
	if recon != "foo trans\u00ADatlantic" {
		t.Errorf("recon = %q, want 'foo trans\\u00ADatlantic'", recon)
	}
}

func TestLayout_VariableWidthStreamingContiguous(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments(
		"foo trans\u00ADatlantic said \u201Chello\u201D to 世界 and waved. According to محمد الأحمد, alpha\u200Bbeta 🚀",
		testFont,
	)
	widths := []float64{140, 72, 108, 64, 160, 84, 116, 70, 180, 92, 128, 76}
	lines := collectStreamedLinesWithWidths(e, prepared, widths)
	expected := strings.Join(prepared.Segments, "")

	if len(lines) <= 2 {
		t.Fatalf("expected >2 lines, got %d", len(lines))
	}
	if !cursorEqual(lines[0].Start, LayoutCursor{0, 0}) {
		t.Errorf("first line start = %+v, want {0,0}", lines[0].Start)
	}
	for i := range lines {
		if compareCursors(lines[i].End, lines[i].Start) <= 0 {
			t.Errorf("line %d: end %+v not > start %+v", i, lines[i].End, lines[i].Start)
		}
		if i > 0 && !cursorEqual(lines[i].Start, lines[i-1].End) {
			t.Errorf("line %d: start %+v != prev end %+v", i, lines[i].Start, lines[i-1].End)
		}
	}
	last := lines[len(lines)-1]
	tc := terminalCursor(prepared)
	if !cursorEqual(last.End, tc) {
		t.Errorf("last line end = %+v, want %+v", last.End, tc)
	}
	recon := reconstructFromLineBoundaries(prepared, lines)
	if recon != expected {
		t.Errorf("recon = %q, want %q", recon, expected)
	}
	if line := e.LayoutNextLine(prepared, tc, widths[len(widths)-1]); line != nil {
		t.Errorf("expected nil at terminal, got %+v", line)
	}
}

func TestLayout_VariableWidthStreamingPreWrap(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo\n  bar baz\n\tquux quuz", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	widths := []float64{200, 62, 80, 200, 72, 200}
	lines := collectStreamedLinesWithWidths(e, prepared, widths)
	expected := strings.Join(prepared.Segments, "")

	if len(lines) < 4 {
		t.Fatalf("expected >=4 lines, got %d", len(lines))
	}
	if !cursorEqual(lines[0].Start, LayoutCursor{0, 0}) {
		t.Errorf("first line start = %+v, want {0,0}", lines[0].Start)
	}
	for i := range lines {
		if compareCursors(lines[i].End, lines[i].Start) <= 0 {
			t.Errorf("line %d: end %+v not > start %+v", i, lines[i].End, lines[i].Start)
		}
		if i > 0 && !cursorEqual(lines[i].Start, lines[i-1].End) {
			t.Errorf("line %d: start %+v != prev end %+v", i, lines[i].Start, lines[i-1].End)
		}
	}
	last := lines[len(lines)-1]
	tc := terminalCursor(prepared)
	if !cursorEqual(last.End, tc) {
		t.Errorf("last line end = %+v, want %+v", last.End, tc)
	}
	recon := reconstructFromLineBoundaries(prepared, lines)
	if recon != expected {
		t.Errorf("recon = %q, want %q", recon, expected)
	}
	if line := e.LayoutNextLine(prepared, tc, widths[len(widths)-1]); line != nil {
		t.Errorf("expected nil at terminal, got %+v", line)
	}
}

func TestLayout_PreWrapHangingSpaces(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo   bar", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	width := measureWidth("foo", testFont) + 0.1
	lines := e.LayoutWithLines(prepared, width, testLineHeight)
	if lines.LineCount != 2 {
		t.Errorf("expected lineCount=2, got %d", lines.LineCount)
	}
	texts := lineTexts(lines.Lines)
	if len(texts) != 2 || texts[0] != "foo   " || texts[1] != "bar" {
		t.Errorf("expected ['foo   ', 'bar'], got %v", texts)
	}
	plain := e.Layout(&prepared.PreparedText, width, testLineHeight)
	if plain.LineCount != 2 {
		t.Errorf("plain: expected lineCount=2, got %d", plain.LineCount)
	}
}

func TestLayout_PreWrapHardBreaks(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("a\nb", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	lines := e.LayoutWithLines(prepared, 200, testLineHeight)
	texts := lineTexts(lines.Lines)
	if len(texts) != 2 || texts[0] != "a" || texts[1] != "b" {
		t.Errorf("expected ['a', 'b'], got %v", texts)
	}
	plain := e.Layout(&prepared.PreparedText, 200, testLineHeight)
	if plain.LineCount != 2 {
		t.Errorf("plain: expected lineCount=2, got %d", plain.LineCount)
	}
}

func TestLayout_PreWrapTabsHanging(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("a\tb", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	spaceWidth := measureWidth(" ", testFont)
	prefixWidth := measureWidth("a", testFont)
	tabAdvance := NextTabAdvance(prefixWidth, spaceWidth, 8)
	textWidth := prefixWidth + tabAdvance + measureWidth("b", testFont)
	width := textWidth - 0.1

	lines := e.LayoutWithLines(prepared, width, testLineHeight)
	texts := lineTexts(lines.Lines)
	if len(texts) != 2 || texts[0] != "a\t" || texts[1] != "b" {
		t.Errorf("expected ['a\\t', 'b'], got %v", texts)
	}
	plain := e.Layout(&prepared.PreparedText, width, testLineHeight)
	if plain.LineCount != 2 {
		t.Errorf("plain: expected lineCount=2, got %d", plain.LineCount)
	}
}

func TestLayout_PreWrapConsecutiveTabs(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("a\t\tb", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	spaceWidth := measureWidth(" ", testFont)
	prefixWidth := measureWidth("a", testFont)
	firstTabAdvance := NextTabAdvance(prefixWidth, spaceWidth, 8)
	afterFirstTab := prefixWidth + firstTabAdvance
	secondTabAdvance := NextTabAdvance(afterFirstTab, spaceWidth, 8)
	width := prefixWidth + firstTabAdvance + secondTabAdvance - 0.1

	lines := e.LayoutWithLines(prepared, width, testLineHeight)
	texts := lineTexts(lines.Lines)
	if len(texts) != 2 || texts[0] != "a\t\t" || texts[1] != "b" {
		t.Errorf("expected ['a\\t\\t', 'b'], got %v", texts)
	}
	plain := e.Layout(&prepared.PreparedText, width, testLineHeight)
	if plain.LineCount != 2 {
		t.Errorf("plain: expected lineCount=2, got %d", plain.LineCount)
	}
}

func TestLayout_PreWrapWhitespaceOnlyMiddleLines(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo\n  \nbar", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	lines := e.LayoutWithLines(prepared, 200, testLineHeight)
	texts := lineTexts(lines.Lines)
	if len(texts) != 3 || texts[0] != "foo" || texts[1] != "  " || texts[2] != "bar" {
		t.Errorf("expected ['foo', '  ', 'bar'], got %v", texts)
	}
	plain := e.Layout(&prepared.PreparedText, 200, testLineHeight)
	if plain.LineCount != 3 || plain.Height != testLineHeight*3 {
		t.Errorf("plain: expected {3, %f}, got %+v", testLineHeight*3, plain)
	}
}

func TestLayout_PreWrapTrailingSpacesBeforeHardBreak(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo  \nbar", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	lines := e.LayoutWithLines(prepared, 200, testLineHeight)
	texts := lineTexts(lines.Lines)
	if len(texts) != 2 || texts[0] != "foo  " || texts[1] != "bar" {
		t.Errorf("expected ['foo  ', 'bar'], got %v", texts)
	}
	plain := e.Layout(&prepared.PreparedText, 200, testLineHeight)
	if plain.LineCount != 2 || plain.Height != testLineHeight*2 {
		t.Errorf("plain: expected {2, %f}, got %+v", testLineHeight*2, plain)
	}
}

func TestLayout_PreWrapTrailingTabsBeforeHardBreak(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo\t\nbar", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	lines := e.LayoutWithLines(prepared, 200, testLineHeight)
	texts := lineTexts(lines.Lines)
	if len(texts) != 2 || texts[0] != "foo\t" || texts[1] != "bar" {
		t.Errorf("expected ['foo\\t', 'bar'], got %v", texts)
	}
	plain := e.Layout(&prepared.PreparedText, 200, testLineHeight)
	if plain.LineCount != 2 || plain.Height != testLineHeight*2 {
		t.Errorf("plain: expected {2, %f}, got %+v", testLineHeight*2, plain)
	}
}

func TestLayout_PreWrapTabStopsRestartAfterHardBreak(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo\n\tbar", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	lines := e.LayoutWithLines(prepared, 200, testLineHeight)
	spaceWidth := measureWidth(" ", testFont)
	expectedSecondLineWidth := NextTabAdvance(0, spaceWidth, 8) + measureWidth("bar", testFont)

	texts := lineTexts(lines.Lines)
	if len(texts) != 2 || texts[0] != "foo" || texts[1] != "\tbar" {
		t.Errorf("expected ['foo', '\\tbar'], got %v", texts)
	}
	if math.Abs(lines.Lines[1].Width-expectedSecondLineWidth) > 1e-5 {
		t.Errorf("second line width = %f, want %f", lines.Lines[1].Width, expectedSecondLineWidth)
	}
}

func TestLayout_LayoutNextLineAlignedPreWrap(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo\n  bar baz\nquux", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	width := measureWidth("  bar", testFont) + 0.1
	expected := e.LayoutWithLines(prepared, width, testLineHeight)

	actual := collectStreamedLines(e, prepared, width)

	if len(actual) != len(expected.Lines) {
		t.Fatalf("streamed %d lines, expected %d", len(actual), len(expected.Lines))
	}
	for i := range actual {
		if actual[i] != expected.Lines[i] {
			t.Errorf("line %d: got %+v, want %+v", i, actual[i], expected.Lines[i])
		}
	}
}

func TestLayout_PreWrapConsecutiveHardBreaks(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("\n\n", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	lines := e.LayoutWithLines(prepared, 200, testLineHeight)
	texts := lineTexts(lines.Lines)
	if len(texts) != 2 || texts[0] != "" || texts[1] != "" {
		t.Errorf("expected ['', ''], got %v", texts)
	}
	plain := e.Layout(&prepared.PreparedText, 200, testLineHeight)
	if plain.LineCount != 2 || plain.Height != testLineHeight*2 {
		t.Errorf("plain: expected {2, %f}, got %+v", testLineHeight*2, plain)
	}
}

func TestLayout_PreWrapNoExtraTrailingLine(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("a\n", testFont, PrepareOptions{WhiteSpace: WhiteSpacePreWrap})
	lines := e.LayoutWithLines(prepared, 200, testLineHeight)
	texts := lineTexts(lines.Lines)
	if len(texts) != 1 || texts[0] != "a" {
		t.Errorf("expected ['a'], got %v", texts)
	}
	plain := e.Layout(&prepared.PreparedText, 200, testLineHeight)
	if plain.LineCount != 1 || plain.Height != testLineHeight {
		t.Errorf("plain: expected {1, %f}, got %+v", testLineHeight, plain)
	}
}

func TestLayout_OverlongBreakableSegmentWrapsToFreshLine(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo abcdefghijk", testFont)
	prefixWidth := prepared.widths[0] + prepared.widths[1]
	wordBreaks := prepared.breakableWidths[2]
	width := prefixWidth + wordBreaks[0] + wordBreaks[1] + 0.1

	batched := e.LayoutWithLines(prepared, width, testLineHeight)
	if batched.Lines[0].Text != "foo " {
		t.Errorf("first line = %q, want 'foo '", batched.Lines[0].Text)
	}
	if !strings.HasPrefix(batched.Lines[1].Text, "ab") {
		t.Errorf("second line = %q, want prefix 'ab'", batched.Lines[1].Text)
	}

	streamed := e.LayoutNextLine(prepared, LayoutCursor{0, 0}, width)
	if streamed == nil || streamed.Text != "foo " {
		var text string
		if streamed != nil {
			text = streamed.Text
		}
		t.Errorf("streamed first line = %q, want 'foo '", text)
	}

	plain := e.Layout(&prepared.PreparedText, width, testLineHeight)
	if plain.LineCount != batched.LineCount {
		t.Errorf("plain lineCount %d != batched lineCount %d", plain.LineCount, batched.LineCount)
	}
}

func TestLayout_WalkLineRangesReproducesGeometry(t *testing.T) {
	e := newTestEngine()
	prepared := e.PrepareWithSegments("foo trans\u00ADatlantic said \u201Chello\u201D to 世界 and waved.", testFont)
	width := prepared.widths[0] + prepared.widths[1] + prepared.widths[2] + prepared.breakableWidths[4][0] + prepared.discretionaryHyphenWidth + 0.1
	expected := e.LayoutWithLines(prepared, width, testLineHeight)

	var actual []LayoutLineRange
	lineCount := e.WalkLineRanges(prepared, width, func(line LayoutLineRange) {
		actual = append(actual, line)
	})

	if lineCount != expected.LineCount {
		t.Errorf("walked lineCount %d != expected %d", lineCount, expected.LineCount)
	}
	if len(actual) != len(expected.Lines) {
		t.Fatalf("walked %d ranges, expected %d", len(actual), len(expected.Lines))
	}
	for i := range actual {
		exp := expected.Lines[i]
		if actual[i].Width != exp.Width {
			t.Errorf("range %d: width %f != %f", i, actual[i].Width, exp.Width)
		}
		if !cursorEqual(actual[i].Start, exp.Start) {
			t.Errorf("range %d: start %+v != %+v", i, actual[i].Start, exp.Start)
		}
		if !cursorEqual(actual[i].End, exp.End) {
			t.Errorf("range %d: end %+v != %+v", i, actual[i].End, exp.End)
		}
	}
}

func TestLayout_CountPreparedLinesAlignedWithWalked(t *testing.T) {
	e := newTestEngine()
	texts := []string{
		"The quick brown fox jumps over the lazy dog.",
		"said \u201Chello\u201D to 世界 and waved.",
		"مرحبا، عالم؟",
		"author 7:00-9:00 only",
		"alpha\u200Bbeta gamma",
	}
	widths := []float64{40, 80, 120, 200}

	for _, text := range texts {
		prepared := e.PrepareWithSegments(text, testFont)
		for _, width := range widths {
			counted := countPreparedLines(&prepared.PreparedText, width, e.profile)
			var walked int
			walkPreparedLines(&prepared.PreparedText, width, e.profile, func(_ internalLayoutLine) {})
			walked = countPreparedLines(&prepared.PreparedText, width, e.profile)
			if counted != walked {
				t.Errorf("text=%q width=%f: counted=%d walked=%d", text, width, counted, walked)
			}
		}
	}
}
