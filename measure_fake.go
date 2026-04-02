package gopretext

// FakeMeasurer is a deterministic text measurer for testing.
// It replicates the exact character-width rules from the TypeScript test suite
// so that all harvested test cases produce identical numeric results.
//
// Width rules per character class (as a multiple of the parsed font size):
//
//   - space:       0.33×
//   - tab:         1.32×
//   - emoji:       1.00×
//   - CJK/wide:    1.00×
//   - punctuation: 0.40×
//   - other:       0.60×
type FakeMeasurer struct{}

// MeasureText returns a deterministic width based on character class:
//
//	space:       0.33 x fontSize
//	tab:         1.32 x fontSize
//	emoji:       1.00 x fontSize
//	CJK/wide:    1.00 x fontSize
//	punctuation: 0.40 x fontSize
//	other:       0.60 x fontSize
func (FakeMeasurer) MeasureText(text string, font string) float64 {
	fontSize := parseFontSize(font)
	var width float64
	for _, r := range text {
		switch {
		case r == ' ':
			width += fontSize * 0.33
		case r == '\t':
			width += fontSize * 1.32
		case isEmojiPresentation(r) || r == '\uFE0F':
			width += fontSize
		case isWideCharacter(r):
			width += fontSize
		case isFakePunctuation(r):
			width += fontSize * 0.4
		default:
			width += fontSize * 0.6
		}
	}
	return width
}

// isEmojiPresentation checks whether a rune has the Emoji_Presentation
// Unicode property — matching the TS /\p{Emoji_Presentation}/u regex.
// Go's unicode package does not include Emoji_Presentation, so we use
// a manually curated range table derived from Unicode 16.0.
func isEmojiPresentation(r rune) bool {
	return inRangeTable(r, emojiPresentationTable)
}

func inRangeTable(r rune, table *[2][]runeRange) bool {
	c := uint32(r)
	for _, rr := range table[0] {
		if c < rr.lo {
			return false
		}
		if c <= rr.hi {
			return (c-rr.lo)%rr.stride == 0
		}
	}
	for _, rr := range table[1] {
		if c < rr.lo {
			return false
		}
		if c <= rr.hi {
			return (c-rr.lo)%rr.stride == 0
		}
	}
	return false
}

type runeRange struct {
	lo, hi, stride uint32
}

// emojiPresentationTable covers Unicode 16.0 Emoji_Presentation=Yes.
// [0] = sorted ranges in BMP, [1] = sorted ranges above BMP.
var emojiPresentationTable = &[2][]runeRange{
	{ // BMP
		{0x231A, 0x231B, 1}, {0x23E9, 0x23F3, 1}, {0x23F8, 0x23FA, 1},
		{0x25AA, 0x25AB, 1}, {0x25B6, 0x25B6, 1}, {0x25C0, 0x25C0, 1},
		{0x25FB, 0x25FE, 1}, {0x2600, 0x2604, 1}, {0x260E, 0x260E, 1},
		{0x2611, 0x2611, 1}, {0x2614, 0x2615, 1}, {0x2618, 0x2618, 1},
		{0x261D, 0x261D, 1}, {0x2620, 0x2620, 1}, {0x2622, 0x2623, 1},
		{0x2626, 0x2626, 1}, {0x262A, 0x262A, 1}, {0x262E, 0x262F, 1},
		{0x2638, 0x263A, 1}, {0x2640, 0x2640, 1}, {0x2642, 0x2642, 1},
		{0x2648, 0x2653, 1}, {0x265F, 0x2660, 1}, {0x2663, 0x2663, 1},
		{0x2665, 0x2666, 1}, {0x2668, 0x2668, 1}, {0x267B, 0x267B, 1},
		{0x267E, 0x267F, 1}, {0x2692, 0x2697, 1}, {0x2699, 0x2699, 1},
		{0x269B, 0x269C, 1}, {0x26A0, 0x26A1, 1}, {0x26A7, 0x26A7, 1},
		{0x26AA, 0x26AB, 1}, {0x26B0, 0x26B1, 1}, {0x26BD, 0x26BE, 1},
		{0x26C4, 0x26C5, 1}, {0x26C8, 0x26C8, 1}, {0x26CE, 0x26CF, 1},
		{0x26D1, 0x26D1, 1}, {0x26D3, 0x26D4, 1}, {0x26E9, 0x26EA, 1},
		{0x26F0, 0x26F5, 1}, {0x26F7, 0x26FA, 1}, {0x26FD, 0x26FD, 1},
		{0x2702, 0x2702, 1}, {0x2705, 0x2705, 1}, {0x2708, 0x270D, 1},
		{0x270F, 0x270F, 1}, {0x2712, 0x2712, 1}, {0x2714, 0x2714, 1},
		{0x2716, 0x2716, 1}, {0x271D, 0x271D, 1}, {0x2721, 0x2721, 1},
		{0x2728, 0x2728, 1}, {0x2733, 0x2734, 1}, {0x2744, 0x2744, 1},
		{0x2747, 0x2747, 1}, {0x274C, 0x274C, 1}, {0x274E, 0x274E, 1},
		{0x2753, 0x2755, 1}, {0x2757, 0x2757, 1}, {0x2763, 0x2764, 1},
		{0x2795, 0x2797, 1}, {0x27A1, 0x27A1, 1}, {0x27B0, 0x27B0, 1},
		{0x27BF, 0x27BF, 1}, {0x2934, 0x2935, 1}, {0x2B05, 0x2B07, 1},
		{0x2B1B, 0x2B1C, 1}, {0x2B50, 0x2B50, 1}, {0x2B55, 0x2B55, 1},
		{0x3030, 0x3030, 1}, {0x303D, 0x303D, 1}, {0x3297, 0x3297, 1},
		{0x3299, 0x3299, 1},
	},
	{ // Above BMP
		{0x1F004, 0x1F004, 1}, {0x1F0CF, 0x1F0CF, 1},
		{0x1F170, 0x1F171, 1}, {0x1F17E, 0x1F17F, 1},
		{0x1F18E, 0x1F18E, 1}, {0x1F191, 0x1F19A, 1},
		{0x1F1E0, 0x1F1FF, 1},
		{0x1F200, 0x1F202, 1}, {0x1F21A, 0x1F21A, 1}, {0x1F22F, 0x1F22F, 1},
		{0x1F232, 0x1F23A, 1}, {0x1F250, 0x1F251, 1},
		{0x1F300, 0x1F321, 1}, {0x1F324, 0x1F393, 1}, {0x1F396, 0x1F397, 1},
		{0x1F399, 0x1F39B, 1}, {0x1F39E, 0x1F3F0, 1}, {0x1F3F3, 0x1F3F5, 1},
		{0x1F3F7, 0x1F4FD, 1}, {0x1F4FF, 0x1F53D, 1},
		{0x1F549, 0x1F54E, 1}, {0x1F550, 0x1F567, 1}, {0x1F56F, 0x1F570, 1},
		{0x1F573, 0x1F57A, 1}, {0x1F587, 0x1F587, 1}, {0x1F58A, 0x1F58D, 1},
		{0x1F590, 0x1F590, 1}, {0x1F595, 0x1F596, 1}, {0x1F5A4, 0x1F5A5, 1},
		{0x1F5A8, 0x1F5A8, 1}, {0x1F5B1, 0x1F5B2, 1}, {0x1F5BC, 0x1F5BC, 1},
		{0x1F5C2, 0x1F5C4, 1}, {0x1F5D1, 0x1F5D3, 1}, {0x1F5DC, 0x1F5DE, 1},
		{0x1F5E1, 0x1F5E1, 1}, {0x1F5E3, 0x1F5E3, 1}, {0x1F5E8, 0x1F5E8, 1},
		{0x1F5EF, 0x1F5EF, 1}, {0x1F5F3, 0x1F5F3, 1}, {0x1F5FA, 0x1F64F, 1},
		{0x1F680, 0x1F6C5, 1}, {0x1F6CB, 0x1F6D2, 1}, {0x1F6D5, 0x1F6D7, 1},
		{0x1F6DC, 0x1F6E5, 1}, {0x1F6E9, 0x1F6E9, 1}, {0x1F6EB, 0x1F6EC, 1},
		{0x1F6F0, 0x1F6F0, 1}, {0x1F6F3, 0x1F6FC, 1},
		{0x1F7E0, 0x1F7EB, 1}, {0x1F7F0, 0x1F7F0, 1},
		{0x1F90C, 0x1F93A, 1}, {0x1F93C, 0x1F945, 1}, {0x1F947, 0x1F9FF, 1},
		{0x1FA00, 0x1FA53, 1}, {0x1FA60, 0x1FA6D, 1}, {0x1FA70, 0x1FA7C, 1},
		{0x1FA80, 0x1FA89, 1}, {0x1FA8F, 0x1FAC6, 1}, {0x1FACE, 0x1FADC, 1},
		{0x1FADF, 0x1FAE9, 1}, {0x1FAF0, 0x1FAF8, 1},
	},
}

