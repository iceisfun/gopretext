package gopretext

// Simplified bidi metadata helper for the rich PrepareWithSegments path,
// forked from pdf.js via Sebastian's text-layout. It classifies characters
// into bidi types, computes embedding levels, and maps them onto prepared
// segments for custom rendering. The line-breaking engine does not consume
// these levels.

type bidiType byte

const (
	bL   bidiType = iota // Left-to-Right
	bR                   // Right-to-Left
	bAL                  // Arabic Letter
	bAN                  // Arabic Number
	bEN                  // European Number
	bES                  // European Separator
	bET                  // European Terminator
	bCS                  // Common Separator
	bON                  // Other Neutral
	bBN                  // Boundary Neutral
	bB                   // Paragraph Separator
	bS                   // Segment Separator
	bWS                  // Whitespace
	bNSM                 // Non-Spacing Mark
)

//nolint:unused
var baseTypes = [256]bidiType{
	bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bS, bB, bS, bWS,
	bB, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN,
	bBN, bBN, bB, bB, bB, bS, bWS, bON, bON, bET, bET, bET, bON,
	bON, bON, bON, bON, bON, bCS, bON, bCS, bON, bEN, bEN, bEN,
	bEN, bEN, bEN, bEN, bEN, bEN, bEN, bON, bON, bON, bON, bON,
	bON, bON, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL,
	bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bON, bON,
	bON, bON, bON, bON, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL,
	bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL,
	bL, bON, bON, bON, bON, bBN, bBN, bBN, bBN, bBN, bBN, bB, bBN,
	bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN,
	bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN, bBN,
	bBN, bCS, bON, bET, bET, bET, bET, bON, bON, bON, bON, bL, bON,
	bON, bON, bON, bON, bET, bET, bEN, bEN, bON, bL, bON, bON, bON,
	bEN, bL, bON, bON, bON, bON, bON, bL, bL, bL, bL, bL, bL, bL,
	bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL,
	bL, bON, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL,
	bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL, bL,
	bL, bL, bL, bON, bL, bL, bL, bL, bL, bL, bL, bL,
}

//nolint:unused
var arabicTypes = [256]bidiType{
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bCS, bAL, bON, bON, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM,
	bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAN, bAN, bAN, bAN, bAN, bAN, bAN, bAN, bAN,
	bAN, bET, bAN, bAN, bAL, bAL, bAL, bNSM, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM,
	bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bNSM, bON, bNSM,
	bNSM, bNSM, bNSM, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
	bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL, bAL,
}

func classifyChar(charCode int) bidiType {
	if charCode <= 0x00ff {
		return baseTypes[charCode]
	}
	if charCode >= 0x0590 && charCode <= 0x05f4 {
		return bR
	}
	if charCode >= 0x0600 && charCode <= 0x06ff {
		return arabicTypes[charCode&0xff]
	}
	if charCode >= 0x0700 && charCode <= 0x08AC {
		return bAL
	}
	return bL
}

func computeBidiLevels(str string) []int8 {
	n := len(str)
	if n == 0 {
		return nil
	}

	types := make([]bidiType, n)
	numBidi := 0

	for i := 0; i < n; i++ {
		t := classifyChar(int(str[i]))
		if t == bR || t == bAL || t == bAN {
			numBidi++
		}
		types[i] = t
	}

	if numBidi == 0 {
		return nil
	}

	startLevel := int8(0)
	if float64(n)/float64(numBidi) < 0.3 {
		startLevel = 0
	} else {
		startLevel = 1
	}

	levels := make([]int8, n)
	for i := range levels {
		levels[i] = startLevel
	}

	var e bidiType
	if startLevel&1 != 0 {
		e = bR
	} else {
		e = bL
	}
	sor := e

	// W1: NSM
	lastType := sor
	for i := 0; i < n; i++ {
		if types[i] == bNSM {
			types[i] = lastType
		} else {
			lastType = types[i]
		}
	}

	// W2: EN after AL -> AN
	lastType = sor
	for i := 0; i < n; i++ {
		t := types[i]
		if t == bEN {
			if lastType == bAL {
				types[i] = bAN
			}
		} else if t == bR || t == bL || t == bAL {
			lastType = t
		}
	}

	// W3: AL -> R
	for i := 0; i < n; i++ {
		if types[i] == bAL {
			types[i] = bR
		}
	}

	// W4: ES between EN, CS between same
	for i := 1; i < n-1; i++ {
		if types[i] == bES && types[i-1] == bEN && types[i+1] == bEN {
			types[i] = bEN
		}
		if types[i] == bCS &&
			(types[i-1] == bEN || types[i-1] == bAN) &&
			types[i+1] == types[i-1] {
			types[i] = types[i-1]
		}
	}

	// W5: ET adjacent to EN -> EN
	for i := 0; i < n; i++ {
		if types[i] != bEN {
			continue
		}
		for j := i - 1; j >= 0 && types[j] == bET; j-- {
			types[j] = bEN
		}
		for j := i + 1; j < n && types[j] == bET; j++ {
			types[j] = bEN
		}
	}

	// W6: remaining WS/ES/ET/CS -> ON
	for i := 0; i < n; i++ {
		t := types[i]
		if t == bWS || t == bES || t == bET || t == bCS {
			types[i] = bON
		}
	}

	// W7: EN after L -> L
	lastType = sor
	for i := 0; i < n; i++ {
		t := types[i]
		if t == bEN {
			if lastType == bL {
				types[i] = bL
			}
		} else if t == bR || t == bL {
			lastType = t
		}
	}

	// N1-N2: neutrals
	for i := 0; i < n; i++ {
		if types[i] != bON {
			continue
		}
		end := i + 1
		for end < n && types[end] == bON {
			end++
		}
		before := sor
		if i > 0 {
			before = types[i-1]
		}
		after := sor
		if end < n {
			after = types[end]
		}
		var bDir, aDir bidiType
		if before != bL {
			bDir = bR
		} else {
			bDir = bL
		}
		if after != bL {
			aDir = bR
		} else {
			aDir = bL
		}
		if bDir == aDir {
			for j := i; j < end; j++ {
				types[j] = bDir
			}
		}
		i = end - 1
	}

	// N2: remaining ON -> embedding direction
	for i := 0; i < n; i++ {
		if types[i] == bON {
			types[i] = e
		}
	}

	// I1-I2: implicit levels
	for i := 0; i < n; i++ {
		t := types[i]
		if levels[i]&1 == 0 {
			if t == bR {
				levels[i]++
			} else if t == bAN || t == bEN {
				levels[i] += 2
			}
		} else if t == bL || t == bAN || t == bEN {
			levels[i]++
		}
	}

	return levels
}

// computeSegmentLevels maps per-byte-offset bidi embedding levels onto
// per-segment levels by sampling each segment's start position.
// It returns nil if the text is entirely left-to-right.
func computeSegmentLevels(normalized string, segStarts []int) []int8 {
	bidiLevels := computeBidiLevels(normalized)
	if bidiLevels == nil {
		return nil
	}

	segLevels := make([]int8, len(segStarts))
	for i, start := range segStarts {
		segLevels[i] = bidiLevels[start]
	}
	return segLevels
}
