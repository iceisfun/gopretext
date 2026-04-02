package gopretext

import (
	"math"
	"strings"
	"sync"

	"github.com/rivo/uniseg"
)

var graphemeCachePool = sync.Pool{
	New: func() any { return make(map[int][]string, 16) },
}

func getPooledGraphemeCache() map[int][]string {
	return graphemeCachePool.Get().(map[int][]string)
}

func returnGraphemeCache(cache map[int][]string) {
	clear(cache)
	graphemeCachePool.Put(cache)
}

// Prepare analyzes and measures text in a two-phase pipeline: first it segments
// the text using Unicode word boundaries and applies script-aware preprocessing
// rules, then it measures each segment with the engine's TextMeasurer. The
// returned PreparedText is an opaque handle that can be passed to Layout any
// number of times at different widths without re-measuring. The font parameter
// is a CSS-style font string (e.g. "16px sans-serif") forwarded to the measurer.
// Use PrepareOptions to select a non-default white-space mode such as pre-wrap.
func (e *Engine) Prepare(text, font string, opts ...PrepareOptions) *PreparedText {
	ws := WhiteSpaceNormal
	if len(opts) > 0 && opts[0].WhiteSpace != "" {
		ws = opts[0].WhiteSpace
	}
	analysis := analyzeText(text, analysisProfile{
		carryCJKAfterClosingQuote: e.profile.CarryCJKAfterClosingQuote,
	}, ws)
	return e.measureAnalysisResult(analysis, font, false)
}

// PrepareWithSegments performs the same two-phase analysis and measurement as
// Prepare but returns a PreparedTextWithSegments that also exposes the segment
// text array. Use this variant when you need line text materialization
// (LayoutWithLines, LayoutNextLine), geometry walking (WalkLineRanges),
// or custom rendering that reads segment-level data.
func (e *Engine) PrepareWithSegments(text, font string, opts ...PrepareOptions) *PreparedTextWithSegments {
	ws := WhiteSpaceNormal
	if len(opts) > 0 && opts[0].WhiteSpace != "" {
		ws = opts[0].WhiteSpace
	}
	analysis := analyzeText(text, analysisProfile{
		carryCJKAfterClosingQuote: e.profile.CarryCJKAfterClosingQuote,
	}, ws)
	p := e.measureAnalysisResult(analysis, font, true)
	return &PreparedTextWithSegments{
		PreparedText: *p,
		Segments:     p.segments,
	}
}

// Layout computes the line count and total block height for prepared text at
// the given column width and line height. It is the resize hot path: pure
// arithmetic over pre-measured segment widths with no DOM reads, canvas calls,
// string work, or heap allocations. Call it as often as needed when the
// available width changes.
func (e *Engine) Layout(p *PreparedText, maxWidth, lineHeight float64) LayoutResult {
	lineCount := countPreparedLines(p, maxWidth, e.profile)
	return LayoutResult{LineCount: lineCount, Height: float64(lineCount) * lineHeight}
}

// LayoutWithLines materializes every line's text string, measured width, and
// boundary cursors alongside the aggregate line count and height. It requires a
// PreparedTextWithSegments (from PrepareWithSegments) because line text is
// reconstructed from the segment array. Use Layout instead when only the line
// count and height are needed.
func (e *Engine) LayoutWithLines(p *PreparedTextWithSegments, maxWidth, lineHeight float64) LayoutLinesResult {
	var lines []LayoutLine
	if len(p.widths) == 0 {
		return LayoutLinesResult{LineCount: 0, Height: 0, Lines: lines}
	}

	graphemeCache := getPooledGraphemeCache()
	defer returnGraphemeCache(graphemeCache)
	lineCount := walkPreparedLines(&p.PreparedText, maxWidth, e.profile, func(line internalLayoutLine) {
		lines = append(lines, materializeLayoutLine(p, graphemeCache, line))
	})

	return LayoutLinesResult{
		LineCount: lineCount,
		Height:    float64(lineCount) * lineHeight,
		Lines:     lines,
	}
}

// LayoutNextLine returns the next line starting from the given cursor, or nil
// when the text is exhausted. Each call advances by one line, so callers can
// iterate with a different maxWidth per line for variable-width or streaming
// layout (e.g. flowing text around obstacles). Start with a zero-value
// LayoutCursor for the first line, then pass the returned line's End cursor
// as the start of the next call.
func (e *Engine) LayoutNextLine(p *PreparedTextWithSegments, start LayoutCursor, maxWidth float64) *LayoutLine {
	line := layoutNextLineRange(&p.PreparedText, start, maxWidth, e.profile)
	if line == nil {
		return nil
	}
	graphemeCache := getPooledGraphemeCache()
	defer returnGraphemeCache(graphemeCache)
	result := materializeLayoutLine(p, graphemeCache, *line)
	return &result
}

