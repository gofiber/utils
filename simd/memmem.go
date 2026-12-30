// Adapted from the coregex project, https://github.com/coregx/coregex
// (package simd), Copyright (c) 2025 Andrey Kolkov and contributors,
// MIT License. See the LICENSE file in this directory for the full text.

package simd

import (
	"bytes"
)

// memmemMinPairedHaystack is the haystack size from which Memmem uses the paired
// prefilter. Up to 64 bytes, bytes.Index has a brute-force vector kernel that is
// level with it (see Benchmark_Memmem_Prefilter). From 65 bytes it switches to a
// loop anchored on the needle's first byte, which the paired scan beats.
const memmemMinPairedHaystack = 65

// memmemMinSingleHaystack is the same threshold for the single rare-byte scan.
// That scan is less selective and its verification is longer, so it needs more
// haystack to pay off. 128 keeps a conservative margin over the sizes where it
// trails bytes.Index in Benchmark_Memmem_Prefilter.
const memmemMinSingleHaystack = 128

// memmemMaxPairNeedle is the needle length up to which the paired-byte prefilter
// beats a single rare-byte scan. Short needles produce frequent single-byte
// false positives, and verifying those costs more than checking a second byte.
const memmemMaxPairNeedle = 6

// memmemMaxMisses caps the failed candidate verifications before the search
// goes to bytes.Index. It keeps a pathological input (rare byte everywhere,
// long almost-matching needle) at O(n+m) plus a constant, where it would cost
// O(len(haystack) * len(needle)).
const memmemMaxMisses = 16

// Memmem returns the index of the first occurrence of needle in haystack, or -1 if
// needle is not present. An empty needle matches at index 0, mirroring bytes.Index.
//
// On amd64 with AVX2, it scans for the needle's rarest bytes (per ByteRank) and
// verifies only the candidates, which typically beats bytes.Index by a wide margin
// on large inputs. Short haystacks, and searches with too many failed candidates,
// go to bytes.Index, so the worst case stays within a constant of its O(n+m).
func Memmem(haystack, needle []byte) int {
	needleLen := len(needle)
	if needleLen == 0 {
		return 0
	}
	if len(haystack) < needleLen {
		return -1
	}
	if needleLen == 1 {
		return bytes.IndexByte(haystack, needle[0])
	}
	if !hasAVX2 || len(haystack) < memmemMinPairedHaystack {
		return bytes.Index(haystack, needle)
	}

	var info RareByteInfo
	pairable := needleLen <= memmemMaxPairNeedle
	if pairable {
		info = SelectRareBytes(needle)
		// Distinct byte values imply distinct indices, so Byte1 != Byte2
		// alone guarantees the offset MemchrPair needs is >= 1.
		if info.Byte1 != info.Byte2 {
			return memmemPaired(haystack, needle, info)
		}
	}
	if len(haystack) < memmemMinSingleHaystack {
		return bytes.Index(haystack, needle)
	}
	if !pairable {
		info = SelectRareBytes(needle)
	}
	return memmemSingle(haystack, needle, info.Byte1, info.Index1)
}

// memmemPaired scans with MemchrPair for the needle's two rarest bytes at their
// exact relative distance and verifies each candidate. If too many fail,
// memmemFallback finishes the search.
func memmemPaired(haystack, needle []byte, info RareByteInfo) int {
	byte1, idx1 := info.Byte1, info.Index1
	byte2, idx2 := info.Byte2, info.Index2
	if idx1 > idx2 {
		byte1, byte2 = byte2, byte1
		idx1, idx2 = idx2, idx1
	}
	offset := idx2 - idx1

	misses := 0
	for start := 0; ; {
		cand := MemchrPair(haystack[start:], byte1, byte2, offset)
		if cand == -1 {
			return -1
		}
		// cand is the position of byte1; the needle would start idx1 earlier.
		pos := start + cand - idx1
		if pos >= 0 && pos+len(needle) <= len(haystack) &&
			bytes.Equal(haystack[pos:pos+len(needle)], needle) {
			return pos
		}
		start += cand + 1
		if misses++; misses >= memmemMaxMisses {
			return memmemFallback(haystack, needle, start, idx1)
		}
	}
}

// memmemSingle scans for the needle's rarest byte and verifies each candidate.
// For longer needles that byte alone is selective enough. Like memmemPaired, it
// hands persistent misses to memmemFallback.
func memmemSingle(haystack, needle []byte, rareByte byte, rareIdx int) int {
	misses := 0
	for start := 0; ; {
		cand := bytes.IndexByte(haystack[start:], rareByte)
		if cand == -1 {
			return -1
		}
		pos := start + cand - rareIdx
		if pos >= 0 && pos+len(needle) <= len(haystack) &&
			bytes.Equal(haystack[pos:pos+len(needle)], needle) {
			return pos
		}
		start += cand + 1
		if misses++; misses >= memmemMaxMisses {
			return memmemFallback(haystack, needle, start, rareIdx)
		}
	}
}

// memmemFallback finishes a prefiltered search with bytes.Index once the
// candidate loops have used up their misses. Every anchor before start has been
// checked, and a remaining match has its anchor byte at anchorIdx, so it starts
// at or after start-anchorIdx. The subtraction is only a precaution: anchorIdx
// is the anchor byte's first occurrence in the needle, so no match can start
// before start itself.
func memmemFallback(haystack, needle []byte, start, anchorIdx int) int {
	from := max(start-anchorIdx, 0)
	if pos := bytes.Index(haystack[from:], needle); pos >= 0 {
		return from + pos
	}
	return -1
}
