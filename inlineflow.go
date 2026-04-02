package gopretext

import (
	"math"
	"regexp"
)

// InlineFlowItem describes a single inline item (text and styling) for the
// experimental mixed inline-flow API. Each item represents a run of text with
// its own font and optional extra width (e.g. padding or border chrome).
// This API is experimental and may change in future releases.
type InlineFlowItem struct {
	Text       string  // Raw text, including any leading/trailing collapsible spaces
	Font       string  // CSS font shorthand
	Break      string  // "normal" (default) or "never" (atomic pill/chip)
	ExtraWidth float64 // Caller-owned horizontal chrome (padding + border)
}

// PreparedInlineFlow is an opaque handle produced by [Engine.PrepareInlineFlow].
// It holds pre-measured item data ready for line-by-line layout.
type PreparedInlineFlow struct {
	items []preparedInlineFlowItem
}

// InlineFlowCursor is a resumable position within a prepared inline flow,
// tracking the current item, segment, and grapheme offsets.
type InlineFlowCursor struct {
	ItemIndex     int
	SegmentIndex  int
	GraphemeIndex int
}

// InlineFlowFragment is a laid-out text slice from one item on a single line.
// It carries the fragment's text, its occupied width including any extra chrome,
// and cursor positions for mapping back into the prepared item.
type InlineFlowFragment struct {
	ItemIndex     int          // Index into the original InlineFlowItem array
	Text          string       // Text slice for this fragment
	GapBefore     float64      // Collapsed inter-item gap paid before this fragment
	OccupiedWidth float64      // Text width plus the item's ExtraWidth
	Start         LayoutCursor // Start cursor within the item's prepared text
	End           LayoutCursor // End cursor within the item's prepared text
}

// InlineFlowLine is a single laid-out line produced by [Engine.LayoutNextInlineFlowLine].
// It contains the fragments placed on this line, the total line width, and an
// end cursor for resuming layout on the next line.
type InlineFlowLine struct {
	Fragments []InlineFlowFragment
	Width     float64
	End       InlineFlowCursor
}

type preparedInlineFlowItem struct {
	breakMode       string // "normal" or "never"
	end             LayoutCursor
	extraWidth      float64
	gapBefore       float64
	naturalText     string
	naturalWidth    float64
	prepared        *PreparedTextWithSegments
	sourceItemIndex int
}

var (
	collapsibleBoundaryRe        = regexp.MustCompile(`[ \t\n\f\r]+`)
	leadingCollapsibleBoundaryRe = regexp.MustCompile(`^[ \t\n\f\r]+`)
	trailingCollapsibleBoundaryRe = regexp.MustCompile(`[ \t\n\f\r]+$`)
)

var emptyLayoutCursor = LayoutCursor{SegmentIndex: 0, GraphemeIndex: 0}

func isLineStartCursor(c LayoutCursor) bool {
	return c.SegmentIndex == 0 && c.GraphemeIndex == 0
}

func cursorsMatchIF(a, b LayoutCursor) bool {
	return a.SegmentIndex == b.SegmentIndex && a.GraphemeIndex == b.GraphemeIndex
}

func compareCursorsIF(a, b LayoutCursor) int {
	if a.SegmentIndex != b.SegmentIndex {
		return a.SegmentIndex - b.SegmentIndex
	}
	return a.GraphemeIndex - b.GraphemeIndex
}

func endsInsideFirstSegment(c LayoutCursor) bool {
	return c.SegmentIndex == 0 && c.GraphemeIndex > 0
}

func (e *Engine) getCollapsedSpaceWidth(font string, cache map[string]float64) float64 {
	if w, ok := cache[font]; ok {
		return w
	}
	joinedP := e.PrepareWithSegments("A A", font)
	compactP := e.PrepareWithSegments("AA", font)
	joinedW := e.MeasureNaturalWidth(joinedP)
	compactW := e.MeasureNaturalWidth(compactP)
	w := math.Max(0, joinedW-compactW)
	cache[font] = w
	return w
}

