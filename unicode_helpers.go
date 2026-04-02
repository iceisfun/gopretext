package gopretext

// IsCJK reports whether r is a CJK ideograph, kana, hangul, or CJK symbol
// that should be treated as a wide character for line-breaking purposes.
// The covered ranges include CJK Unified Ideographs and extensions A–G,
// CJK Compatibility Ideographs, Hiragana, Katakana, Hangul Syllables,
// CJK Symbols and Punctuation, and Halfwidth/Fullwidth Forms.
func IsCJK(r rune) bool {
	c := uint32(r)
	return (c >= 0x4E00 && c <= 0x9FFF) || // CJK Unified Ideographs
		(c >= 0x3400 && c <= 0x4DBF) || // CJK Extension A
		(c >= 0xF900 && c <= 0xFAFF) || // CJK Compatibility Ideographs
		(c >= 0x2F800 && c <= 0x2FA1F) || // CJK Compatibility Supplement
		(c >= 0x20000 && c <= 0x2A6DF) || // Extension B
		(c >= 0x2A700 && c <= 0x2B73F) || // Extension C
		(c >= 0x2B740 && c <= 0x2B81F) || // Extension D
		(c >= 0x2B820 && c <= 0x2CEAF) || // Extension E
		(c >= 0x2CEB0 && c <= 0x2EBEF) || // Extension F
		(c >= 0x30000 && c <= 0x3134F) || // Extension G
		(c >= 0x3000 && c <= 0x303F) || // CJK Symbols and Punctuation
		(c >= 0x3040 && c <= 0x309F) || // Hiragana
		(c >= 0x30A0 && c <= 0x30FF) || // Katakana
		(c >= 0xAC00 && c <= 0xD7AF) || // Hangul Syllables
		(c >= 0xFF00 && c <= 0xFFEF) // Halfwidth/Fullwidth Forms
}
