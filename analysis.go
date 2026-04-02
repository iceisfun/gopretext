package gopretext

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

type segmentationPiece struct {
	text       string
	isWordLike bool
	kind       SegmentBreakKind
	start      int
}

type mergedSegmentation struct {
	len        int
	texts      []string
	isWordLike []bool
	kinds      []SegmentBreakKind
	starts     []int
}

type analysisChunk struct {
	startSegmentIndex       int
	endSegmentIndex         int
	consumedEndSegmentIndex int
}

type textAnalysis struct {
	normalized string
	chunks     []analysisChunk
	mergedSegmentation
}

type analysisProfile struct {
	carryCJKAfterClosingQuote bool
}

type whiteSpaceProfile struct {
	mode                   WhiteSpaceMode
	preserveOrdinarySpaces bool
	preserveHardBreaks     bool
}

// ---------------------------------------------------------------------------
// Character sets
// ---------------------------------------------------------------------------

// KinsokuStart is the set of CJK line-start prohibited punctuation (kinsoku shori).
// Characters in this set must not appear at the beginning of a line; the line-breaking
// engine merges them with the preceding grapheme to satisfy this constraint.
var KinsokuStart = map[rune]bool{
	'\uFF0C': true, '\uFF0E': true, '\uFF01': true, '\uFF1A': true,
	'\uFF1B': true, '\uFF1F': true, '\u3001': true, '\u3002': true,
	'\u30FB': true, '\uFF09': true, '\u3015': true, '\u3009': true,
	'\u300B': true, '\u300D': true, '\u300F': true, '\u3011': true,
	'\u3017': true, '\u3019': true, '\u301B': true, '\u30FC': true,
	'\u3005': true, '\u303B': true, '\u309D': true, '\u309E': true,
	'\u30FD': true, '\u30FE': true,
}

// KinsokuEnd is the set of CJK line-end prohibited punctuation (kinsoku shori).
// Characters in this set must not appear at the end of a line; the line-breaking
// engine merges them with the following grapheme to satisfy this constraint.
var KinsokuEnd = map[rune]bool{
	'"': true, '(': true, '[': true, '{': true,
	'\u201C': true, '\u2018': true, '\u00AB': true, '\u2039': true,
	'\uFF08': true, '\u3014': true, '\u3008': true, '\u300A': true,
	'\u300C': true, '\u300E': true, '\u3010': true, '\u3016': true,
	'\u3018': true, '\u301A': true,
}

var forwardStickyGlue = map[rune]bool{
	'\'': true, '\u2018': true,
}

// LeftStickyPunctuation is the set of punctuation marks that attach to the word
// on their left. During segmentation these characters are merged into the preceding
// word-like segment so that they do not introduce a break opportunity.
var LeftStickyPunctuation = map[rune]bool{
	'.': true, ',': true, '!': true, '?': true, ':': true, ';': true,
	'\u060C': true, '\u061B': true, '\u061F': true,
	'\u0964': true, '\u0965': true,
	'\u104A': true, '\u104B': true, '\u104C': true, '\u104D': true, '\u104F': true,
	')': true, ']': true, '}': true, '%': true, '"': true,
	'\u201D': true, '\u2019': true, '\u00BB': true, '\u203A': true,
	'\u2026': true,
}

var arabicNoSpaceTrailingPunctuation = map[rune]bool{
	':': true, '.': true, '\u060C': true, '\u061B': true,
}

var myanmarMedialGlue = map[rune]bool{
	'\u104F': true,
}

var closingQuoteChars = map[rune]bool{
	'"': true, '\u2019': true, '\u00BB': true, '\u203A': true,
	'\u300D': true, '\u300F': true, '\u3011': true, '\u300B': true,
	'\u3009': true, '\u3015': true, '\uFF09': true,
}

var numericJoinerChars = map[rune]bool{
	':': true, '-': true, '/': true, '\u00D7': true, ',': true, '.': true,
	'+': true, '\u2013': true, '\u2014': true,
}

// ---------------------------------------------------------------------------
// Compiled regexes
// ---------------------------------------------------------------------------