// PrepareInlineFlow compiles a sequence of [InlineFlowItem] values into a
// [PreparedInlineFlow] handle. It collapses inter-item whitespace, measures
// each trimmed item, and records gap widths for subsequent line layout.
func (e *Engine) PrepareInlineFlow(items []InlineFlowItem) *PreparedInlineFlow {
	var preparedItems []preparedInlineFlowItem
	collapsedSpaceWidthCache := make(map[string]float64)
	pendingGapWidth := 0.0

	for index, item := range items {
		hasLeading := leadingCollapsibleBoundaryRe.MatchString(item.Text)
		hasTrailing := trailingCollapsibleBoundaryRe.MatchString(item.Text)
		trimmed := leadingCollapsibleBoundaryRe.ReplaceAllString(item.Text, "")
		trimmed = trailingCollapsibleBoundaryRe.ReplaceAllString(trimmed, "")

		if len(trimmed) == 0 {
			if collapsibleBoundaryRe.MatchString(item.Text) && pendingGapWidth == 0 {
				pendingGapWidth = e.getCollapsedSpaceWidth(item.Font, collapsedSpaceWidthCache)
			}
			continue
		}

		gapBefore := 0.0
		if pendingGapWidth > 0 {
			gapBefore = pendingGapWidth
		} else if hasLeading {
			gapBefore = e.getCollapsedSpaceWidth(item.Font, collapsedSpaceWidthCache)
		}

		prepared := e.PrepareWithSegments(trimmed, item.Font)
		wholeLine := e.LayoutNextLine(prepared, emptyLayoutCursor, math.MaxFloat64)
		if wholeLine == nil {
			if hasTrailing {
				pendingGapWidth = e.getCollapsedSpaceWidth(item.Font, collapsedSpaceWidthCache)
			} else {
				pendingGapWidth = 0
			}
			continue
		}

		breakMode := item.Break
		if breakMode == "" {
			breakMode = "normal"
		}

		preparedItems = append(preparedItems, preparedInlineFlowItem{
			breakMode:       breakMode,
			end:             wholeLine.End,
			extraWidth:      item.ExtraWidth,
			gapBefore:       gapBefore,
			naturalText:     wholeLine.Text,
			naturalWidth:    wholeLine.Width,
			prepared:        prepared,
			sourceItemIndex: index,
		})

		if hasTrailing {
			pendingGapWidth = e.getCollapsedSpaceWidth(item.Font, collapsedSpaceWidthCache)
		} else {
			pendingGapWidth = 0
		}
	}

	return &PreparedInlineFlow{items: preparedItems}
}