// isWideCharacter checks the same CJK/kana/hangul ranges as the TS test suite.
func isWideCharacter(r rune) bool {
	c := uint32(r)
	return (c >= 0x4E00 && c <= 0x9FFF) ||
		(c >= 0x3400 && c <= 0x4DBF) ||
		(c >= 0xF900 && c <= 0xFAFF) ||
		(c >= 0x2F800 && c <= 0x2FA1F) ||
		(c >= 0x20000 && c <= 0x2A6DF) ||
		(c >= 0x2A700 && c <= 0x2B73F) ||
		(c >= 0x2B740 && c <= 0x2B81F) ||
		(c >= 0x2B820 && c <= 0x2CEAF) ||
		(c >= 0x2CEB0 && c <= 0x2EBEF) ||
		(c >= 0x30000 && c <= 0x3134F) ||
		(c >= 0x3000 && c <= 0x303F) ||
		(c >= 0x3040 && c <= 0x309F) ||
		(c >= 0x30A0 && c <= 0x30FF) ||
		(c >= 0xAC00 && c <= 0xD7AF) ||
		(c >= 0xFF00 && c <= 0xFFEF)
}

// isFakePunctuation matches the TS test suite punctuation pattern:
// [.,!?;:%)\]}'"\u201D\u2019\u00BB\u203A\u2026\u2014-]
func isFakePunctuation(r rune) bool {
	switch r {
	case '.', ',', '!', '?', ';', ':', '%', ')', ']', '}',
		'\'', '\u201C', '\u201D', '\u2018', '\u2019',
		'\u00BB', '\u203A', '\u2026', '\u2014', '-':
		return true
	}
	return false
}

// NextTabAdvance returns the horizontal advance needed to reach the next tab stop
// from the current lineWidth, given the width of a single space and the tab size
// in space units. It matches the TypeScript test helper of the same name.
func NextTabAdvance(lineWidth, spaceWidth float64, tabSize int) float64 {
	tabStopAdvance := spaceWidth * float64(tabSize)
	remainder := modFloat(lineWidth, tabStopAdvance)
	if remainder == 0 {
		return tabStopAdvance
	}
	return tabStopAdvance - remainder
}

func modFloat(a, b float64) float64 {
	r := a - float64(int(a/b))*b
	if r < 0 {
		r += b
	}
	return r
}
