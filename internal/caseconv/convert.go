package caseconv

import (
	"encoding/binary"

	"github.com/gofiber/utils/v2/internal/unsafeconv"
	"github.com/gofiber/utils/v2/swar"
)

// The four converters below are one body, written out for a string and for a byte slice and for
// each direction; a change to one is a change to all four, and the tests compare each of them
// with a byte loop at every length and position. As a single generic function the body took a
// dictionary ahead of its argument, which costs a call of it a load and, where the argument is
// returned as it came, a move of each of its words: 0.26 ns of the 1.8 ns that an empty byte
// slice took, and 0.3 ns of the 8 ns of one of 65 bytes (benchstat, Go 1.26, linux/amd64).
//
// Each returns s with its ASCII letters in the other case: s itself if it has none to convert,
// and else a copy that is not written again, so that it may be a string.
//
// Up to 64 bytes, as a path, a host or most header values have, and most often nothing to
// convert: the words, the last ones overlapping the first, are tested in one branch. From 16
// bytes on the first word has a branch of its own, as an input in mixed case mostly starts with
// a letter to convert. An input of under 16 bytes that has one is converted as the words or the
// bytes that were read for the test, with no call but the one that allocates.

// ToLowerString is strings.ToLower.
func ToLowerString(s string) string {
	n := len(s)
	switch {
	case n < WordLen:
		if n == 0 {
			return s
		}
		if n >= 4 {
			// 4 to 7 bytes are one word of two 4-byte windows that overlap, and are converted
			// as that word.
			w := uint64(load4(s, 0)) | uint64(load4(s, n-4))<<32
			if upperMask(w) == 0 {
				return s
			}
			w = swar.ToLowerWord(w)
			dst := make([]byte, n)
			binary.LittleEndian.PutUint32(dst, uint32(w))
			binary.LittleEndian.PutUint32(dst[n-4:], uint32(w>>32))
			return unsafeconv.UnsafeString(dst)
		}
		// Up to 3 bytes are the first, the middle and the last one, looked up: a word costs more
		// than they do. One byte alone, as the path "/" is, takes one lookup.
		c := s[0]
		if ToLowerTable[c] == c {
			if n == 1 {
				return s
			}
			if m, l := s[n>>1], s[n-1]; ToLowerTable[m] == m && ToLowerTable[l] == l {
				return s
			}
		}
		c, m, l := ToLowerTable[c], ToLowerTable[s[n>>1]], ToLowerTable[s[n-1]]
		dst := make([]byte, n)
		dst[0], dst[n>>1], dst[n-1] = c, m, l
		return unsafeconv.UnsafeString(dst)
	case n > 8*WordLen:
		// Above 64 bytes the scan is a loop, and gives the index itself.
		src := unsafeconv.UnsafeBytes(s)
		first := firstUpperLong(src)
		if first < 0 {
			return s
		}
		return unsafeconv.UnsafeString(ToLowerFrom(src, first))
	case n < 2*WordLen:
		// 8 to 15 bytes are two words that overlap, and are converted as those.
		first, last := swar.Load8(s, 0), swar.Load8(s, n-WordLen)
		if upperMask(first)|upperMask(last) == 0 {
			return s
		}
		first, last = swar.ToLowerWord(first), swar.ToLowerWord(last)
		dst := make([]byte, n)
		binary.LittleEndian.PutUint64(dst, first)
		binary.LittleEndian.PutUint64(dst[n-WordLen:], last)
		return unsafeconv.UnsafeString(dst)
	default:
		// 16 to 64 bytes: the first word alone, as an input in mixed case mostly starts with a
		// letter to convert, and then the others in one branch, the last ones overlapping the
		// first.
		a, b := s[:2*WordLen], s[n-2*WordLen:]
		w0, w1, w2, w3 := swar.Load8(a, 0), swar.Load8(a, 8), swar.Load8(b, 0), swar.Load8(b, 8)
		if n <= 4*WordLen {
			// 16 to 32 bytes are these four words, and are converted as those.
			if upperMask(w0) == 0 && upperMask(w1)|upperMask(w2)|upperMask(w3) == 0 {
				return s
			}
			w0, w1, w2, w3 = swar.ToLowerWord(w0), swar.ToLowerWord(w1), swar.ToLowerWord(w2), swar.ToLowerWord(w3)
			dst := make([]byte, n)
			binary.LittleEndian.PutUint64(dst, w0)
			binary.LittleEndian.PutUint64(dst[WordLen:], w1)
			binary.LittleEndian.PutUint64(dst[n-2*WordLen:], w2)
			binary.LittleEndian.PutUint64(dst[n-WordLen:], w3)
			return unsafeconv.UnsafeString(dst)
		}
		// 33 to 64 bytes: two or four more words from the front, and two more from the back
		// from 49 on. With a letter to convert, the copy starts to convert at the first word
		// that may hold one.
		if upperMask(w0) != 0 {
			return unsafeconv.UnsafeString(ToLowerFrom(unsafeconv.UnsafeBytes(s), 0))
		}
		a = s[:4*WordLen]
		front, back, last := upperMask(w1)|upperMask(swar.Load8(a, 16))|upperMask(swar.Load8(a, 24)), upperMask(w2), upperMask(w3)
		if n > 6*WordLen {
			b = s[n-4*WordLen:]
			back |= upperMask(swar.Load8(b, 0)) | upperMask(swar.Load8(b, 8))
		}
		from := n - WordLen + swar.FirstLane(last) // the first letter itself, if it is in the last word
		switch {
		case front|back|last == 0:
			return s
		case front != 0:
			from = WordLen
		case back != 0:
			from = n - len(b)
		}
		return unsafeconv.UnsafeString(ToLowerFrom(unsafeconv.UnsafeBytes(s), from))
	}
}