// LayoutNextInlineFlowLine lays out the next line of inline flow fragments
// within maxWidth, starting from the given cursor position. It returns nil
// when all items have been consumed.
func (e *Engine) LayoutNextInlineFlowLine(prepared *PreparedInlineFlow, maxWidth float64, start *InlineFlowCursor) *InlineFlowLine {
	if start == nil {
		start = &InlineFlowCursor{}
	}
	if len(prepared.items) == 0 || start.ItemIndex >= len(prepared.items) {
		return nil
	}

	safeWidth := math.Max(1, maxWidth)
	var fragments []InlineFlowFragment
	lineWidth := 0.0
	remainingWidth := safeWidth
	itemIndex := start.ItemIndex
	textCursor := LayoutCursor{
		SegmentIndex:  start.SegmentIndex,
		GraphemeIndex: start.GraphemeIndex,
	}

	for itemIndex < len(prepared.items) {
		item := &prepared.items[itemIndex]
		if !isLineStartCursor(textCursor) && cursorsMatchIF(textCursor, item.end) {
			itemIndex++
			textCursor = emptyLayoutCursor
			continue
		}

		gapBefore := 0.0
		if len(fragments) > 0 {
			gapBefore = item.gapBefore
		}
		atItemStart := isLineStartCursor(textCursor)

		if item.breakMode == "never" {
			if !atItemStart {
				itemIndex++
				textCursor = emptyLayoutCursor
				continue
			}
			occupiedWidth := item.naturalWidth + item.extraWidth
			totalWidth := gapBefore + occupiedWidth
			if len(fragments) > 0 && totalWidth > remainingWidth {
				break
			}
			fragments = append(fragments, InlineFlowFragment{
				ItemIndex:     item.sourceItemIndex,
				Text:          item.naturalText,
				GapBefore:     gapBefore,
				OccupiedWidth: occupiedWidth,
				Start:         emptyLayoutCursor,
				End:           item.end,
			})
			lineWidth += totalWidth
			remainingWidth = math.Max(0, safeWidth-lineWidth)
			itemIndex++
			textCursor = emptyLayoutCursor
			continue
		}

		reservedWidth := gapBefore + item.extraWidth
		if len(fragments) > 0 && reservedWidth >= remainingWidth {
			break
		}

		if atItemStart {
			totalWidth := reservedWidth + item.naturalWidth
			if totalWidth <= remainingWidth {
				fragments = append(fragments, InlineFlowFragment{
					ItemIndex:     item.sourceItemIndex,
					Text:          item.naturalText,
					GapBefore:     gapBefore,
					OccupiedWidth: item.naturalWidth + item.extraWidth,
					Start:         emptyLayoutCursor,
					End:           item.end,
				})
				lineWidth += totalWidth
				remainingWidth = math.Max(0, safeWidth-lineWidth)
				itemIndex++
				textCursor = emptyLayoutCursor
				continue
			}
		}

		availableWidth := math.Max(1, remainingWidth-reservedWidth)
		line := e.LayoutNextLine(item.prepared, textCursor, availableWidth)
		if line == nil {
			itemIndex++
			textCursor = emptyLayoutCursor
			continue
		}
		if cursorsMatchIF(textCursor, line.End) {
			itemIndex++
			textCursor = emptyLayoutCursor
			continue
		}

		if atItemStart && len(fragments) > 0 && gapBefore > 0 && endsInsideFirstSegment(line.End) {
			freshLine := e.LayoutNextLine(item.prepared, emptyLayoutCursor, math.Max(1, safeWidth-item.extraWidth))
			if freshLine != nil && compareCursorsIF(freshLine.End, line.End) > 0 {
				break
			}
		}

		fragments = append(fragments, InlineFlowFragment{
			ItemIndex:     item.sourceItemIndex,
			Text:          line.Text,
			GapBefore:     gapBefore,
			OccupiedWidth: line.Width + item.extraWidth,
			Start:         textCursor,
			End:           line.End,
		})
		lineWidth += gapBefore + line.Width + item.extraWidth
		remainingWidth = math.Max(0, safeWidth-lineWidth)

		if cursorsMatchIF(line.End, item.end) {
			itemIndex++
			textCursor = emptyLayoutCursor
			continue
		}

		textCursor = line.End
		break
	}

	if len(fragments) == 0 {
		return nil
	}

	return &InlineFlowLine{
		Fragments: fragments,
		Width:     lineWidth,
		End: InlineFlowCursor{
			ItemIndex:     itemIndex,
			SegmentIndex:  textCursor.SegmentIndex,
			GraphemeIndex: textCursor.GraphemeIndex,
		},
	}
}

// WalkInlineFlowLines iterates over every line in the prepared inline flow,
// calling onLine for each laid-out line. It returns the total number of lines.
func (e *Engine) WalkInlineFlowLines(prepared *PreparedInlineFlow, maxWidth float64, onLine func(*InlineFlowLine)) int {
	lineCount := 0
	cursor := &InlineFlowCursor{}

	for {
		line := e.LayoutNextInlineFlowLine(prepared, maxWidth, cursor)
		if line == nil {
			return lineCount
		}
		onLine(line)
		lineCount++
		cursor = &line.End
	}
}

// MeasureInlineFlow returns the line count and total height for the inline flow
// laid out within maxWidth at the given lineHeight.
func (e *Engine) MeasureInlineFlow(prepared *PreparedInlineFlow, maxWidth, lineHeight float64) LayoutResult {
	lineCount := e.WalkInlineFlowLines(prepared, maxWidth, func(_ *InlineFlowLine) {})
	return LayoutResult{LineCount: lineCount, Height: float64(lineCount) * lineHeight}
}