// WalkLineRanges walks every line's geometry (width and boundary cursors)
// without materializing line text strings. The callback fn is invoked once per
// line in order. WalkLineRanges returns the total line count. Prefer this over
// LayoutWithLines for aggregate layout work such as shrinkwrap or hit testing
// where the line text itself is not needed.
func (e *Engine) WalkLineRanges(p *PreparedTextWithSegments, maxWidth float64, fn func(LayoutLineRange)) int {
	if len(p.widths) == 0 {
		return 0
	}
	return walkPreparedLines(&p.PreparedText, maxWidth, e.profile, func(line internalLayoutLine) {
		fn(toLayoutLineRange(line))
	})
}

// MeasureNaturalWidth returns the intrinsic (natural) width of the prepared
// text, defined as the width of the widest line when no soft wrapping occurs.
// This is the minimum column width at which the text fits without any
// word-wrap breaks.
func (e *Engine) MeasureNaturalWidth(p *PreparedTextWithSegments) float64 {
	maxWidth := 0.0
	e.WalkLineRanges(p, math.MaxFloat64, func(line LayoutLineRange) {
		if line.Width > maxWidth {
			maxWidth = line.Width
		}
	})
	return maxWidth
}

// --- internal measurement wiring ---

// measureAnalysisResult wires analysis output through the engine's measurer
// to produce a PreparedText. The includeSegments flag controls whether the
// segment text array is populated (for the rich API).
func (e *Engine) measureAnalysisResult(analysis textAnalysis, font string, includeSegments bool) *PreparedText {
	cache := e.getSegmentMetricCache(font)

	hyphenMetrics := e.getSegmentMetrics("-", font, cache)
	spaceMetrics := e.getSegmentMetrics(" ", font, cache)
	discretionaryHyphenWidth := hyphenMetrics.width
	spaceWidth := spaceMetrics.width
	tabStopAdvance := spaceWidth * 8

	if analysis.len == 0 {
		p := &PreparedText{
			simpleLineWalkFastPath: true,
		}
		if includeSegments {
			p.segments = []string{}
		}
		return p
	}

	var widths []float64
	var lineEndFitAdvances []float64
	var lineEndPaintAdvances []float64
	var kinds []SegmentBreakKind
	simpleLineWalkFastPath := len(analysis.chunks) <= 1
	var segStarts []int
	if includeSegments {
		segStarts = []int{}
	}
	var breakableWidths [][]float64
	var breakablePrefixWidths [][]float64
	var segments []string
	if includeSegments {
		segments = []string{}
	}
	preparedStartByAnalysisIndex := make([]int, analysis.len)
	preparedEndByAnalysisIndex := make([]int, analysis.len)

	pushMeasuredSegment := func(
		text string, width, fitAdv, paintAdv float64,
		kind SegmentBreakKind, start int,
		breakable, breakablePrefix []float64,
	) {
		if kind != KindText && kind != KindSpace && kind != KindZeroWidthBreak {
			simpleLineWalkFastPath = false
		}
		widths = append(widths, width)
		lineEndFitAdvances = append(lineEndFitAdvances, fitAdv)
		lineEndPaintAdvances = append(lineEndPaintAdvances, paintAdv)
		kinds = append(kinds, kind)
		if segStarts != nil {
			segStarts = append(segStarts, start)
		}
		breakableWidths = append(breakableWidths, breakable)
		breakablePrefixWidths = append(breakablePrefixWidths, breakablePrefix)
		if segments != nil {
			segments = append(segments, text)
		}
	}

	for mi := 0; mi < analysis.len; mi++ {
		preparedStartByAnalysisIndex[mi] = len(widths)
		segText := analysis.texts[mi]
		segWordLike := analysis.isWordLike[mi]
		segKind := analysis.kinds[mi]
		segStart := analysis.starts[mi]

		if segKind == KindSoftHyphen {
			pushMeasuredSegment(segText, 0, discretionaryHyphenWidth, discretionaryHyphenWidth, segKind, segStart, nil, nil)
			preparedEndByAnalysisIndex[mi] = len(widths)
			continue
		}

		if segKind == KindHardBreak {
			pushMeasuredSegment(segText, 0, 0, 0, segKind, segStart, nil, nil)
			preparedEndByAnalysisIndex[mi] = len(widths)
			continue
		}

		if segKind == KindTab {
			pushMeasuredSegment(segText, 0, 0, 0, segKind, segStart, nil, nil)
			preparedEndByAnalysisIndex[mi] = len(widths)
			continue
		}

		segMetrics := e.getSegmentMetrics(segText, font, cache)

		if segKind == KindText && segMetrics.containsCJK {
			var unitBuf strings.Builder
			unitStart := 0

			remaining := segText
			graphemeOffset := 0
			for len(remaining) > 0 {
				grapheme, rest, _, _ := uniseg.FirstGraphemeClusterInString(remaining, -1)
				graphemeByteStart := graphemeOffset

				if unitBuf.Len() == 0 {
					unitBuf.WriteString(grapheme)
					unitStart = graphemeByteStart
					remaining = rest
					graphemeOffset += len(grapheme)
					continue
				}

				unitText := unitBuf.String()
				firstRune := firstRuneOf(grapheme)
				if KinsokuEnd[firstRuneOf(unitText)] ||
					KinsokuStart[firstRune] ||
					LeftStickyPunctuation[firstRune] ||
					(e.profile.CarryCJKAfterClosingQuote &&
						IsCJK(firstRune) &&
						EndsWithClosingQuote(unitText)) {
					unitBuf.WriteString(grapheme)
					remaining = rest
					graphemeOffset += len(grapheme)
					continue
				}

				unitMetrics := e.getSegmentMetrics(unitText, font, cache)
				w := unitMetrics.width
				pushMeasuredSegment(unitText, w, w, w, KindText, segStart+unitStart, nil, nil)

				unitBuf.Reset()
				unitBuf.WriteString(grapheme)
				unitStart = graphemeByteStart
				remaining = rest
				graphemeOffset += len(grapheme)
			}

			if unitBuf.Len() > 0 {
				unitText := unitBuf.String()
				unitMetrics := e.getSegmentMetrics(unitText, font, cache)
				w := unitMetrics.width
				pushMeasuredSegment(unitText, w, w, w, KindText, segStart+unitStart, nil, nil)
			}
			preparedEndByAnalysisIndex[mi] = len(widths)
			continue
		}

		w := segMetrics.width
		var fitAdv, paintAdv float64
		if segKind == KindSpace || segKind == KindPreservedSpace || segKind == KindZeroWidthBreak {
			fitAdv = 0
		} else {
			fitAdv = w
		}
		if segKind == KindSpace || segKind == KindZeroWidthBreak {
			paintAdv = 0
		} else {
			paintAdv = w
		}

		if segWordLike && runeCount(segText) > 1 {
			gWidths := getSegmentGraphemeWidths(segText, segMetrics, font, cache, e)
			var gPrefixWidths []float64
			if e.profile.PreferPrefixWidthsForBreakableRuns {
				gPrefixWidths = getSegmentGraphemePrefixWidths(segText, segMetrics, font, cache, e)
			}
			pushMeasuredSegment(segText, w, fitAdv, paintAdv, segKind, segStart, gWidths, gPrefixWidths)
		} else {
			pushMeasuredSegment(segText, w, fitAdv, paintAdv, segKind, segStart, nil, nil)
		}
		preparedEndByAnalysisIndex[mi] = len(widths)
	}

	chunks := mapAnalysisChunksToPreparedChunks(analysis.chunks, preparedStartByAnalysisIndex, preparedEndByAnalysisIndex)

	var segLevels []int8
	if segStarts != nil {
		segLevels = computeSegmentLevels(analysis.normalized, segStarts)
	}

	p := &PreparedText{
		widths:                 widths,
		lineEndFitAdvances:     lineEndFitAdvances,
		lineEndPaintAdvances:   lineEndPaintAdvances,
		kinds:                  kinds,
		simpleLineWalkFastPath: simpleLineWalkFastPath,
		segLevels:              segLevels,
		breakableWidths:        breakableWidths,
		breakablePrefixWidths:  breakablePrefixWidths,
		discretionaryHyphenWidth: discretionaryHyphenWidth,
		tabStopAdvance:         tabStopAdvance,
		chunks:                 chunks,
	}
	if includeSegments {
		p.segments = segments
	}
	return p
}