// ToLowerBytes is bytes.ToLower.
func ToLowerBytes(s []byte) []byte {
	n := len(s)
	switch {
	case n < WordLen:
		if n == 0 {
			return s
		}
		if n >= 4 {
			// 4 to 7 bytes are one word of two 4-byte windows that overlap, and are converted
			// as that word.
			w := uint64(load4(s, 0)) | uint64(load4(s, n-4))<<32
			if upperMask(w) == 0 {
				return s
			}
			w = swar.ToLowerWord(w)
			dst := make([]byte, n)
			binary.LittleEndian.PutUint32(dst, uint32(w))
			binary.LittleEndian.PutUint32(dst[n-4:], uint32(w>>32))
			return dst
		}
		// Up to 3 bytes are the first, the middle and the last one, looked up: a word costs more
		// than they do. One byte alone, as the path "/" is, takes one lookup.
		c := s[0]
		if ToLowerTable[c] == c {
			if n == 1 {
				return s
			}
			if m, l := s[n>>1], s[n-1]; ToLowerTable[m] == m && ToLowerTable[l] == l {
				return s
			}
		}
		c, m, l := ToLowerTable[c], ToLowerTable[s[n>>1]], ToLowerTable[s[n-1]]
		dst := make([]byte, n)
		dst[0], dst[n>>1], dst[n-1] = c, m, l
		return dst
	case n > 8*WordLen:
		// Above 64 bytes the scan is a loop, and gives the index itself.
		src := s
		first := firstUpperLong(src)
		if first < 0 {
			return s
		}
		return ToLowerFrom(src, first)
	case n < 2*WordLen:
		// 8 to 15 bytes are two words that overlap, and are converted as those.
		first, last := swar.Load8(s, 0), swar.Load8(s, n-WordLen)
		if upperMask(first)|upperMask(last) == 0 {
			return s
		}
		first, last = swar.ToLowerWord(first), swar.ToLowerWord(last)
		dst := make([]byte, n)
		binary.LittleEndian.PutUint64(dst, first)
		binary.LittleEndian.PutUint64(dst[n-WordLen:], last)
		return dst
	default:
		// 16 to 64 bytes: the first word alone, as an input in mixed case mostly starts with a
		// letter to convert, and then the others in one branch, the last ones overlapping the
		// first.
		a, b := s[:2*WordLen], s[n-2*WordLen:]
		w0, w1, w2, w3 := swar.Load8(a, 0), swar.Load8(a, 8), swar.Load8(b, 0), swar.Load8(b, 8)
		if n <= 4*WordLen {
			// 16 to 32 bytes are these four words, and are converted as those.
			if upperMask(w0) == 0 && upperMask(w1)|upperMask(w2)|upperMask(w3) == 0 {
				return s
			}
			w0, w1, w2, w3 = swar.ToLowerWord(w0), swar.ToLowerWord(w1), swar.ToLowerWord(w2), swar.ToLowerWord(w3)
			dst := make([]byte, n)
			binary.LittleEndian.PutUint64(dst, w0)
			binary.LittleEndian.PutUint64(dst[WordLen:], w1)
			binary.LittleEndian.PutUint64(dst[n-2*WordLen:], w2)
			binary.LittleEndian.PutUint64(dst[n-WordLen:], w3)
			return dst
		}
		// 33 to 64 bytes: two or four more words from the front, and two more from the back
		// from 49 on. With a letter to convert, the copy starts to convert at the first word
		// that may hold one.
		if upperMask(w0) != 0 {
			return ToLowerFrom(s, 0)
		}
		a = s[:4*WordLen]
		front, back, last := upperMask(w1)|upperMask(swar.Load8(a, 16))|upperMask(swar.Load8(a, 24)), upperMask(w2), upperMask(w3)
		if n > 6*WordLen {
			b = s[n-4*WordLen:]
			back |= upperMask(swar.Load8(b, 0)) | upperMask(swar.Load8(b, 8))
		}
		from := n - WordLen + swar.FirstLane(last) // the first letter itself, if it is in the last word
		switch {
		case front|back|last == 0:
			return s
		case front != 0:
			from = WordLen
		case back != 0:
			from = n - len(b)
		}
		return ToLowerFrom(s, from)
	}
}

