package caseconv

import (
	"github.com/gofiber/utils/v2/internal/unsafeconv"
	"github.com/gofiber/utils/v2/swar"
)

// ToLower returns s with its ASCII upper-case letters in lower case: s itself if it has none,
// and else a copy that is not written again, so that it may be a string. The string and the byte
// slice converters are this one body, which they forward to.
//
// Up to 64 bytes, as a path, a host or most header values have, and most often nothing to
// convert: the words, the last ones overlapping the first, are tested in one branch. From 16
// bytes on the first word has a branch of its own, as an input in mixed case mostly starts with
// a letter to convert.
func ToLower[S ~string | ~[]byte](s S) S {
	n := len(s)
	upper := func(w S, i int) uint64 { return swar.MatchRangeMask(swar.Load8(w, i), 'A', 'Z') }
	// from is where the copy starts to convert: a word that holds the first letter to convert,
	// or one before it.
	from := 0
	switch {
	case n < WordLen:
		if n >= 4 {
			// 4 to 7 bytes are one word of two 4-byte windows that overlap.
			if swar.MatchRangeMask(uint64(load4(s, 0))|uint64(load4(s, n-4))<<32, 'A', 'Z') == 0 {
				return s
			}
			break
		}
		// Up to 3 bytes are the first, the middle and the last one, looked up: a word costs more
		// than they do. One byte alone, as the path "/" is, takes one lookup.
		if n == 0 {
			return s
		}
		if c := s[0]; ToLowerTable[c] == c {
			if n == 1 {
				return s
			}
			if m, l := s[n>>1], s[n-1]; ToLowerTable[m] == m && ToLowerTable[l] == l {
				return s
			}
		}
	case n > 8*WordLen:
		// Above 64 bytes the scan is a loop, and gives the index itself.
		src := unsafeconv.Bytes(s) // only read
		first := FirstUpperIndex(src)
		if first < 0 {
			return s
		}
		return unsafeconv.Seq[S](ToLowerFrom(src, first))
	case n < 2*WordLen:
		if upper(s, 0)|upper(s[n-WordLen:], 0) == 0 {
			return s
		}
	default:
		// 16 to 64 bytes: the first word alone, then in one branch up to three more from the
		// front and two or four from the back, which overlap the front ones.
		a, b := s[:2*WordLen], s[n-2*WordLen:]
		if upper(a, 0) != 0 {
			break
		}
		front, back, last := upper(a, 8), upper(b, 0), upper(b, 8)
		if n > 4*WordLen {
			a = s[:4*WordLen]
			front |= upper(a, 16) | upper(a, 24)
			if n > 6*WordLen {
				b = s[n-4*WordLen:]
				back |= upper(b, 0) | upper(b, 8)
			}
		}
		switch {
		case front|back|last == 0:
			return s
		case front != 0:
			from = WordLen
		case back != 0:
			from = n - len(b)
		default:
			from = n - WordLen
		}
	}
	if n >= WordLen {
		return unsafeconv.Seq[S](ToLowerFrom(unsafeconv.Bytes(s), from))
	}
	dst := make([]byte, n)
	for i := range n {
		dst[i] = ToLowerTable[s[i]]
	}
	return unsafeconv.Seq[S](dst)
}

// ToUpper mirrors ToLower.
func ToUpper[S ~string | ~[]byte](s S) S {
	n := len(s)
	lower := func(w S, i int) uint64 { return swar.MatchRangeMask(swar.Load8(w, i), 'a', 'z') }
	// from is where the copy starts to convert: a word that holds the first letter to convert,
	// or one before it.
	from := 0
	switch {
	case n < WordLen:
		if n >= 4 {
			// 4 to 7 bytes are one word of two 4-byte windows that overlap.
			if swar.MatchRangeMask(uint64(load4(s, 0))|uint64(load4(s, n-4))<<32, 'a', 'z') == 0 {
				return s
			}
			break
		}
		// Up to 3 bytes are the first, the middle and the last one, looked up: a word costs more
		// than they do. One byte alone, as the path "/" is, takes one lookup.
		if n == 0 {
			return s
		}
		if c := s[0]; ToUpperTable[c] == c {
			if n == 1 {
				return s
			}
			if m, l := s[n>>1], s[n-1]; ToUpperTable[m] == m && ToUpperTable[l] == l {
				return s
			}
		}
	case n > 8*WordLen:
		// Above 64 bytes the scan is a loop, and gives the index itself.
		src := unsafeconv.Bytes(s) // only read
		first := FirstLowerIndex(src)
		if first < 0 {
			return s
		}
		return unsafeconv.Seq[S](ToUpperFrom(src, first))
	case n < 2*WordLen:
		if lower(s, 0)|lower(s[n-WordLen:], 0) == 0 {
			return s
		}
	default:
		// 16 to 64 bytes: the first word alone, then in one branch up to three more from the
		// front and two or four from the back, which overlap the front ones.
		a, b := s[:2*WordLen], s[n-2*WordLen:]
		if lower(a, 0) != 0 {
			break
		}
		front, back, last := lower(a, 8), lower(b, 0), lower(b, 8)
		if n > 4*WordLen {
			a = s[:4*WordLen]
			front |= lower(a, 16) | lower(a, 24)
			if n > 6*WordLen {
				b = s[n-4*WordLen:]
				back |= lower(b, 0) | lower(b, 8)
			}
		}
		switch {
		case front|back|last == 0:
			return s
		case front != 0:
			from = WordLen
		case back != 0:
			from = n - len(b)
		default:
			from = n - WordLen
		}
	}
	if n >= WordLen {
		return unsafeconv.Seq[S](ToUpperFrom(unsafeconv.Bytes(s), from))
	}
	dst := make([]byte, n)
	for i := range n {
		dst[i] = ToUpperTable[s[i]]
	}
	return unsafeconv.Seq[S](dst)
}

// load4 assembles s[i:i+4] little-endian; the caller guarantees i+4 <= len(s).
func load4[S ~string | ~[]byte](s S, i int) uint32 {
	w := s[i : i+4]
	return uint32(w[0]) | uint32(w[1])<<8 | uint32(w[2])<<16 | uint32(w[3])<<24
}