func mapAnalysisChunksToPreparedChunks(
	chunks []analysisChunk,
	preparedStart, preparedEnd []int,
) []preparedLineChunk {
	var prepared []preparedLineChunk
	for _, c := range chunks {
		lookupStart := func(idx int) int {
			if idx < len(preparedStart) {
				return preparedStart[idx]
			}
			if len(preparedEnd) > 0 {
				return preparedEnd[len(preparedEnd)-1]
			}
			return 0
		}
		prepared = append(prepared, preparedLineChunk{
			startSegmentIndex:       lookupStart(c.startSegmentIndex),
			endSegmentIndex:         lookupStart(c.endSegmentIndex),
			consumedEndSegmentIndex: lookupStart(c.consumedEndSegmentIndex),
		})
	}
	return prepared
}

// --- grapheme helpers ---

func getSegmentGraphemes(segIdx int, segments []string, cache map[int][]string) []string {
	if gs, ok := cache[segIdx]; ok {
		return gs
	}
	var gs []string
	remaining := segments[segIdx]
	for len(remaining) > 0 {
		grapheme, rest, _, _ := uniseg.FirstGraphemeClusterInString(remaining, -1)
		gs = append(gs, grapheme)
		remaining = rest
	}
	cache[segIdx] = gs
	return gs
}

