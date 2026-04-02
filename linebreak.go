package gopretext

import "math"

// canBreakAfter returns true if a line break is permitted after a segment of
// the given kind.
func canBreakAfter(kind SegmentBreakKind) bool {
	return kind == KindSpace ||
		kind == KindPreservedSpace ||
		kind == KindTab ||
		kind == KindZeroWidthBreak ||
		kind == KindSoftHyphen
}

// normalizeSimpleLineStartSegmentIndex skips leading spaces, zero-width
// breaks, and soft hyphens on the simple path.
func normalizeSimpleLineStartSegmentIndex(p *PreparedText, segmentIndex int) int {
	for segmentIndex < len(p.widths) {
		kind := p.kinds[segmentIndex]
		if kind != KindSpace && kind != KindZeroWidthBreak && kind != KindSoftHyphen {
			break
		}
		segmentIndex++
	}
	return segmentIndex
}

// getTabAdvance computes the width advance for a tab at the current line
// position.
func getTabAdvance(lineWidth, tabStopAdvance float64) float64 {
	if tabStopAdvance <= 0 {
		return 0
	}
	remainder := math.Mod(lineWidth, tabStopAdvance)
	if math.Abs(remainder) <= 1e-6 {
		return tabStopAdvance
	}
	return tabStopAdvance - remainder
}

// getBreakableAdvance returns the advance width for a single grapheme within
// a breakable segment, optionally using cumulative prefix widths.
func getBreakableAdvance(
	graphemeWidths []float64,
	graphemePrefixWidths []float64,
	graphemeIndex int,
	preferPrefixWidths bool,
) float64 {
	if !preferPrefixWidths || graphemePrefixWidths == nil {
		return graphemeWidths[graphemeIndex]
	}
	pw := graphemePrefixWidths[graphemeIndex]
	if graphemeIndex > 0 {
		pw -= graphemePrefixWidths[graphemeIndex-1]
	}
	return pw
}

// fitSoftHyphenBreak determines how many graphemes of a breakable segment fit
// on the current line when a preceding soft hyphen is the pending break point.
func fitSoftHyphenBreak(
	graphemeWidths []float64,
	initialWidth float64,
	maxWidth float64,
	lineFitEpsilon float64,
	discretionaryHyphenWidth float64,
	cumulativeWidths bool,
) (fitCount int, fittedWidth float64) {
	fittedWidth = initialWidth
	for fitCount < len(graphemeWidths) {
		var nextWidth float64
		if cumulativeWidths {
			nextWidth = initialWidth + graphemeWidths[fitCount]
		} else {
			nextWidth = fittedWidth + graphemeWidths[fitCount]
		}
		nextLineWidth := nextWidth
		if fitCount+1 < len(graphemeWidths) {
			nextLineWidth += discretionaryHyphenWidth
		}
		if nextLineWidth > maxWidth+lineFitEpsilon {
			break
		}
		fittedWidth = nextWidth
		fitCount++
	}
	return fitCount, fittedWidth
}

