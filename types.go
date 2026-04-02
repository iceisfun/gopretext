// Package gopretext provides fast text layout with Unicode-aware word breaking,
// CJK support, bidirectional text metadata, and pluggable font measurement.
//
// The library uses a two-phase design: an expensive Prepare call segments and
// measures text once, producing a PreparedText handle. The cheap Layout call
// then computes line count and height from cached widths using pure arithmetic,
// suitable for calling on every resize.
//
// Text measurement is pluggable via the TextMeasurer interface, allowing any
// font backend (freetype, harfbuzz, or the included FakeMeasurer for testing).
//
// Basic usage:
//
//	engine := gopretext.NewEngine(measurer)
//	prepared := engine.Prepare(text, "16px Inter")
//	result := engine.Layout(prepared, maxWidth, lineHeight)
//	fmt.Println(result.LineCount, result.Height)
package gopretext

// SegmentBreakKind classifies the break behavior of a text segment.
// Each segment produced during text preparation carries exactly one kind.
type SegmentBreakKind string

// Segment break kinds used by the text preparation phase. The engine
// distinguishes eight break behaviors to faithfully model CSS white-space
// and Unicode line-breaking rules.
const (
	// KindText is a normal word or punctuation segment with no special break behavior.
	KindText SegmentBreakKind = "text"
	// KindSpace is a collapsible whitespace segment that acts as a break opportunity.
	KindSpace SegmentBreakKind = "space"
	// KindPreservedSpace is a whitespace segment kept visible in pre-wrap mode.
	KindPreservedSpace SegmentBreakKind = "preserved-space"
	// KindTab is a tab character that advances to the next tab stop.
	KindTab SegmentBreakKind = "tab"
	// KindGlue is a non-breaking inline unit such as NBSP, NNBSP, or word joiner.
	KindGlue SegmentBreakKind = "glue"
	// KindZeroWidthBreak is a zero-width break opportunity such as ZWSP.
	KindZeroWidthBreak SegmentBreakKind = "zero-width-break"
	// KindSoftHyphen is a discretionary hyphen that is invisible unless it wins a break.
	KindSoftHyphen SegmentBreakKind = "soft-hyphen"
	// KindHardBreak is a forced line break such as a newline character.
	KindHardBreak SegmentBreakKind = "hard-break"
)

// WhiteSpaceMode selects the CSS white-space model for text preparation.
// The mode affects how spaces, tabs, and newlines are preserved or collapsed.
type WhiteSpaceMode string

// WhiteSpaceNormal collapses runs of whitespace into single break opportunities.
// WhiteSpacePreWrap preserves ordinary spaces, tabs, and hard breaks.
const (
	WhiteSpaceNormal  WhiteSpaceMode = "normal"
	WhiteSpacePreWrap WhiteSpaceMode = "pre-wrap"
)

// LayoutCursor is a position within prepared text, addressing a grapheme
// inside a segment. It is used as the start and end boundary of laid-out lines.
type LayoutCursor struct {
	SegmentIndex  int // Zero-based index into the prepared segment array.
	GraphemeIndex int // Zero-based grapheme offset within the segment.
}

// LayoutResult is the output of Engine.Layout: line count and total block height.
type LayoutResult struct {
	LineCount int     // Number of wrapped lines.
	Height    float64 // Total block height (LineCount * lineHeight).
}

// LayoutLine is a single laid-out line with its materialized text, measured
// width, and boundary cursors into the prepared segment array.
type LayoutLine struct {
	Text  string       // Materialized line text including any trailing discretionary hyphen.
	Width float64      // Measured advance width of the line content.
	Start LayoutCursor // Cursor at the first grapheme of this line.
	End   LayoutCursor // Cursor one past the last consumed grapheme.
}

// LayoutLineRange is a lightweight line geometry record without materialized
// text, used by Engine.WalkLineRanges for aggregate layout work like shrinkwrap.
type LayoutLineRange struct {
	Width float64      // Measured advance width of the line content.
	Start LayoutCursor // Cursor at the first grapheme of this line.
	End   LayoutCursor // Cursor one past the last consumed grapheme.
}

