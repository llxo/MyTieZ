package store

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// pinyinInitialMask[idx] holds a 26-bit mask of ASCII initial letters ('a'..'z')
// for all readings in pinyinDict[idx], enabling O(1) candidate filtering before DFS.
var pinyinInitialMask [len(pinyinDict)]uint32

func init() {
	for i := 1; i < len(pinyinDict); i++ {
		pys := pinyinDict[i]
		var mask uint32
		for pys != "" {
			var py string
			if comma := strings.IndexByte(pys, ','); comma >= 0 {
				py = pys[:comma]
				pys = pys[comma+1:]
			} else {
				py = pys
				pys = ""
			}
			if len(py) > 0 && py[0] >= 'a' && py[0] <= 'z' {
				mask |= 1 << (py[0] - 'a')
			}
		}
		pinyinInitialMask[i] = mask
	}
}

func isASCIIAlphaNum(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if !isAlpha && !isDigit {
			return false
		}
	}
	return true
}

func isPureASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func toLowerASCIIByte(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

// containsASCIIFold reports whether s contains lowerNeedle (which must be pure ASCII lowercase)
// using case-insensitive ASCII comparison with zero heap allocations.
func containsASCIIFold(s, lowerNeedle string) bool {
	nLen := len(lowerNeedle)
	if nLen == 0 {
		return true
	}
	sLen := len(s)
	if nLen > sLen {
		return false
	}
	first := lowerNeedle[0]
	firstUpper := first
	if first >= 'a' && first <= 'z' {
		firstUpper = first - ('a' - 'A')
	}
	limit := sLen - nLen
	for i := 0; i <= limit; i++ {
		b := s[i]
		if b != first && b != firstUpper {
			continue
		}
		matched := true
		for j := 1; j < nLen; j++ {
			if toLowerASCIIByte(s[i+j]) != lowerNeedle[j] {
				matched = false
				break
			}
		}
		if matched {
			return true
		}
	}
	return false
}

func runePinyinIdx(r rune) uint16 {
	if r < 0x4E00 || r > 0x9FFF {
		return 0
	}
	return pinyinIndex[r-0x4E00]
}

func runePinyins(r rune) string {
	idx := runePinyinIdx(r)
	if idx == 0 {
		return ""
	}
	return pinyinDict[idx]
}

// MatchText reports whether all whitespace-separated tokens in query match text
// via case-insensitive substring or ASCII pinyin (full / initials) matching.
func MatchText(text, query string) bool {
	tokens := strings.Fields(query)
	if len(tokens) == 0 {
		return true
	}
	var lowerText string
	lowerReady := false
	for _, tok := range tokens {
		lowerTok := strings.ToLower(tok)
		if isPureASCII(lowerTok) {
			if containsASCIIFold(text, lowerTok) {
				continue
			}
		} else {
			if !lowerReady {
				lowerText = strings.ToLower(text)
				lowerReady = true
			}
			if strings.Contains(lowerText, lowerTok) {
				continue
			}
		}
		if isASCIIAlphaNum(tok) && matchPinyinLower(text, lowerTok) {
			continue
		}
		return false
	}
	return true
}

// matchPinyin reports whether query (ASCII letters/digits) matches text
// by case-insensitive substring, full pinyin, initials, or mixed prefix.
func matchPinyin(text, query string) bool {
	if query == "" {
		return true
	}
	return matchPinyinLower(text, strings.ToLower(query))
}

// matchPinyinLower matches already-lowercased ASCII alphanumeric query q against text.
func matchPinyinLower(text, q string) bool {
	if q == "" {
		return true
	}
	if text == "" {
		return false
	}
	if containsASCIIFold(text, q) {
		return true
	}
	// Pure ASCII text cannot match via CJK pinyin once ASCII substring failed.
	if isPureASCII(text) {
		return false
	}

	const maxRunes = 2048
	q0 := q[0]
	var q0Bit uint32
	if q0 >= 'a' && q0 <= 'z' {
		q0Bit = 1 << (q0 - 'a')
	}

	var stackRunes [512]rune
	runes := stackRunes[:0]

	hasCJK := false
	firstStart := -1
	q0Rune := rune(q0)
	for _, r := range text {
		idx := len(runes)
		if idx >= maxRunes {
			break
		}
		if idx == cap(runes) {
			grown := make([]rune, idx, maxRunes)
			copy(grown, runes)
			runes = grown
		}
		runes = append(runes, r)
		if pyIdx := runePinyinIdx(r); pyIdx != 0 {
			hasCJK = true
			if firstStart < 0 && q0Bit != 0 && (pinyinInitialMask[pyIdx]&q0Bit) != 0 {
				firstStart = idx
			}
		} else if firstStart < 0 && unicode.ToLower(r) == q0Rune {
			firstStart = idx
		}
	}
	if !hasCJK || firstStart < 0 {
		return false
	}
	if len(q) == 1 {
		// q0 is either an ASCII letter matched by pinyinInitialMask (guaranteed prefix)
		// or already checked by containsASCIIFold above.
		return q0Bit != 0
	}

	// Flat bitset memoization (zero heap allocation for common short strings).
	totalBits := len(runes) * len(q)
	wordsNeeded := (totalBits + 63) / 64
	var stackBits [32]uint64
	var failed []uint64
	if wordsNeeded <= len(stackBits) {
		failed = stackBits[:wordsNeeded]
	} else {
		failed = make([]uint64, wordsNeeded)
	}

	for i := firstStart; i < len(runes); i++ {
		r := runes[i]
		if pyIdx := runePinyinIdx(r); pyIdx != 0 {
			if q0Bit == 0 || (pinyinInitialMask[pyIdx]&q0Bit) == 0 {
				continue
			}
		} else if unicode.ToLower(r) != q0Rune {
			continue
		}
		if matchPinyinAt(runes, i, q, 0, failed) {
			return true
		}
	}
	return false
}

func matchPinyinAt(runes []rune, pos int, q string, qOff int, failed []uint64) bool {
	qLen := len(q)
	if qOff >= qLen {
		return true
	}
	if pos >= len(runes) {
		return false
	}
	bitIdx := pos*qLen + qOff
	wordIdx := bitIdx >> 6
	bitMask := uint64(1) << (uint(bitIdx) & 63)
	if (failed[wordIdx] & bitMask) != 0 {
		return false
	}

	r := runes[pos]
	pyIdx := runePinyinIdx(r)
	if pyIdx == 0 {
		if unicode.ToLower(r) == rune(q[qOff]) && matchPinyinAt(runes, pos+1, q, qOff+1, failed) {
			return true
		}
		failed[wordIdx] |= bitMask
		return false
	}

	rem := q[qOff:]
	c0 := rem[0]
	if c0 < 'a' || c0 > 'z' || (pinyinInitialMask[pyIdx]&(1<<(c0-'a'))) == 0 {
		failed[wordIdx] |= bitMask
		return false
	}

	pys := pinyinDict[pyIdx]
	for pys != "" {
		var py string
		if comma := strings.IndexByte(pys, ','); comma >= 0 {
			py = pys[:comma]
			pys = pys[comma+1:]
		} else {
			py = pys
			pys = ""
		}
		if len(py) == 0 || py[0] != c0 {
			continue
		}
		// Full pinyin match or trailing prefix match (e.g. "weix" -> "微信")
		if strings.HasPrefix(rem, py) {
			if matchPinyinAt(runes, pos+1, q, qOff+len(py), failed) {
				return true
			}
		} else if strings.HasPrefix(py, rem) {
			return true
		}
		// Initial match (e.g. "wx" -> "微信")
		if matchPinyinAt(runes, pos+1, q, qOff+1, failed) {
			return true
		}
	}
	failed[wordIdx] |= bitMask
	return false
}

func itemMatchesKeyword(it ClipItem, kw string) bool {
	return itemMatchesKeywordLower(it, strings.ToLower(kw))
}

func itemMatchesKeywordLower(it ClipItem, lowerKW string) bool {
	// Check short metadata fields first before scanning up to 8 KB of body text.
	if matchPinyinLower(it.Preview, lowerKW) ||
		matchPinyinLower(it.SourceApp, lowerKW) {
		return true
	}
	for _, tag := range it.Tags {
		if matchPinyinLower(tag, lowerKW) {
			return true
		}
	}
	for _, f := range it.Files {
		if matchPinyinLower(f, lowerKW) {
			return true
		}
	}
	if it.Text != "" && it.Text != it.Preview && matchPinyinLower(it.Text, lowerKW) {
		return true
	}
	return false
}