// findChunkIndexForStart binary-searches for the chunk containing the given
// segment index. Returns -1 if the index is past all chunks.
func findChunkIndexForStart(p *PreparedText, segmentIndex int) int {
	lo, hi := 0, len(p.chunks)
	for lo < hi {
		mid := (lo + hi) / 2
		if segmentIndex < p.chunks[mid].consumedEndSegmentIndex {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	if lo < len(p.chunks) {
		return lo
	}
	return -1
}

// normalizedLineStart pairs a cursor with its owning chunk index.
type normalizedLineStart struct {
	cursor     LayoutCursor
	chunkIndex int
}

// normalizeLineStartWithChunk advances a start cursor past leading
// whitespace/breaks within the appropriate chunk.
func normalizeLineStartWithChunk(p *PreparedText, start LayoutCursor) *normalizedLineStart {
	segmentIndex := start.SegmentIndex
	graphemeIndex := start.GraphemeIndex

	if segmentIndex >= len(p.widths) {
		return nil
	}

	chunkIndex := findChunkIndexForStart(p, segmentIndex)
	if chunkIndex < 0 {
		return nil
	}
	if graphemeIndex > 0 {
		return &normalizedLineStart{cursor: start, chunkIndex: chunkIndex}
	}

	chunk := p.chunks[chunkIndex]
	if chunk.startSegmentIndex == chunk.endSegmentIndex && segmentIndex == chunk.startSegmentIndex {
		return &normalizedLineStart{
			cursor:     LayoutCursor{SegmentIndex: segmentIndex, GraphemeIndex: 0},
			chunkIndex: chunkIndex,
		}
	}

	if segmentIndex < chunk.startSegmentIndex {
		segmentIndex = chunk.startSegmentIndex
	}
	for segmentIndex < chunk.endSegmentIndex {
		kind := p.kinds[segmentIndex]
		if kind != KindSpace && kind != KindZeroWidthBreak && kind != KindSoftHyphen {
			return &normalizedLineStart{
				cursor:     LayoutCursor{SegmentIndex: segmentIndex, GraphemeIndex: 0},
				chunkIndex: chunkIndex,
			}
		}
		segmentIndex++
	}

	if chunk.consumedEndSegmentIndex >= len(p.widths) {
		return nil
	}
	return &normalizedLineStart{
		cursor:     LayoutCursor{SegmentIndex: chunk.consumedEndSegmentIndex, GraphemeIndex: 0},
		chunkIndex: chunkIndex + 1,
	}
}

// normalizeLineStart advances a start cursor past leading whitespace and
// zero-width segments so that the next line begins at real content.
func normalizeLineStart(p *PreparedText, start LayoutCursor) *LayoutCursor {
	n := normalizeLineStartWithChunk(p, start)
	if n == nil {
		return nil
	}
	return &n.cursor
}

// countPreparedLines counts lines without materializing them.
func countPreparedLines(p *PreparedText, maxWidth float64, profile EngineProfile) int {
	if p.simpleLineWalkFastPath {
		return walkPreparedLinesSimple(p, maxWidth, profile, nil)
	}
	return walkPreparedLines(p, maxWidth, profile, nil)
}

// walkPreparedLines walks all lines, calling onLine for each if non-nil,
// and returns the total line count.
func walkPreparedLines(p *PreparedText, maxWidth float64, profile EngineProfile, onLine func(internalLayoutLine)) int {
	if p.simpleLineWalkFastPath {
		return walkPreparedLinesSimple(p, maxWidth, profile, onLine)
	}

	widths := p.widths
	lineEndFitAdvances := p.lineEndFitAdvances
	lineEndPaintAdvances := p.lineEndPaintAdvances
	kinds := p.kinds
	breakableWidths := p.breakableWidths
	breakablePrefixWidths := p.breakablePrefixWidths
	discretionaryHyphenWidth := p.discretionaryHyphenWidth
	tabStopAdvance := p.tabStopAdvance
	chunks := p.chunks

	if len(widths) == 0 || len(chunks) == 0 {
		return 0
	}

	lineFitEpsilon := profile.LineFitEpsilon

	var (
		lineCount              int
		lineW                  float64
		hasContent             bool
		lineStartSegmentIndex  int
		lineStartGraphemeIndex int
		lineEndSegmentIndex    int
		lineEndGraphemeIndex   int
		pendingBreakSegIndex   int = -1
		pendingBreakFitWidth   float64
		pendingBreakPaintWidth float64
		pendingBreakKind       SegmentBreakKind
	)

	clearPendingBreak := func() {
		pendingBreakSegIndex = -1
		pendingBreakFitWidth = 0
		pendingBreakPaintWidth = 0
		pendingBreakKind = ""
	}

	emitCurrentLine := func(endSeg, endGr int, width float64) {
		lineCount++
		if onLine != nil {
			onLine(internalLayoutLine{
				startSegmentIndex:  lineStartSegmentIndex,
				startGraphemeIndex: lineStartGraphemeIndex,
				endSegmentIndex:    endSeg,
				endGraphemeIndex:   endGr,
				width:              width,
			})
		}
		lineW = 0
		hasContent = false
		clearPendingBreak()
	}

	emitCurrentLineDefaults := func() {
		emitCurrentLine(lineEndSegmentIndex, lineEndGraphemeIndex, lineW)
	}

	startLineAtSegment := func(segIdx int, width float64) {
		hasContent = true
		lineStartSegmentIndex = segIdx
		lineStartGraphemeIndex = 0
		lineEndSegmentIndex = segIdx + 1
		lineEndGraphemeIndex = 0
		lineW = width
	}

	startLineAtGrapheme := func(segIdx, grIdx int, width float64) {
		hasContent = true
		lineStartSegmentIndex = segIdx
		lineStartGraphemeIndex = grIdx
		lineEndSegmentIndex = segIdx
		lineEndGraphemeIndex = grIdx + 1
		lineW = width
	}

	appendWholeSegment := func(segIdx int, width float64) {
		if !hasContent {
			startLineAtSegment(segIdx, width)
			return
		}
		lineW += width
		lineEndSegmentIndex = segIdx + 1
		lineEndGraphemeIndex = 0
	}

	updatePendingBreakForWholeSegment := func(segIdx int, segWidth float64) {
		if !canBreakAfter(kinds[segIdx]) {
			return
		}
		var fitAdvance, paintAdvance float64
		if kinds[segIdx] == KindTab {
			fitAdvance = 0
			paintAdvance = segWidth
		} else {
			fitAdvance = lineEndFitAdvances[segIdx]
			paintAdvance = lineEndPaintAdvances[segIdx]
		}
		pendingBreakSegIndex = segIdx + 1
		pendingBreakFitWidth = lineW - segWidth + fitAdvance
		pendingBreakPaintWidth = lineW - segWidth + paintAdvance
		pendingBreakKind = kinds[segIdx]
	}

	var appendBreakableSegmentFrom func(segIdx, startGr int)
	appendBreakableSegmentFrom = func(segIdx, startGr int) {
		gWidths := breakableWidths[segIdx]
		var gPrefixWidths []float64
		if segIdx < len(breakablePrefixWidths) {
			gPrefixWidths = breakablePrefixWidths[segIdx]
		}
		for g := startGr; g < len(gWidths); g++ {
			gw := getBreakableAdvance(gWidths, gPrefixWidths, g, profile.PreferPrefixWidthsForBreakableRuns)
			if !hasContent {
				startLineAtGrapheme(segIdx, g, gw)
				continue
			}
			if lineW+gw > maxWidth+lineFitEpsilon {
				emitCurrentLineDefaults()
				startLineAtGrapheme(segIdx, g, gw)
			} else {
				lineW += gw
				lineEndSegmentIndex = segIdx
				lineEndGraphemeIndex = g + 1
			}
		}
		if hasContent && lineEndSegmentIndex == segIdx && lineEndGraphemeIndex == len(gWidths) {
			lineEndSegmentIndex = segIdx + 1
			lineEndGraphemeIndex = 0
		}
	}

	appendBreakableSegment := func(segIdx int) {
		appendBreakableSegmentFrom(segIdx, 0)
	}

	continueSoftHyphenBreakableSegment := func(segIdx int) bool {
		if pendingBreakKind != KindSoftHyphen {
			return false
		}
		gWidths := breakableWidths[segIdx]
		if gWidths == nil {
			return false
		}
		fitWidths := gWidths
		if profile.PreferPrefixWidthsForBreakableRuns {
			pw := breakablePrefixWidths[segIdx]
			if pw != nil {
				fitWidths = pw
			}
		}
		usesPrefixWidths := len(fitWidths) > 0 && len(gWidths) > 0 && &fitWidths[0] != &gWidths[0]
		fitCount, fittedWidth := fitSoftHyphenBreak(
			fitWidths, lineW, maxWidth, lineFitEpsilon,
			discretionaryHyphenWidth, usesPrefixWidths,
		)
		if fitCount == 0 {
			return false
		}
		lineW = fittedWidth
		lineEndSegmentIndex = segIdx
		lineEndGraphemeIndex = fitCount
		clearPendingBreak()
		if fitCount == len(gWidths) {
			lineEndSegmentIndex = segIdx + 1
			lineEndGraphemeIndex = 0
			return true
		}
		emitCurrentLine(segIdx, fitCount, fittedWidth+discretionaryHyphenWidth)
		appendBreakableSegmentFrom(segIdx, fitCount)
		return true
	}

	emitEmptyChunk := func(chunk preparedLineChunk) {
		lineCount++
		if onLine != nil {
			onLine(internalLayoutLine{
				startSegmentIndex:  chunk.startSegmentIndex,
				startGraphemeIndex: 0,
				endSegmentIndex:    chunk.consumedEndSegmentIndex,
				endGraphemeIndex:   0,
				width:              0,
			})
		}
		clearPendingBreak()
	}

	for chunkIndex := 0; chunkIndex < len(chunks); chunkIndex++ {
		chunk := chunks[chunkIndex]
		if chunk.startSegmentIndex == chunk.endSegmentIndex {
			emitEmptyChunk(chunk)
			continue
		}

		hasContent = false
		lineW = 0
		lineStartSegmentIndex = chunk.startSegmentIndex
		lineStartGraphemeIndex = 0
		lineEndSegmentIndex = chunk.startSegmentIndex
		lineEndGraphemeIndex = 0
		clearPendingBreak()

		i := chunk.startSegmentIndex
		for i < chunk.endSegmentIndex {
			kind := kinds[i]
			var w float64
			if kind == KindTab {
				w = getTabAdvance(lineW, tabStopAdvance)
			} else {
				w = widths[i]
			}

			if kind == KindSoftHyphen {
				if hasContent {
					lineEndSegmentIndex = i + 1
					lineEndGraphemeIndex = 0
					pendingBreakSegIndex = i + 1
					pendingBreakFitWidth = lineW + discretionaryHyphenWidth
					pendingBreakPaintWidth = lineW + discretionaryHyphenWidth
					pendingBreakKind = kind
				}
				i++
				continue
			}

			if !hasContent {
				if w > maxWidth && breakableWidths[i] != nil {
					appendBreakableSegment(i)
				} else {
					startLineAtSegment(i, w)
				}
				updatePendingBreakForWholeSegment(i, w)
				i++
				continue
			}

			newW := lineW + w
			if newW > maxWidth+lineFitEpsilon {
				var currentBreakFitWidth, currentBreakPaintWidth float64
				if kind == KindTab {
					currentBreakFitWidth = lineW
					currentBreakPaintWidth = lineW + w
				} else {
					currentBreakFitWidth = lineW + lineEndFitAdvances[i]
					currentBreakPaintWidth = lineW + lineEndPaintAdvances[i]
				}

				if pendingBreakKind == KindSoftHyphen &&
					profile.PreferEarlySoftHyphenBreak &&
					pendingBreakFitWidth <= maxWidth+lineFitEpsilon {
					emitCurrentLine(pendingBreakSegIndex, 0, pendingBreakPaintWidth)
					continue
				}

				if pendingBreakKind == KindSoftHyphen && continueSoftHyphenBreakableSegment(i) {
					i++
					continue
				}

				if canBreakAfter(kind) && currentBreakFitWidth <= maxWidth+lineFitEpsilon {
					appendWholeSegment(i, w)
					emitCurrentLine(i+1, 0, currentBreakPaintWidth)
					i++
					continue
				}

				if pendingBreakSegIndex >= 0 && pendingBreakFitWidth <= maxWidth+lineFitEpsilon {
					if lineEndSegmentIndex > pendingBreakSegIndex ||
						(lineEndSegmentIndex == pendingBreakSegIndex && lineEndGraphemeIndex > 0) {
						emitCurrentLineDefaults()
						continue
					}
					nextSegIdx := pendingBreakSegIndex
					emitCurrentLine(nextSegIdx, 0, pendingBreakPaintWidth)
					i = nextSegIdx
					continue
				}

				if w > maxWidth && breakableWidths[i] != nil {
					emitCurrentLineDefaults()
					appendBreakableSegment(i)
					i++
					continue
				}

				emitCurrentLineDefaults()
				continue
			}

			appendWholeSegment(i, w)
			updatePendingBreakForWholeSegment(i, w)
			i++
		}

		if hasContent {
			finalPaintWidth := lineW
			if pendingBreakSegIndex == chunk.consumedEndSegmentIndex {
				finalPaintWidth = pendingBreakPaintWidth
			}
			emitCurrentLine(chunk.consumedEndSegmentIndex, 0, finalPaintWidth)
		}
	}

	return lineCount
}

// walkPreparedLinesSimple is the fast path for text that contains only text,
// space, and zero-width-break segments.
func walkPreparedLinesSimple(p *PreparedText, maxWidth float64, profile EngineProfile, onLine func(internalLayoutLine)) int {
	widths := p.widths
	kinds := p.kinds
	breakableWidths := p.breakableWidths
	breakablePrefixWidths := p.breakablePrefixWidths

	if len(widths) == 0 {
		return 0
	}

	lineFitEpsilon := profile.LineFitEpsilon

	var (
		lineCount              int
		lineW                  float64
		hasContent             bool
		lineStartSegmentIndex  int
		lineStartGraphemeIndex int
		lineEndSegmentIndex    int
		lineEndGraphemeIndex   int
		pendingBreakSegIndex   int = -1
		pendingBreakPaintWidth float64
	)

	clearPendingBreak := func() {
		pendingBreakSegIndex = -1
		pendingBreakPaintWidth = 0
	}

	emitCurrentLine := func(endSeg, endGr int, width float64) {
		lineCount++
		if onLine != nil {
			onLine(internalLayoutLine{
				startSegmentIndex:  lineStartSegmentIndex,
				startGraphemeIndex: lineStartGraphemeIndex,
				endSegmentIndex:    endSeg,
				endGraphemeIndex:   endGr,
				width:              width,
			})
		}
		lineW = 0
		hasContent = false
		clearPendingBreak()
	}

	emitCurrentLineDefaults := func() {
		emitCurrentLine(lineEndSegmentIndex, lineEndGraphemeIndex, lineW)
	}

	startLineAtSegment := func(segIdx int, width float64) {
		hasContent = true
		lineStartSegmentIndex = segIdx
		lineStartGraphemeIndex = 0
		lineEndSegmentIndex = segIdx + 1
		lineEndGraphemeIndex = 0
		lineW = width
	}

	startLineAtGrapheme := func(segIdx, grIdx int, width float64) {
		hasContent = true
		lineStartSegmentIndex = segIdx
		lineStartGraphemeIndex = grIdx
		lineEndSegmentIndex = segIdx
		lineEndGraphemeIndex = grIdx + 1
		lineW = width
	}

	appendWholeSegment := func(segIdx int, width float64) {
		if !hasContent {
			startLineAtSegment(segIdx, width)
			return
		}
		lineW += width
		lineEndSegmentIndex = segIdx + 1
		lineEndGraphemeIndex = 0
	}

	updatePendingBreak := func(segIdx int, segWidth float64) {
		if !canBreakAfter(kinds[segIdx]) {
			return
		}
		pendingBreakSegIndex = segIdx + 1
		pendingBreakPaintWidth = lineW - segWidth
	}

	appendBreakableSegmentFrom := func(segIdx, startGr int) {
		gWidths := breakableWidths[segIdx]
		var gPrefixWidths []float64
		if segIdx < len(breakablePrefixWidths) {
			gPrefixWidths = breakablePrefixWidths[segIdx]
		}
		for g := startGr; g < len(gWidths); g++ {
			gw := getBreakableAdvance(gWidths, gPrefixWidths, g, profile.PreferPrefixWidthsForBreakableRuns)
			if !hasContent {
				startLineAtGrapheme(segIdx, g, gw)
				continue
			}
			if lineW+gw > maxWidth+lineFitEpsilon {
				emitCurrentLineDefaults()
				startLineAtGrapheme(segIdx, g, gw)
			} else {
				lineW += gw
				lineEndSegmentIndex = segIdx
				lineEndGraphemeIndex = g + 1
			}
		}
		if hasContent && lineEndSegmentIndex == segIdx && lineEndGraphemeIndex == len(gWidths) {
			lineEndSegmentIndex = segIdx + 1
			lineEndGraphemeIndex = 0
		}
	}

	appendBreakableSegment := func(segIdx int) {
		appendBreakableSegmentFrom(segIdx, 0)
	}

	i := 0
	for i < len(widths) {
		if !hasContent {
			i = normalizeSimpleLineStartSegmentIndex(p, i)
			if i >= len(widths) {
				break
			}
		}

		w := widths[i]
		kind := kinds[i]

		if !hasContent {
			if w > maxWidth && breakableWidths[i] != nil {
				appendBreakableSegment(i)
			} else {
				startLineAtSegment(i, w)
			}
			updatePendingBreak(i, w)
			i++
			continue
		}

		newW := lineW + w
		if newW > maxWidth+lineFitEpsilon {
			if canBreakAfter(kind) {
				appendWholeSegment(i, w)
				emitCurrentLine(i+1, 0, lineW-w)
				i++
				continue
			}

			if pendingBreakSegIndex >= 0 {
				if lineEndSegmentIndex > pendingBreakSegIndex ||
					(lineEndSegmentIndex == pendingBreakSegIndex && lineEndGraphemeIndex > 0) {
					emitCurrentLineDefaults()
					continue
				}
				emitCurrentLine(pendingBreakSegIndex, 0, pendingBreakPaintWidth)
				continue
			}

			if w > maxWidth && breakableWidths[i] != nil {
				emitCurrentLineDefaults()
				appendBreakableSegment(i)
				i++
				continue
			}

			emitCurrentLineDefaults()
			continue
		}

		appendWholeSegment(i, w)
		updatePendingBreak(i, w)
		i++
	}

	if hasContent {
		emitCurrentLineDefaults()
	}
	return lineCount
}

// layoutNextLineRange computes the next line starting at the given cursor.
// Returns nil when the text is exhausted.
func layoutNextLineRange(p *PreparedText, start LayoutCursor, maxWidth float64, profile EngineProfile) *internalLayoutLine {
	normalized := normalizeLineStartWithChunk(p, start)
	if normalized == nil {
		return nil
	}

	if p.simpleLineWalkFastPath {
		return layoutNextLineRangeSimple(p, normalized.cursor, maxWidth, profile)
	}

	chunk := p.chunks[normalized.chunkIndex]
	if chunk.startSegmentIndex == chunk.endSegmentIndex {
		return &internalLayoutLine{
			startSegmentIndex:  chunk.startSegmentIndex,
			startGraphemeIndex: 0,
			endSegmentIndex:    chunk.consumedEndSegmentIndex,
			endGraphemeIndex:   0,
			width:              0,
		}
	}

	widths := p.widths
	lineEndFitAdvances := p.lineEndFitAdvances
	lineEndPaintAdvances := p.lineEndPaintAdvances
	kinds := p.kinds
	breakableWidths := p.breakableWidths
	breakablePrefixWidths := p.breakablePrefixWidths
	discretionaryHyphenWidth := p.discretionaryHyphenWidth
	tabStopAdvance := p.tabStopAdvance
	lineFitEpsilon := profile.LineFitEpsilon

	var (
		lineW                  float64
		hasContent             bool
		lineEndSegmentIndex    int
		lineEndGraphemeIndex   int
		pendingBreakSegIndex   int = -1
		pendingBreakFitWidth   float64
		pendingBreakPaintWidth float64
		pendingBreakKind       SegmentBreakKind
	)

	lineStartSegmentIndex := normalized.cursor.SegmentIndex
	lineStartGraphemeIndex := normalized.cursor.GraphemeIndex
	lineEndSegmentIndex = lineStartSegmentIndex
	lineEndGraphemeIndex = lineStartGraphemeIndex

	clearPendingBreak := func() {
		pendingBreakSegIndex = -1
		pendingBreakFitWidth = 0
		pendingBreakPaintWidth = 0
		pendingBreakKind = ""
	}

	finishLine := func(endSeg, endGr int, width float64) *internalLayoutLine {
		if !hasContent {
			return nil
		}
		return &internalLayoutLine{
			startSegmentIndex:  lineStartSegmentIndex,
			startGraphemeIndex: lineStartGraphemeIndex,
			endSegmentIndex:    endSeg,
			endGraphemeIndex:   endGr,
			width:              width,
		}
	}

	finishLineDefaults := func() *internalLayoutLine {
		return finishLine(lineEndSegmentIndex, lineEndGraphemeIndex, lineW)
	}

	startLineAtSegment := func(segIdx int, width float64) {
		hasContent = true
		lineEndSegmentIndex = segIdx + 1
		lineEndGraphemeIndex = 0
		lineW = width
	}

	startLineAtGrapheme := func(segIdx, grIdx int, width float64) {
		hasContent = true
		lineEndSegmentIndex = segIdx
		lineEndGraphemeIndex = grIdx + 1
		lineW = width
	}

	appendWholeSegment := func(segIdx int, width float64) {
		if !hasContent {
			startLineAtSegment(segIdx, width)
			return
		}
		lineW += width
		lineEndSegmentIndex = segIdx + 1
		lineEndGraphemeIndex = 0
	}

	updatePendingBreakForWholeSegment := func(segIdx int, segWidth float64) {
		if !canBreakAfter(kinds[segIdx]) {
			return
		}
		var fitAdvance, paintAdvance float64
		if kinds[segIdx] == KindTab {
			fitAdvance = 0
			paintAdvance = segWidth
		} else {
			fitAdvance = lineEndFitAdvances[segIdx]
			paintAdvance = lineEndPaintAdvances[segIdx]
		}
		pendingBreakSegIndex = segIdx + 1
		pendingBreakFitWidth = lineW - segWidth + fitAdvance
		pendingBreakPaintWidth = lineW - segWidth + paintAdvance
		pendingBreakKind = kinds[segIdx]
	}

	appendBreakableSegmentFrom := func(segIdx, startGr int) *internalLayoutLine {
		gWidths := breakableWidths[segIdx]
		var gPrefixWidths []float64
		if segIdx < len(breakablePrefixWidths) {
			gPrefixWidths = breakablePrefixWidths[segIdx]
		}
		for g := startGr; g < len(gWidths); g++ {
			gw := getBreakableAdvance(gWidths, gPrefixWidths, g, profile.PreferPrefixWidthsForBreakableRuns)
			if !hasContent {
				startLineAtGrapheme(segIdx, g, gw)
				continue
			}
			if lineW+gw > maxWidth+lineFitEpsilon {
				return finishLineDefaults()
			}
			lineW += gw
			lineEndSegmentIndex = segIdx
			lineEndGraphemeIndex = g + 1
		}
		if hasContent && lineEndSegmentIndex == segIdx && lineEndGraphemeIndex == len(gWidths) {
			lineEndSegmentIndex = segIdx + 1
			lineEndGraphemeIndex = 0
		}
		return nil
	}

	maybeFinishAtSoftHyphen := func(segIdx int) *internalLayoutLine {
		if pendingBreakKind != KindSoftHyphen || pendingBreakSegIndex < 0 {
			return nil
		}

		gWidths := breakableWidths[segIdx]
		if gWidths != nil {
			fitWidths := gWidths
			if profile.PreferPrefixWidthsForBreakableRuns {
				pw := breakablePrefixWidths[segIdx]
				if pw != nil {
					fitWidths = pw
				}
			}
			usesPrefixWidths := len(fitWidths) > 0 && len(gWidths) > 0 && &fitWidths[0] != &gWidths[0]
			fitCount, fittedWidth := fitSoftHyphenBreak(
				fitWidths, lineW, maxWidth, lineFitEpsilon,
				discretionaryHyphenWidth, usesPrefixWidths,
			)
			if fitCount == len(gWidths) {
				lineW = fittedWidth
				lineEndSegmentIndex = segIdx + 1
				lineEndGraphemeIndex = 0
				clearPendingBreak()
				return nil
			}
			if fitCount > 0 {
				return finishLine(segIdx, fitCount, fittedWidth+discretionaryHyphenWidth)
			}
		}

		if pendingBreakFitWidth <= maxWidth+lineFitEpsilon {
			return finishLine(pendingBreakSegIndex, 0, pendingBreakPaintWidth)
		}
		return nil
	}

	for i := normalized.cursor.SegmentIndex; i < chunk.endSegmentIndex; i++ {
		kind := kinds[i]
		startGr := 0
		if i == normalized.cursor.SegmentIndex {
			startGr = normalized.cursor.GraphemeIndex
		}
		var w float64
		if kind == KindTab {
			w = getTabAdvance(lineW, tabStopAdvance)
		} else {
			w = widths[i]
		}

		if kind == KindSoftHyphen && startGr == 0 {
			if hasContent {
				lineEndSegmentIndex = i + 1
				lineEndGraphemeIndex = 0
				pendingBreakSegIndex = i + 1
				pendingBreakFitWidth = lineW + discretionaryHyphenWidth
				pendingBreakPaintWidth = lineW + discretionaryHyphenWidth
				pendingBreakKind = kind
			}
			continue
		}

		if !hasContent {
			if startGr > 0 {
				if line := appendBreakableSegmentFrom(i, startGr); line != nil {
					return line
				}
			} else if w > maxWidth && breakableWidths[i] != nil {
				if line := appendBreakableSegmentFrom(i, 0); line != nil {
					return line
				}
			} else {
				startLineAtSegment(i, w)
			}
			updatePendingBreakForWholeSegment(i, w)
			continue
		}

		newW := lineW + w
		if newW > maxWidth+lineFitEpsilon {
			var currentBreakFitWidth, currentBreakPaintWidth float64
			if kind == KindTab {
				currentBreakFitWidth = lineW
				currentBreakPaintWidth = lineW + w
			} else {
				currentBreakFitWidth = lineW + lineEndFitAdvances[i]
				currentBreakPaintWidth = lineW + lineEndPaintAdvances[i]
			}

			if pendingBreakKind == KindSoftHyphen &&
				profile.PreferEarlySoftHyphenBreak &&
				pendingBreakFitWidth <= maxWidth+lineFitEpsilon {
				return finishLine(pendingBreakSegIndex, 0, pendingBreakPaintWidth)
			}

			if softLine := maybeFinishAtSoftHyphen(i); softLine != nil {
				return softLine
			}

			if canBreakAfter(kind) && currentBreakFitWidth <= maxWidth+lineFitEpsilon {
				appendWholeSegment(i, w)
				return finishLine(i+1, 0, currentBreakPaintWidth)
			}

			if pendingBreakSegIndex >= 0 && pendingBreakFitWidth <= maxWidth+lineFitEpsilon {
				if lineEndSegmentIndex > pendingBreakSegIndex ||
					(lineEndSegmentIndex == pendingBreakSegIndex && lineEndGraphemeIndex > 0) {
					return finishLineDefaults()
				}
				return finishLine(pendingBreakSegIndex, 0, pendingBreakPaintWidth)
			}

			if w > maxWidth && breakableWidths[i] != nil {
				currentLine := finishLineDefaults()
				if currentLine != nil {
					return currentLine
				}
				if line := appendBreakableSegmentFrom(i, 0); line != nil {
					return line
				}
			}

			return finishLineDefaults()
		}

		appendWholeSegment(i, w)
		updatePendingBreakForWholeSegment(i, w)
	}

	if pendingBreakSegIndex == chunk.consumedEndSegmentIndex && lineEndGraphemeIndex == 0 {
		return finishLine(chunk.consumedEndSegmentIndex, 0, pendingBreakPaintWidth)
	}

	return finishLine(chunk.consumedEndSegmentIndex, 0, lineW)
}

// layoutNextLineRangeSimple is the simple-path single-line stepper.
func layoutNextLineRangeSimple(p *PreparedText, normalizedStart LayoutCursor, maxWidth float64, profile EngineProfile) *internalLayoutLine {
	widths := p.widths
	kinds := p.kinds
	breakableWidths := p.breakableWidths
	breakablePrefixWidths := p.breakablePrefixWidths
	lineFitEpsilon := profile.LineFitEpsilon

	var (
		lineW                float64
		hasContent           bool
		lineEndSegmentIndex  int
		lineEndGraphemeIndex int
		pendingBreakSegIndex int = -1
		pendingBreakPaintW   float64
	)

	lineStartSegmentIndex := normalizedStart.SegmentIndex
	lineStartGraphemeIndex := normalizedStart.GraphemeIndex
	lineEndSegmentIndex = lineStartSegmentIndex
	lineEndGraphemeIndex = lineStartGraphemeIndex

	finishLine := func(endSeg, endGr int, width float64) *internalLayoutLine {
		if !hasContent {
			return nil
		}
		return &internalLayoutLine{
			startSegmentIndex:  lineStartSegmentIndex,
			startGraphemeIndex: lineStartGraphemeIndex,
			endSegmentIndex:    endSeg,
			endGraphemeIndex:   endGr,
			width:              width,
		}
	}

	finishLineDefaults := func() *internalLayoutLine {
		return finishLine(lineEndSegmentIndex, lineEndGraphemeIndex, lineW)
	}

	startLineAtSegment := func(segIdx int, width float64) {
		hasContent = true
		lineEndSegmentIndex = segIdx + 1
		lineEndGraphemeIndex = 0
		lineW = width
	}

	startLineAtGrapheme := func(segIdx, grIdx int, width float64) {
		hasContent = true
		lineEndSegmentIndex = segIdx
		lineEndGraphemeIndex = grIdx + 1
		lineW = width
	}

	appendWholeSegment := func(segIdx int, width float64) {
		if !hasContent {
			startLineAtSegment(segIdx, width)
			return
		}
		lineW += width
		lineEndSegmentIndex = segIdx + 1
		lineEndGraphemeIndex = 0
	}

	updatePendingBreak := func(segIdx int, segWidth float64) {
		if !canBreakAfter(kinds[segIdx]) {
			return
		}
		pendingBreakSegIndex = segIdx + 1
		pendingBreakPaintW = lineW - segWidth
	}

	appendBreakableSegmentFrom := func(segIdx, startGr int) *internalLayoutLine {
		gWidths := breakableWidths[segIdx]
		var gPrefixWidths []float64
		if segIdx < len(breakablePrefixWidths) {
			gPrefixWidths = breakablePrefixWidths[segIdx]
		}
		for g := startGr; g < len(gWidths); g++ {
			gw := getBreakableAdvance(gWidths, gPrefixWidths, g, profile.PreferPrefixWidthsForBreakableRuns)
			if !hasContent {
				startLineAtGrapheme(segIdx, g, gw)
				continue
			}
			if lineW+gw > maxWidth+lineFitEpsilon {
				return finishLineDefaults()
			}
			lineW += gw
			lineEndSegmentIndex = segIdx
			lineEndGraphemeIndex = g + 1
		}
		if hasContent && lineEndSegmentIndex == segIdx && lineEndGraphemeIndex == len(gWidths) {
			lineEndSegmentIndex = segIdx + 1
			lineEndGraphemeIndex = 0
		}
		return nil
	}

	for i := normalizedStart.SegmentIndex; i < len(widths); i++ {
		w := widths[i]
		kind := kinds[i]
		startGr := 0
		if i == normalizedStart.SegmentIndex {
			startGr = normalizedStart.GraphemeIndex
		}

		if !hasContent {
			if startGr > 0 {
				if line := appendBreakableSegmentFrom(i, startGr); line != nil {
					return line
				}
			} else if w > maxWidth && breakableWidths[i] != nil {
				if line := appendBreakableSegmentFrom(i, 0); line != nil {
					return line
				}
			} else {
				startLineAtSegment(i, w)
			}
			updatePendingBreak(i, w)
			continue
		}

		newW := lineW + w
		if newW > maxWidth+lineFitEpsilon {
			if canBreakAfter(kind) {
				appendWholeSegment(i, w)
				return finishLine(i+1, 0, lineW-w)
			}

			if pendingBreakSegIndex >= 0 {
				if lineEndSegmentIndex > pendingBreakSegIndex ||
					(lineEndSegmentIndex == pendingBreakSegIndex && lineEndGraphemeIndex > 0) {
					return finishLineDefaults()
				}
				return finishLine(pendingBreakSegIndex, 0, pendingBreakPaintW)
			}

			if w > maxWidth && breakableWidths[i] != nil {
				currentLine := finishLineDefaults()
				if currentLine != nil {
					return currentLine
				}
				if line := appendBreakableSegmentFrom(i, 0); line != nil {
					return line
				}
			}

			return finishLineDefaults()
		}

		appendWholeSegment(i, w)
		updatePendingBreak(i, w)
	}

	return finishLineDefaults()
}
