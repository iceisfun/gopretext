package gopretext

// SegmentBreakKind classifies the break behavior of a text segment.
type SegmentBreakKind string

const (
	KindText           SegmentBreakKind = "text"
	KindSpace          SegmentBreakKind = "space"
	KindPreservedSpace SegmentBreakKind = "preserved-space"
	KindTab            SegmentBreakKind = "tab"
	KindGlue           SegmentBreakKind = "glue"
	KindZeroWidthBreak SegmentBreakKind = "zero-width-break"
	KindSoftHyphen     SegmentBreakKind = "soft-hyphen"
	KindHardBreak      SegmentBreakKind = "hard-break"
)

// WhiteSpaceMode selects the CSS white-space model for text preparation.
type WhiteSpaceMode string

const (
	WhiteSpaceNormal  WhiteSpaceMode = "normal"
	WhiteSpacePreWrap WhiteSpaceMode = "pre-wrap"
)

// LayoutCursor is a position within prepared text, addressing a grapheme
// inside a segment.
type LayoutCursor struct {
	SegmentIndex  int
	GraphemeIndex int
}

// LayoutResult is the output of Layout: line count and total block height.
type LayoutResult struct {
	LineCount int
	Height    float64
}

// LayoutLine is a single laid-out line with its text, measured width, and
// boundary cursors into the prepared segment array.
type LayoutLine struct {
	Text  string
	Width float64
	Start LayoutCursor
	End   LayoutCursor
}

// LayoutLineRange is a lightweight line geometry record without materialized
// text, used by WalkLineRanges.
type LayoutLineRange struct {
	Width float64
	Start LayoutCursor
	End   LayoutCursor
}

// LayoutLinesResult extends LayoutResult with per-line data.
type LayoutLinesResult struct {
	LineCount int
	Height    float64
	Lines     []LayoutLine
}

// PrepareOptions configures the text preparation phase.
type PrepareOptions struct {
	WhiteSpace WhiteSpaceMode
}

// EngineProfile configures browser-like line-fitting behavior.
type EngineProfile struct {
	LineFitEpsilon                     float64
	CarryCJKAfterClosingQuote          bool
	PreferPrefixWidthsForBreakableRuns bool
	PreferEarlySoftHyphenBreak         bool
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

// PreparedText is an opaque handle produced by Engine.Prepare. Pass it to
// Engine.Layout for fast height computation.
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
// enabling line text materialization and custom rendering.
type PreparedTextWithSegments struct {
	PreparedText
	Segments []string
}

// PrepareProfile contains diagnostic timing from Engine.ProfilePrepare.
type PrepareProfile struct {
	AnalysisMs       float64
	MeasureMs        float64
	TotalMs          float64
	AnalysisSegments int
	PreparedSegments int
	BreakableSegments int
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