// ToUpperString is strings.ToUpper.
func ToUpperString(s string) string {
	n := len(s)
	switch {
	case n < WordLen:
		if n == 0 {
			return s
		}
		if n >= 4 {
			// 4 to 7 bytes are one word of two 4-byte windows that overlap, and are converted
			// as that word.
			w := uint64(load4(s, 0)) | uint64(load4(s, n-4))<<32
			if lowerMask(w) == 0 {
				return s
			}
			w = swar.ToUpperWord(w)
			dst := make([]byte, n)
			binary.LittleEndian.PutUint32(dst, uint32(w))
			binary.LittleEndian.PutUint32(dst[n-4:], uint32(w>>32))
			return unsafeconv.UnsafeString(dst)
		}
		// Up to 3 bytes are the first, the middle and the last one, looked up: a word costs more
		// than they do. One byte alone, as the path "/" is, takes one lookup.
		c := s[0]
		if ToUpperTable[c] == c {
			if n == 1 {
				return s
			}
			if m, l := s[n>>1], s[n-1]; ToUpperTable[m] == m && ToUpperTable[l] == l {
				return s
			}
		}
		c, m, l := ToUpperTable[c], ToUpperTable[s[n>>1]], ToUpperTable[s[n-1]]
		dst := make([]byte, n)
		dst[0], dst[n>>1], dst[n-1] = c, m, l
		return unsafeconv.UnsafeString(dst)
	case n > 8*WordLen:
		// Above 64 bytes the scan is a loop, and gives the index itself.
		src := unsafeconv.UnsafeBytes(s)
		first := firstLowerLong(src)
		if first < 0 {
			return s
		}
		return unsafeconv.UnsafeString(ToUpperFrom(src, first))
	case n < 2*WordLen:
		// 8 to 15 bytes are two words that overlap, and are converted as those.
		first, last := swar.Load8(s, 0), swar.Load8(s, n-WordLen)
		if lowerMask(first)|lowerMask(last) == 0 {
			return s
		}
		first, last = swar.ToUpperWord(first), swar.ToUpperWord(last)
		dst := make([]byte, n)
		binary.LittleEndian.PutUint64(dst, first)
		binary.LittleEndian.PutUint64(dst[n-WordLen:], last)
		return unsafeconv.UnsafeString(dst)
	default:
		// 16 to 64 bytes: the first word alone, as an input in mixed case mostly starts with a
		// letter to convert, and then the others in one branch, the last ones overlapping the
		// first.
		a, b := s[:2*WordLen], s[n-2*WordLen:]
		w0, w1, w2, w3 := swar.Load8(a, 0), swar.Load8(a, 8), swar.Load8(b, 0), swar.Load8(b, 8)
		if n <= 4*WordLen {
			// 16 to 32 bytes are these four words, and are converted as those.
			if lowerMask(w0) == 0 && lowerMask(w1)|lowerMask(w2)|lowerMask(w3) == 0 {
				return s
			}
			w0, w1, w2, w3 = swar.ToUpperWord(w0), swar.ToUpperWord(w1), swar.ToUpperWord(w2), swar.ToUpperWord(w3)
			dst := make([]byte, n)
			binary.LittleEndian.PutUint64(dst, w0)
			binary.LittleEndian.PutUint64(dst[WordLen:], w1)
			binary.LittleEndian.PutUint64(dst[n-2*WordLen:], w2)
			binary.LittleEndian.PutUint64(dst[n-WordLen:], w3)
			return unsafeconv.UnsafeString(dst)
		}
		// 33 to 64 bytes: two or four more words from the front, and two more from the back
		// from 49 on. With a letter to convert, the copy starts to convert at the first word
		// that may hold one.
		if lowerMask(w0) != 0 {
			return unsafeconv.UnsafeString(ToUpperFrom(unsafeconv.UnsafeBytes(s), 0))
		}
		a = s[:4*WordLen]
		front, back, last := lowerMask(w1)|lowerMask(swar.Load8(a, 16))|lowerMask(swar.Load8(a, 24)), lowerMask(w2), lowerMask(w3)
		if n > 6*WordLen {
			b = s[n-4*WordLen:]
			back |= lowerMask(swar.Load8(b, 0)) | lowerMask(swar.Load8(b, 8))
		}
		from := n - WordLen + swar.FirstLane(last) // the first letter itself, if it is in the last word
		switch {
		case front|back|last == 0:
			return s
		case front != 0:
			from = WordLen
		case back != 0:
			from = n - len(b)
		}
		return unsafeconv.UnsafeString(ToUpperFrom(unsafeconv.UnsafeBytes(s), from))
	}
}