var collapsibleWhitespaceRunRe = regexp.MustCompile(`[ \t\n\r\f]+`)
var needsWhitespaceNormalizationRe = regexp.MustCompile(`[\t\n\r\f]| {2,}|^ | $`)
var urlSchemeSegmentRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.\-]*:$`)
var asciiPunctuationChainSegmentRe = regexp.MustCompile(`^[A-Za-z0-9_]+[,:;]*$`)
var asciiPunctuationChainTrailingJoinersRe = regexp.MustCompile(`[,:;]+$`)
var allCombiningMarksRe = regexp.MustCompile(`^\p{M}+$`)
var crlfRe = regexp.MustCompile(`\r\n`)
var crOrFfRe = regexp.MustCompile(`[\r\f]`)

// ---------------------------------------------------------------------------
// White space profile
// ---------------------------------------------------------------------------

func getWhiteSpaceProfile(ws WhiteSpaceMode) whiteSpaceProfile {
	if ws == WhiteSpacePreWrap {
		return whiteSpaceProfile{
			mode:                   ws,
			preserveOrdinarySpaces: true,
			preserveHardBreaks:     true,
		}
	}
	return whiteSpaceProfile{
		mode:                   WhiteSpaceNormal,
		preserveOrdinarySpaces: false,
		preserveHardBreaks:     false,
	}
}

// ---------------------------------------------------------------------------
// Normalization
// ---------------------------------------------------------------------------

func normalizeWhitespaceNormal(text string) string {
	if !needsWhitespaceNormalizationRe.MatchString(text) {
		return text
	}
	normalized := collapsibleWhitespaceRunRe.ReplaceAllString(text, " ")
	if len(normalized) > 0 && normalized[0] == ' ' {
		normalized = normalized[1:]
	}
	if len(normalized) > 0 && normalized[len(normalized)-1] == ' ' {
		normalized = normalized[:len(normalized)-1]
	}
	return normalized
}

func normalizeWhitespacePreWrap(text string) string {
	// Fast path: if no \r or \f, just replace \r\n -> \n (no-op if absent)
	if !strings.ContainsAny(text, "\r\f") {
		return text
	}
	result := crlfRe.ReplaceAllString(text, "\n")
	result = crOrFfRe.ReplaceAllString(result, "\n")
	return result
}

// ---------------------------------------------------------------------------
// Character/string classification helpers
// ---------------------------------------------------------------------------

func containsArabicScript(text string) bool {
	for _, r := range text {
		if unicode.Is(unicode.Arabic, r) {
			return true
		}
	}
	return false
}

func isCJKString(s string) bool {
	for _, r := range s {
		if IsCJK(r) {
			return true
		}
	}
	return false
}

// EndsWithClosingQuote reports whether text ends with a closing quote character,
// possibly followed by one or more left-sticky punctuation marks.
func EndsWithClosingQuote(text string) bool {
	// Scan backwards through runes
	for i := len(text); i > 0; {
		r, size := utf8.DecodeLastRuneInString(text[:i])
		i -= size
		if closingQuoteChars[r] {
			return true
		}
		if !LeftStickyPunctuation[r] {
			return false
		}
	}
	return false
}

func isCombiningMark(r rune) bool {
	return unicode.Is(unicode.M, r)
}

func isLeftStickyPunctuationSegment(segment string) bool {
	if isEscapedQuoteClusterSegment(segment) {
		return true
	}
	sawPunctuation := false
	for _, ch := range segment {
		if LeftStickyPunctuation[ch] {
			sawPunctuation = true
			continue
		}
		if sawPunctuation && isCombiningMark(ch) {
			continue
		}
		return false
	}
	return sawPunctuation
}

func isCJKLineStartProhibitedSegment(segment string) bool {
	if len(segment) == 0 {
		return false
	}
	for _, ch := range segment {
		if !KinsokuStart[ch] && !LeftStickyPunctuation[ch] {
			return false
		}
	}
	return true
}

func isForwardStickyClusterSegment(segment string) bool {
	if isEscapedQuoteClusterSegment(segment) {
		return true
	}
	if len(segment) == 0 {
		return false
	}
	for _, ch := range segment {
		if !KinsokuEnd[ch] && !forwardStickyGlue[ch] && !isCombiningMark(ch) {
			return false
		}
	}
	return true
}

func isEscapedQuoteClusterSegment(segment string) bool {
	sawQuote := false
	for _, ch := range segment {
		if ch == '\\' || isCombiningMark(ch) {
			continue
		}
		if KinsokuEnd[ch] || LeftStickyPunctuation[ch] || forwardStickyGlue[ch] {
			sawQuote = true
			continue
		}
		return false
	}
	return sawQuote
}

func splitTrailingForwardStickyCluster(text string) (head, tail string, ok bool) {
	runes := []rune(text)
	splitIndex := len(runes)

	for splitIndex > 0 {
		ch := runes[splitIndex-1]
		if isCombiningMark(ch) {
			splitIndex--
			continue
		}
		if KinsokuEnd[ch] || forwardStickyGlue[ch] {
			splitIndex--
			continue
		}
		break
	}

	if splitIndex <= 0 || splitIndex == len(runes) {
		return "", "", false
	}
	return string(runes[:splitIndex]), string(runes[splitIndex:]), true
}

func isRepeatedSingleCharRun(segment string, ch rune) bool {
	if len(segment) == 0 {
		return false
	}
	for _, r := range segment {
		if r != ch {
			return false
		}
	}
	return true
}

func endsWithArabicNoSpacePunctuation(segment string) bool {
	if !containsArabicScript(segment) || len(segment) == 0 {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(segment)
	return arabicNoSpaceTrailingPunctuation[r]
}

func endsWithMyanmarMedialGlue(segment string) bool {
	if len(segment) == 0 {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(segment)
	return myanmarMedialGlue[r]
}

func splitLeadingSpaceAndMarks(segment string) (space, marks string, ok bool) {
	if len(segment) < 2 || segment[0] != ' ' {
		return "", "", false
	}
	rest := segment[1:]
	if allCombiningMarksRe.MatchString(rest) {
		return " ", rest, true
	}
	return "", "", false
}

// ---------------------------------------------------------------------------
// Segment break classification
// ---------------------------------------------------------------------------

func classifySegmentBreakChar(r rune, wsp whiteSpaceProfile) SegmentBreakKind {
	if wsp.preserveOrdinarySpaces || wsp.preserveHardBreaks {
		if r == ' ' {
			return KindPreservedSpace
		}
		if r == '\t' {
			return KindTab
		}
		if wsp.preserveHardBreaks && r == '\n' {
			return KindHardBreak
		}
	}
	if r == ' ' {
		return KindSpace
	}
	if r == '\u00A0' || r == '\u202F' || r == '\u2060' || r == '\uFEFF' {
		return KindGlue
	}
	if r == '\u200B' {
		return KindZeroWidthBreak
	}
	if r == '\u00AD' {
		return KindSoftHyphen
	}
	return KindText
}

func splitSegmentByBreakKind(segment string, isWordLike bool, start int, wsp whiteSpaceProfile) []segmentationPiece {
	var pieces []segmentationPiece
	var currentKind SegmentBreakKind
	kindSet := false
	var currentParts []string
	currentStart := start
	currentWordLike := false
	offset := 0

	for _, ch := range segment {
		chStr := string(ch)
		kind := classifySegmentBreakChar(ch, wsp)
		wordLike := kind == KindText && isWordLike

		if kindSet && kind == currentKind && wordLike == currentWordLike {
			currentParts = append(currentParts, chStr)
			offset += len(chStr)
			continue
		}

		if kindSet {
			pieces = append(pieces, segmentationPiece{
				text:       joinTextParts(currentParts),
				isWordLike: currentWordLike,
				kind:       currentKind,
				start:      currentStart,
			})
		}

		currentKind = kind
		kindSet = true
		currentParts = []string{chStr}
		currentStart = start + offset
		currentWordLike = wordLike
		offset += len(chStr)
	}

	if kindSet {
		pieces = append(pieces, segmentationPiece{
			text:       joinTextParts(currentParts),
			isWordLike: currentWordLike,
			kind:       currentKind,
			start:      currentStart,
		})
	}

	return pieces
}

func isTextRunBoundary(kind SegmentBreakKind) bool {
	return kind == KindSpace ||
		kind == KindPreservedSpace ||
		kind == KindZeroWidthBreak ||
		kind == KindHardBreak
}

func joinTextParts(parts []string) string {
	if len(parts) == 1 {
		return parts[0]
	}
	return strings.Join(parts, "")
}

// ---------------------------------------------------------------------------
// URL merge functions
// ---------------------------------------------------------------------------

func isUrlLikeRunStart(seg mergedSegmentation, index int) bool {
	text := seg.texts[index]
	if strings.HasPrefix(text, "www.") {
		return true
	}
	return urlSchemeSegmentRe.MatchString(text) &&
		index+1 < seg.len &&
		seg.kinds[index+1] == KindText &&
		seg.texts[index+1] == "//"
}

func isUrlQueryBoundarySegment(text string) bool {
	return strings.Contains(text, "?") &&
		(strings.Contains(text, "://") || strings.HasPrefix(text, "www."))
}

func mergeUrlLikeRuns(seg mergedSegmentation) mergedSegmentation {
	texts := make([]string, seg.len)
	copy(texts, seg.texts)
	isWordLike := make([]bool, seg.len)
	copy(isWordLike, seg.isWordLike)
	kinds := make([]SegmentBreakKind, seg.len)
	copy(kinds, seg.kinds)
	starts := make([]int, seg.len)
	copy(starts, seg.starts)

	for i := 0; i < seg.len; i++ {
		if kinds[i] != KindText || !isUrlLikeRunStart(seg, i) {
			continue
		}

		mergedParts := []string{texts[i]}
		j := i + 1
		for j < seg.len && !isTextRunBoundary(kinds[j]) {
			mergedParts = append(mergedParts, texts[j])
			isWordLike[i] = true
			endsQueryPrefix := strings.Contains(texts[j], "?")
			kinds[j] = KindText
			texts[j] = ""
			j++
			if endsQueryPrefix {
				break
			}
		}
		texts[i] = joinTextParts(mergedParts)
	}

	// Compact
	compactLen := 0
	for read := 0; read < len(texts); read++ {
		t := texts[read]
		if len(t) == 0 {
			continue
		}
		if compactLen != read {
			texts[compactLen] = t
			isWordLike[compactLen] = isWordLike[read]
			kinds[compactLen] = kinds[read]
			starts[compactLen] = starts[read]
		}
		compactLen++
	}

	return mergedSegmentation{
		len:        compactLen,
		texts:      texts[:compactLen],
		isWordLike: isWordLike[:compactLen],
		kinds:      kinds[:compactLen],
		starts:     starts[:compactLen],
	}
}

func mergeUrlQueryRuns(seg mergedSegmentation) mergedSegmentation {
	var texts []string
	var isWordLike []bool
	var kinds []SegmentBreakKind
	var starts []int

	for i := 0; i < seg.len; i++ {
		text := seg.texts[i]
		texts = append(texts, text)
		isWordLike = append(isWordLike, seg.isWordLike[i])
		kinds = append(kinds, seg.kinds[i])
		starts = append(starts, seg.starts[i])

		if !isUrlQueryBoundarySegment(text) {
			continue
		}

		nextIndex := i + 1
		if nextIndex >= seg.len || isTextRunBoundary(seg.kinds[nextIndex]) {
			continue
		}

		var queryParts []string
		queryStart := seg.starts[nextIndex]
		j := nextIndex
		for j < seg.len && !isTextRunBoundary(seg.kinds[j]) {
			queryParts = append(queryParts, seg.texts[j])
			j++
		}

		if len(queryParts) > 0 {
			texts = append(texts, joinTextParts(queryParts))
			isWordLike = append(isWordLike, true)
			kinds = append(kinds, KindText)
			starts = append(starts, queryStart)
			i = j - 1
		}
	}

	return mergedSegmentation{
		len:        len(texts),
		texts:      texts,
		isWordLike: isWordLike,
		kinds:      kinds,
		starts:     starts,
	}
}

// ---------------------------------------------------------------------------
// Numeric / punctuation merge functions
// ---------------------------------------------------------------------------

func segmentContainsDecimalDigit(text string) bool {
	for _, r := range text {
		if unicode.Is(unicode.Nd, r) {
			return true
		}
	}
	return false
}

func isNumericRunSegment(text string) bool {
	if len(text) == 0 {
		return false
	}
	for _, ch := range text {
		if unicode.Is(unicode.Nd, ch) || numericJoinerChars[ch] {
			continue
		}
		return false
	}
	return true
}

func mergeNumericRuns(seg mergedSegmentation) mergedSegmentation {
	var texts []string
	var isWordLike []bool
	var kinds []SegmentBreakKind
	var starts []int

	for i := 0; i < seg.len; i++ {
		text := seg.texts[i]
		kind := seg.kinds[i]

		if kind == KindText && isNumericRunSegment(text) && segmentContainsDecimalDigit(text) {
			mergedParts := []string{text}
			j := i + 1
			for j < seg.len &&
				seg.kinds[j] == KindText &&
				isNumericRunSegment(seg.texts[j]) {
				mergedParts = append(mergedParts, seg.texts[j])
				j++
			}

			texts = append(texts, joinTextParts(mergedParts))
			isWordLike = append(isWordLike, true)
			kinds = append(kinds, KindText)
			starts = append(starts, seg.starts[i])
			i = j - 1
			continue
		}

		texts = append(texts, text)
		isWordLike = append(isWordLike, seg.isWordLike[i])
		kinds = append(kinds, kind)
		starts = append(starts, seg.starts[i])
	}

	return mergedSegmentation{
		len:        len(texts),
		texts:      texts,
		isWordLike: isWordLike,
		kinds:      kinds,
		starts:     starts,
	}
}

func mergeAsciiPunctuationChains(seg mergedSegmentation) mergedSegmentation {
	var texts []string
	var isWordLike []bool
	var kinds []SegmentBreakKind
	var starts []int

	for i := 0; i < seg.len; i++ {
		text := seg.texts[i]
		kind := seg.kinds[i]
		wordLike := seg.isWordLike[i]

		if kind == KindText && wordLike && asciiPunctuationChainSegmentRe.MatchString(text) {
			mergedParts := []string{text}
			endsWithJoiners := asciiPunctuationChainTrailingJoinersRe.MatchString(text)
			j := i + 1

			for endsWithJoiners &&
				j < seg.len &&
				seg.kinds[j] == KindText &&
				seg.isWordLike[j] &&
				asciiPunctuationChainSegmentRe.MatchString(seg.texts[j]) {
				nextText := seg.texts[j]
				mergedParts = append(mergedParts, nextText)
				endsWithJoiners = asciiPunctuationChainTrailingJoinersRe.MatchString(nextText)
				j++
			}

			texts = append(texts, joinTextParts(mergedParts))
			isWordLike = append(isWordLike, true)
			kinds = append(kinds, KindText)
			starts = append(starts, seg.starts[i])
			i = j - 1
			continue
		}

		texts = append(texts, text)
		isWordLike = append(isWordLike, wordLike)
		kinds = append(kinds, kind)
		starts = append(starts, seg.starts[i])
	}

	return mergedSegmentation{
		len:        len(texts),
		texts:      texts,
		isWordLike: isWordLike,
		kinds:      kinds,
		starts:     starts,
	}
}

func splitHyphenatedNumericRuns(seg mergedSegmentation) mergedSegmentation {
	var texts []string
	var isWordLike []bool
	var kinds []SegmentBreakKind
	var starts []int

	for i := 0; i < seg.len; i++ {
		text := seg.texts[i]

		if seg.kinds[i] == KindText && strings.Contains(text, "-") {
			parts := strings.Split(text, "-")
			shouldSplit := len(parts) > 1
			for j := 0; j < len(parts); j++ {
				part := parts[j]
				if !shouldSplit {
					break
				}
				if len(part) == 0 ||
					!segmentContainsDecimalDigit(part) ||
					!isNumericRunSegment(part) {
					shouldSplit = false
				}
			}

			if shouldSplit {
				offset := 0
				for j := 0; j < len(parts); j++ {
					part := parts[j]
					var splitText string
					if j < len(parts)-1 {
						splitText = part + "-"
					} else {
						splitText = part
					}
					texts = append(texts, splitText)
					isWordLike = append(isWordLike, true)
					kinds = append(kinds, KindText)
					starts = append(starts, seg.starts[i]+offset)
					offset += len(splitText)
				}
				continue
			}
		}

		texts = append(texts, text)
		isWordLike = append(isWordLike, seg.isWordLike[i])
		kinds = append(kinds, seg.kinds[i])
		starts = append(starts, seg.starts[i])
	}

	return mergedSegmentation{
		len:        len(texts),
		texts:      texts,
		isWordLike: isWordLike,
		kinds:      kinds,
		starts:     starts,
	}
}

// ---------------------------------------------------------------------------
// Glue and CJK merge functions
// ---------------------------------------------------------------------------

func mergeGlueConnectedTextRuns(seg mergedSegmentation) mergedSegmentation {
	var texts []string
	var isWordLike []bool
	var kinds []SegmentBreakKind
	var starts []int

	read := 0
	for read < seg.len {
		textParts := []string{seg.texts[read]}
		wordLike := seg.isWordLike[read]
		kind := seg.kinds[read]
		start := seg.starts[read]

		if kind == KindGlue {
			glueParts := []string{textParts[0]}
			glueStart := start
			read++
			for read < seg.len && seg.kinds[read] == KindGlue {
				glueParts = append(glueParts, seg.texts[read])
				read++
			}
			glueText := joinTextParts(glueParts)

			if read < seg.len && seg.kinds[read] == KindText {
				textParts = []string{glueText, seg.texts[read]}
				wordLike = seg.isWordLike[read]
				kind = KindText
				start = glueStart
				read++
			} else {
				texts = append(texts, glueText)
				isWordLike = append(isWordLike, false)
				kinds = append(kinds, KindGlue)
				starts = append(starts, glueStart)
				continue
			}
		} else {
			read++
		}

		if kind == KindText {
			for read < seg.len && seg.kinds[read] == KindGlue {
				var glueParts []string
				for read < seg.len && seg.kinds[read] == KindGlue {
					glueParts = append(glueParts, seg.texts[read])
					read++
				}
				glueText := joinTextParts(glueParts)

				if read < seg.len && seg.kinds[read] == KindText {
					textParts = append(textParts, glueText, seg.texts[read])
					wordLike = wordLike || seg.isWordLike[read]
					read++
					continue
				}

				textParts = append(textParts, glueText)
			}
		}

		texts = append(texts, joinTextParts(textParts))
		isWordLike = append(isWordLike, wordLike)
		kinds = append(kinds, kind)
		starts = append(starts, start)
	}

	return mergedSegmentation{
		len:        len(texts),
		texts:      texts,
		isWordLike: isWordLike,
		kinds:      kinds,
		starts:     starts,
	}
}

func carryTrailingForwardStickyAcrossCJKBoundary(seg mergedSegmentation) mergedSegmentation {
	texts := make([]string, seg.len)
	copy(texts, seg.texts)
	isWordLike := make([]bool, seg.len)
	copy(isWordLike, seg.isWordLike)
	kinds := make([]SegmentBreakKind, seg.len)
	copy(kinds, seg.kinds)
	starts := make([]int, seg.len)
	copy(starts, seg.starts)

	for i := 0; i < len(texts)-1; i++ {
		if kinds[i] != KindText || kinds[i+1] != KindText {
			continue
		}
		if !isCJKString(texts[i]) || !isCJKString(texts[i+1]) {
			continue
		}

		head, tail, ok := splitTrailingForwardStickyCluster(texts[i])
		if !ok {
			continue
		}

		texts[i] = head
		texts[i+1] = tail + texts[i+1]
		starts[i+1] = starts[i] + len(head)
	}

	return mergedSegmentation{
		len:        len(texts),
		texts:      texts,
		isWordLike: isWordLike,
		kinds:      kinds,
		starts:     starts,
	}
}

// ---------------------------------------------------------------------------
// Word segmentation helper
// ---------------------------------------------------------------------------

// segmentIsWordLike returns true if the segment contains at least one letter
// or digit, matching the behavior of Intl.Segmenter's isWordLike property.
func segmentIsWordLike(segment string) bool {
	for _, r := range segment {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Main entry: buildMergedSegmentation
// ---------------------------------------------------------------------------

func buildMergedSegmentation(normalized string, profile analysisProfile, wsp whiteSpaceProfile) mergedSegmentation {
	// Pre-allocate with heuristic: ~1 segment per 5 bytes
	estCap := len(normalized)/5 + 4
	mergedTexts := make([]string, 0, estCap)
	mergedWordLike := make([]bool, 0, estCap)
	mergedKinds := make([]SegmentBreakKind, 0, estCap)
	mergedStarts := make([]int, 0, estCap)
	mergedLen := 0

	// Word segmentation using uniseg
	remaining := normalized
	pos := 0
	for len(remaining) > 0 {
		word, rest, _ := uniseg.FirstWordInString(remaining, -1)
		wordByteLen := len(remaining) - len(rest)
		wordIsWord := segmentIsWordLike(word)

		for _, piece := range splitSegmentByBreakKind(word, wordIsWord, pos, wsp) {
			isText := piece.kind == KindText

			if profile.carryCJKAfterClosingQuote &&
				isText &&
				mergedLen > 0 &&
				mergedKinds[mergedLen-1] == KindText &&
				isCJKString(piece.text) &&
				isCJKString(mergedTexts[mergedLen-1]) &&
				EndsWithClosingQuote(mergedTexts[mergedLen-1]) {
				mergedTexts[mergedLen-1] += piece.text
				mergedWordLike[mergedLen-1] = mergedWordLike[mergedLen-1] || piece.isWordLike
			} else if isText &&
				mergedLen > 0 &&
				mergedKinds[mergedLen-1] == KindText &&
				isCJKLineStartProhibitedSegment(piece.text) &&
				isCJKString(mergedTexts[mergedLen-1]) {
				mergedTexts[mergedLen-1] += piece.text
				mergedWordLike[mergedLen-1] = mergedWordLike[mergedLen-1] || piece.isWordLike
			} else if isText &&
				mergedLen > 0 &&
				mergedKinds[mergedLen-1] == KindText &&
				endsWithMyanmarMedialGlue(mergedTexts[mergedLen-1]) {
				mergedTexts[mergedLen-1] += piece.text
				mergedWordLike[mergedLen-1] = mergedWordLike[mergedLen-1] || piece.isWordLike
			} else if isText &&
				mergedLen > 0 &&
				mergedKinds[mergedLen-1] == KindText &&
				piece.isWordLike &&
				containsArabicScript(piece.text) &&
				endsWithArabicNoSpacePunctuation(mergedTexts[mergedLen-1]) {
				mergedTexts[mergedLen-1] += piece.text
				mergedWordLike[mergedLen-1] = true
			} else if isText &&
				!piece.isWordLike &&
				mergedLen > 0 &&
				mergedKinds[mergedLen-1] == KindText &&
				utf8.RuneCountInString(piece.text) == 1 &&
				piece.text != "-" &&
				piece.text != "\u2014" &&
				func() bool {
					r, _ := utf8.DecodeRuneInString(piece.text)
					return isRepeatedSingleCharRun(mergedTexts[mergedLen-1], r)
				}() {
				mergedTexts[mergedLen-1] += piece.text
			} else if isText &&
				!piece.isWordLike &&
				mergedLen > 0 &&
				mergedKinds[mergedLen-1] == KindText &&
				(isLeftStickyPunctuationSegment(piece.text) ||
					(piece.text == "-" && mergedWordLike[mergedLen-1])) {
				mergedTexts[mergedLen-1] += piece.text
			} else {
				goto newSegment
			}

			// If we merged into the previous segment, continue
			goto nextPiece

		newSegment:
			mergedTexts = append(mergedTexts, piece.text)
			mergedWordLike = append(mergedWordLike, piece.isWordLike)
			mergedKinds = append(mergedKinds, piece.kind)
			mergedStarts = append(mergedStarts, piece.start)
			mergedLen++

		nextPiece:
		}

		pos += wordByteLen
		remaining = rest
	}

	// Post-pass: merge escaped quote clusters into preceding text
	for i := 1; i < mergedLen; i++ {
		if mergedKinds[i] == KindText &&
			!mergedWordLike[i] &&
			isEscapedQuoteClusterSegment(mergedTexts[i]) &&
			mergedKinds[i-1] == KindText {
			mergedTexts[i-1] += mergedTexts[i]
			mergedWordLike[i-1] = mergedWordLike[i-1] || mergedWordLike[i]
			mergedTexts[i] = ""
		}
	}

	// Post-pass: carry forward-sticky clusters forward
	for i := mergedLen - 2; i >= 0; i-- {
		if mergedKinds[i] == KindText && !mergedWordLike[i] && isForwardStickyClusterSegment(mergedTexts[i]) {
			j := i + 1
			for j < mergedLen && mergedTexts[j] == "" {
				j++
			}
			if j < mergedLen && mergedKinds[j] == KindText {
				mergedTexts[j] = mergedTexts[i] + mergedTexts[j]
				mergedStarts[j] = mergedStarts[i]
				mergedTexts[i] = ""
			}
		}
	}

	// Compact
	compactLen := 0
	for read := 0; read < mergedLen; read++ {
		text := mergedTexts[read]
		if len(text) == 0 {
			continue
		}
		if compactLen != read {
			mergedTexts[compactLen] = text
			mergedWordLike[compactLen] = mergedWordLike[read]
			mergedKinds[compactLen] = mergedKinds[read]
			mergedStarts[compactLen] = mergedStarts[read]
		}
		compactLen++
	}

	mergedTexts = mergedTexts[:compactLen]
	mergedWordLike = mergedWordLike[:compactLen]
	mergedKinds = mergedKinds[:compactLen]
	mergedStarts = mergedStarts[:compactLen]

	compacted := mergeGlueConnectedTextRuns(mergedSegmentation{
		len:        compactLen,
		texts:      mergedTexts,
		isWordLike: mergedWordLike,
		kinds:      mergedKinds,
		starts:     mergedStarts,
	})

	withMergedUrls := carryTrailingForwardStickyAcrossCJKBoundary(
		mergeAsciiPunctuationChains(
			splitHyphenatedNumericRuns(
				mergeNumericRuns(
					mergeUrlQueryRuns(
						mergeUrlLikeRuns(compacted),
					),
				),
			),
		),
	)

	// Leading-space-and-marks split for Arabic
	for i := 0; i < withMergedUrls.len-1; i++ {
		space, marks, ok := splitLeadingSpaceAndMarks(withMergedUrls.texts[i])
		if !ok {
			continue
		}
		if (withMergedUrls.kinds[i] != KindSpace && withMergedUrls.kinds[i] != KindPreservedSpace) ||
			withMergedUrls.kinds[i+1] != KindText ||
			!containsArabicScript(withMergedUrls.texts[i+1]) {
			continue
		}

		withMergedUrls.texts[i] = space
		withMergedUrls.isWordLike[i] = false
		if withMergedUrls.kinds[i] == KindPreservedSpace {
			withMergedUrls.kinds[i] = KindPreservedSpace
		} else {
			withMergedUrls.kinds[i] = KindSpace
		}
		withMergedUrls.texts[i+1] = marks + withMergedUrls.texts[i+1]
		withMergedUrls.starts[i+1] = withMergedUrls.starts[i] + len(space)
	}

	return withMergedUrls
}

// ---------------------------------------------------------------------------
// Chunk compilation
// ---------------------------------------------------------------------------

func compileAnalysisChunks(seg mergedSegmentation, wsp whiteSpaceProfile) []analysisChunk {
	if seg.len == 0 {
		return nil
	}
	if !wsp.preserveHardBreaks {
		return []analysisChunk{{
			startSegmentIndex:       0,
			endSegmentIndex:         seg.len,
			consumedEndSegmentIndex: seg.len,
		}}
	}

	var chunks []analysisChunk
	startSegmentIndex := 0

	for i := 0; i < seg.len; i++ {
		if seg.kinds[i] != KindHardBreak {
			continue
		}
		chunks = append(chunks, analysisChunk{
			startSegmentIndex:       startSegmentIndex,
			endSegmentIndex:         i,
			consumedEndSegmentIndex: i + 1,
		})
		startSegmentIndex = i + 1
	}

	if startSegmentIndex < seg.len {
		chunks = append(chunks, analysisChunk{
			startSegmentIndex:       startSegmentIndex,
			endSegmentIndex:         seg.len,
			consumedEndSegmentIndex: seg.len,
		})
	}

	return chunks
}

// ---------------------------------------------------------------------------
// Top-level entry point
// ---------------------------------------------------------------------------

func analyzeText(text string, profile analysisProfile, whiteSpace WhiteSpaceMode) textAnalysis {
	wsp := getWhiteSpaceProfile(whiteSpace)
	var normalized string
	if wsp.mode == WhiteSpacePreWrap {
		normalized = normalizeWhitespacePreWrap(text)
	} else {
		normalized = normalizeWhitespaceNormal(text)
	}

	if len(normalized) == 0 {
		return textAnalysis{
			normalized: normalized,
			chunks:     nil,
			mergedSegmentation: mergedSegmentation{
				len:        0,
				texts:      nil,
				isWordLike: nil,
				kinds:      nil,
				starts:     nil,
			},
		}
	}

	seg := buildMergedSegmentation(normalized, profile, wsp)
	return textAnalysis{
		normalized:         normalized,
		chunks:             compileAnalysisChunks(seg, wsp),
		mergedSegmentation: seg,
	}
}