// LayoutLinesResult extends LayoutResult with per-line data returned by
// Engine.LayoutWithLines.
type LayoutLinesResult struct {
	LineCount int          // Number of wrapped lines.
	Height    float64      // Total block height (LineCount * lineHeight).
	Lines     []LayoutLine // Per-line text, width, and boundary cursors.
}

// PrepareOptions configures the text preparation phase. Pass it as the
// optional last argument to Engine.Prepare or Engine.PrepareWithSegments.
type PrepareOptions struct {
	WhiteSpace WhiteSpaceMode // Defaults to WhiteSpaceNormal if empty.
}

// EngineProfile configures browser-like line-fitting behavior. Use
// DefaultEngineProfile for a reasonable starting point, or set individual
// fields to match a specific browser engine.
type EngineProfile struct {
	LineFitEpsilon                     float64 // Tolerance added to maxWidth when testing line fit.
	CarryCJKAfterClosingQuote          bool    // Carry CJK content past a closing quote onto the same line.
	PreferPrefixWidthsForBreakableRuns bool    // Use prefix-sum widths for breakable run measurement.
	PreferEarlySoftHyphenBreak         bool    // Prefer breaking at an earlier soft hyphen when possible.
}

// preparedLineChunk is a hard-break-bounded range of prepared segments.
type preparedLineChunk struct {
	startSegmentIndex       int
	endSegmentIndex         int
	consumedEndSegmentIndex int
}

// segmentMetrics holds cached measurement data for a single text segment.
type segmentMetrics struct {
	width               float64
	containsCJK         bool
	emojiCount          int
	emojiCountComputed  bool
	graphemeWidths      []float64 // nil = single grapheme or not yet computed
	graphemeWidthsDone  bool
	graphemePrefixWidths     []float64
	graphemePrefixWidthsDone bool
}

// PreparedText is an opaque handle produced by Engine.Prepare. It holds
// pre-measured segment widths and break metadata so that Engine.Layout can
// compute line count and height with pure arithmetic and no further
// measurement calls. Do not construct PreparedText directly; always use
// Engine.Prepare or Engine.PrepareWithSegments.
type PreparedText struct {
	widths               []float64
	lineEndFitAdvances   []float64
	lineEndPaintAdvances []float64
	kinds                []SegmentBreakKind
	simpleLineWalkFastPath bool
	segLevels            []int8 // nil = no bidi
	breakableWidths      [][]float64
	breakablePrefixWidths [][]float64
	discretionaryHyphenWidth float64
	tabStopAdvance       float64
	chunks               []preparedLineChunk
	segments             []string // only populated internally when includeSegments=true
}

// PreparedTextWithSegments extends PreparedText with the segment text array,
// enabling line text materialization and custom rendering. Produced by
// Engine.PrepareWithSegments and required by Engine.LayoutWithLines,
// Engine.LayoutNextLine, and Engine.WalkLineRanges.
type PreparedTextWithSegments struct {
	PreparedText
	Segments []string // The original text split into measured segments.
}

// PrepareProfile contains diagnostic timing and segment counts from
// Engine.ProfilePrepare. Useful for benchmarking the preparation phase.
type PrepareProfile struct {
	AnalysisMs        float64 // Time spent in text analysis (segmentation, merging).
	MeasureMs         float64 // Time spent measuring segments with the TextMeasurer.
	TotalMs           float64 // Wall-clock total for the entire prepare call.
	AnalysisSegments  int     // Number of segments after analysis before measurement.
	PreparedSegments  int     // Number of segments in the final PreparedText.
	BreakableSegments int     // Number of segments that contain internal break opportunities.
}

// internalLayoutLine is the line-break engine's output, used internally
// before text materialization.
type internalLayoutLine struct {
	startSegmentIndex  int
	startGraphemeIndex int
	endSegmentIndex    int
	endGraphemeIndex   int
	width              float64
}
