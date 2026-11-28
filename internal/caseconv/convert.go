package caseconv

import (
	"github.com/gofiber/utils/v2/internal/unsafeconv"
	"github.com/gofiber/utils/v2/swar"
)

// ToLower returns s with its ASCII upper-case letters in lower case: s itself if it has none,
// and else a copy that is not written again, so that it may be a string. The string and the byte
// slice converters are this one body, which they forward to.
func ToLower[S ~string | ~[]byte](s S) S {
	// Up to 64 bytes, as a path, a host or most header values have, and most often nothing to
	// convert: the words, the last ones overlapping the first, are tested in one branch. From 16
	// bytes on the first word has a branch of its own, as an input in mixed case mostly starts
	// with a letter to convert.
	n := len(s)
	upper := func(w S, i int) uint64 { return swar.MatchRangeMask(swar.Load8(w, i), 'A', 'Z') }
	var hits uint64
	switch {
	case n < WordLen:
		switch {
		case n >= 4:
			hits = swar.MatchRangeMask(uint64(load4(s, 0))|uint64(load4(s, n-4))<<32, 'A', 'Z')
		case n > 0:
			// 1..3 bytes: the first, the middle and the last one cover them all.
			hits = swar.MatchRangeMask(uint64(s[0])|uint64(s[n>>1])<<8|uint64(s[n-1])<<16, 'A', 'Z')
		default:
			return s
		}
	case n < 2*WordLen:
		hits = upper(s, 0) | upper(s[n-WordLen:], 0)
	case n <= 4*WordLen:
		a, b := s[:2*WordLen], s[n-2*WordLen:]
		if hits = upper(a, 0); hits == 0 {
			hits = upper(a, 8) | upper(b, 0) | upper(b, 8)
		}
	case n <= 8*WordLen:
		a, b := s[:4*WordLen], s[n-4*WordLen:]
		if hits = upper(a, 0); hits == 0 {
			hits = upper(a, 8) | upper(a, 16) | upper(a, 24) | upper(b, 0) | upper(b, 8) | upper(b, 16) | upper(b, 24)
		}
	default:
		src := unsafeconv.Bytes(s) // only read
		first := FirstUpperIndex(src)
		if first < 0 {
			return s
		}
		return unsafeconv.Seq[S](ToLowerFrom(src, first))
	}
	if hits == 0 {
		return s
	}
	if n >= WordLen {
		return unsafeconv.Seq[S](ToLowerFrom(unsafeconv.Bytes(s), 0))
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
	var hits uint64
	switch {
	case n < WordLen:
		switch {
		case n >= 4:
			hits = swar.MatchRangeMask(uint64(load4(s, 0))|uint64(load4(s, n-4))<<32, 'a', 'z')
		case n > 0:
			// 1..3 bytes: the first, the middle and the last one cover them all.
			hits = swar.MatchRangeMask(uint64(s[0])|uint64(s[n>>1])<<8|uint64(s[n-1])<<16, 'a', 'z')
		default:
			return s
		}
	case n < 2*WordLen:
		hits = lower(s, 0) | lower(s[n-WordLen:], 0)
	case n <= 4*WordLen:
		a, b := s[:2*WordLen], s[n-2*WordLen:]
		if hits = lower(a, 0); hits == 0 {
			hits = lower(a, 8) | lower(b, 0) | lower(b, 8)
		}
	case n <= 8*WordLen:
		a, b := s[:4*WordLen], s[n-4*WordLen:]
		if hits = lower(a, 0); hits == 0 {
			hits = lower(a, 8) | lower(a, 16) | lower(a, 24) | lower(b, 0) | lower(b, 8) | lower(b, 16) | lower(b, 24)
		}
	default:
		src := unsafeconv.Bytes(s) // only read
		first := FirstLowerIndex(src)
		if first < 0 {
			return s
		}
		return unsafeconv.Seq[S](ToUpperFrom(src, first))
	}
	if hits == 0 {
		return s
	}
	if n >= WordLen {
		return unsafeconv.Seq[S](ToUpperFrom(unsafeconv.Bytes(s), 0))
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