func getSegmentGraphemeWidths(seg string, metrics *segmentMetrics, font string, cache map[string]*segmentMetrics, e *Engine) []float64 {
	if metrics.graphemeWidthsDone {
		return metrics.graphemeWidths
	}
	var widths []float64
	remaining := seg
	for len(remaining) > 0 {
		grapheme, rest, _, _ := uniseg.FirstGraphemeClusterInString(remaining, -1)
		gm := e.getSegmentMetrics(grapheme, font, cache)
		widths = append(widths, gm.width)
		remaining = rest
	}
	if len(widths) > 1 {
		metrics.graphemeWidths = widths
	} else {
		metrics.graphemeWidths = nil
	}
	metrics.graphemeWidthsDone = true
	return metrics.graphemeWidths
}

func getSegmentGraphemePrefixWidths(seg string, metrics *segmentMetrics, font string, cache map[string]*segmentMetrics, e *Engine) []float64 {
	if metrics.graphemePrefixWidthsDone {
		return metrics.graphemePrefixWidths
	}
	var prefixWidths []float64
	remaining := seg
	var prefixBuf strings.Builder
	for len(remaining) > 0 {
		grapheme, rest, _, _ := uniseg.FirstGraphemeClusterInString(remaining, -1)
		prefixBuf.WriteString(grapheme)
		pm := e.getSegmentMetrics(prefixBuf.String(), font, cache)
		prefixWidths = append(prefixWidths, pm.width)
		remaining = rest
	}
	if len(prefixWidths) > 1 {
		metrics.graphemePrefixWidths = prefixWidths
	} else {
		metrics.graphemePrefixWidths = nil
	}
	metrics.graphemePrefixWidthsDone = true
	return metrics.graphemePrefixWidths
}

func lineHasDiscretionaryHyphen(kinds []SegmentBreakKind, startSeg, startGrapheme, endSeg int) bool {
	return endSeg > 0 &&
		kinds[endSeg-1] == KindSoftHyphen &&
		!(startSeg == endSeg && startGrapheme > 0)
}

func buildLineTextFromRange(
	segments []string, kinds []SegmentBreakKind,
	cache map[int][]string,
	startSeg, startGrapheme, endSeg, endGrapheme int,
) string {
	var b strings.Builder
	endsWithHyphen := lineHasDiscretionaryHyphen(kinds, startSeg, startGrapheme, endSeg)

	for i := startSeg; i < endSeg; i++ {
		if kinds[i] == KindSoftHyphen || kinds[i] == KindHardBreak {
			continue
		}
		if i == startSeg && startGrapheme > 0 {
			gs := getSegmentGraphemes(i, segments, cache)
			for _, g := range gs[startGrapheme:] {
				b.WriteString(g)
			}
		} else {
			b.WriteString(segments[i])
		}
	}

	if endGrapheme > 0 {
		if endsWithHyphen {
			b.WriteByte('-')
		}
		gs := getSegmentGraphemes(endSeg, segments, cache)
		sliceStart := 0
		if startSeg == endSeg {
			sliceStart = startGrapheme
		}
		for _, g := range gs[sliceStart:endGrapheme] {
			b.WriteString(g)
		}
	} else if endsWithHyphen {
		b.WriteByte('-')
	}

	return b.String()
}

func materializeLayoutLine(p *PreparedTextWithSegments, cache map[int][]string, line internalLayoutLine) LayoutLine {
	return LayoutLine{
		Text: buildLineTextFromRange(
			p.Segments, p.kinds, cache,
			line.startSegmentIndex, line.startGraphemeIndex,
			line.endSegmentIndex, line.endGraphemeIndex,
		),
		Width: line.width,
		Start: LayoutCursor{SegmentIndex: line.startSegmentIndex, GraphemeIndex: line.startGraphemeIndex},
		End:   LayoutCursor{SegmentIndex: line.endSegmentIndex, GraphemeIndex: line.endGraphemeIndex},
	}
}

func toLayoutLineRange(line internalLayoutLine) LayoutLineRange {
	return LayoutLineRange{
		Width: line.width,
		Start: LayoutCursor{SegmentIndex: line.startSegmentIndex, GraphemeIndex: line.startGraphemeIndex},
		End:   LayoutCursor{SegmentIndex: line.endSegmentIndex, GraphemeIndex: line.endGraphemeIndex},
	}
}

func firstRuneOf(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

func runeCount(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