// ToUpperBytes is bytes.ToUpper.
func ToUpperBytes(s []byte) []byte {
	n := len(s)
	switch {
	case n < WordLen:
		if n == 0 {
			return s
		}
		if n >= 4 {
			// 4 to 7 bytes are one word of two 4-byte windows that overlap, and are converted
			// as that word.
			w := uint64(load4(s, 0)) | uint64(load4(s, n-4))<<32
			if lowerMask(w) == 0 {
				return s
			}
			w = swar.ToUpperWord(w)
			dst := make([]byte, n)
			binary.LittleEndian.PutUint32(dst, uint32(w))
			binary.LittleEndian.PutUint32(dst[n-4:], uint32(w>>32))
			return dst
		}
		// Up to 3 bytes are the first, the middle and the last one, looked up: a word costs more
		// than they do. One byte alone, as the path "/" is, takes one lookup.
		c := s[0]
		if ToUpperTable[c] == c {
			if n == 1 {
				return s
			}
			if m, l := s[n>>1], s[n-1]; ToUpperTable[m] == m && ToUpperTable[l] == l {
				return s
			}
		}
		c, m, l := ToUpperTable[c], ToUpperTable[s[n>>1]], ToUpperTable[s[n-1]]
		dst := make([]byte, n)
		dst[0], dst[n>>1], dst[n-1] = c, m, l
		return dst
	case n > 8*WordLen:
		// Above 64 bytes the scan is a loop, and gives the index itself.
		src := s
		first := firstLowerLong(src)
		if first < 0 {
			return s
		}
		return ToUpperFrom(src, first)
	case n < 2*WordLen:
		// 8 to 15 bytes are two words that overlap, and are converted as those.
		first, last := swar.Load8(s, 0), swar.Load8(s, n-WordLen)
		if lowerMask(first)|lowerMask(last) == 0 {
			return s
		}
		first, last = swar.ToUpperWord(first), swar.ToUpperWord(last)
		dst := make([]byte, n)
		binary.LittleEndian.PutUint64(dst, first)
		binary.LittleEndian.PutUint64(dst[n-WordLen:], last)
		return dst
	default:
		// 16 to 64 bytes: the first word alone, as an input in mixed case mostly starts with a
		// letter to convert, and then the others in one branch, the last ones overlapping the
		// first.
		a, b := s[:2*WordLen], s[n-2*WordLen:]
		w0, w1, w2, w3 := swar.Load8(a, 0), swar.Load8(a, 8), swar.Load8(b, 0), swar.Load8(b, 8)
		if n <= 4*WordLen {
			// 16 to 32 bytes are these four words, and are converted as those.
			if lowerMask(w0) == 0 && lowerMask(w1)|lowerMask(w2)|lowerMask(w3) == 0 {
				return s
			}
			w0, w1, w2, w3 = swar.ToUpperWord(w0), swar.ToUpperWord(w1), swar.ToUpperWord(w2), swar.ToUpperWord(w3)
			dst := make([]byte, n)
			binary.LittleEndian.PutUint64(dst, w0)
			binary.LittleEndian.PutUint64(dst[WordLen:], w1)
			binary.LittleEndian.PutUint64(dst[n-2*WordLen:], w2)
			binary.LittleEndian.PutUint64(dst[n-WordLen:], w3)
			return dst
		}
		// 33 to 64 bytes: two or four more words from the front, and two more from the back
		// from 49 on. With a letter to convert, the copy starts to convert at the first word
		// that may hold one.
		if lowerMask(w0) != 0 {
			return ToUpperFrom(s, 0)
		}
		a = s[:4*WordLen]
		front, back, last := lowerMask(w1)|lowerMask(swar.Load8(a, 16))|lowerMask(swar.Load8(a, 24)), lowerMask(w2), lowerMask(w3)
		if n > 6*WordLen {
			b = s[n-4*WordLen:]
			back |= lowerMask(swar.Load8(b, 0)) | lowerMask(swar.Load8(b, 8))
		}
		from := n - WordLen + swar.FirstLane(last) // the first letter itself, if it is in the last word
		switch {
		case front|back|last == 0:
			return s
		case front != 0:
			from = WordLen
		case back != 0:
			from = n - len(b)
		}
		return ToUpperFrom(s, from)
	}
}

// upperMask flags the lanes of w that hold an ASCII upper-case letter.
func upperMask(w uint64) uint64 { return swar.MatchRangeMask(w, 'A', 'Z') }

// lowerMask flags the lanes of w that hold an ASCII lower-case letter.
func lowerMask(w uint64) uint64 { return swar.MatchRangeMask(w, 'a', 'z') }

// load4 assembles s[i:i+4] little-endian; the caller guarantees i+4 <= len(s).
func load4[S ~string | ~[]byte](s S, i int) uint32 {
	w := s[i : i+4]
	return uint32(w[0]) | uint32(w[1])<<8 | uint32(w[2])<<16 | uint32(w[3])<<24
}
