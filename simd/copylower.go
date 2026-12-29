package simd

import (
	"github.com/gofiber/utils/v2/swar"
)

// CopyLowerMask copies src to dst, writes it to lower with its ASCII letters in lower case, and returns where c occurs
// in the first 64 bytes of src: bit i is set if src[i] == c. One pass gives a router the path it keeps, the form it
// matches, and the slashes to cut both at.
//
// It panics if dst or lower is shorter than src. dst may overlap src if it starts at the same address or a
// lower one; lower must overlap neither. amd64 and arm64 have kernels that run on every CPU of the architecture
// and take any length.
func CopyLowerMask(dst, lower, src []byte, c byte) uint64 {
	n := len(src)
	if n > 0 {
		_, _ = dst[n-1], lower[n-1] // their length, not their capacity
	}
	if !hasCopyLowerKernel || n == 0 {
		return copyLowerMaskGeneric(dst, lower, src, c)
	}
	return copyLowerKernel(&dst[0], &lower[0], &src[0], n, c)
}

// copyLowerMaskGeneric is CopyLowerMask a word at a time.
func copyLowerMaskGeneric(dst, lower, src []byte, c byte) uint64 {
	n := len(src)
	var mask uint64
	if n < swar.WordLen {
		for i, b := range src {
			dst[i] = b
			if b == c {
				mask |= 1 << uint(i)
			}
			if b-'A' <= 'Z'-'A' {
				b |= 0x20
			}
			lower[i] = b
		}
		return mask
	}
	// The last word overlaps the one before it. It is loaded first, because the loop may overwrite it when dst overlaps
	// src. It is stored to lower first for a caller that reads lower from the front: see copyLowerKernel.
	end := n - swar.WordLen
	last := swar.Load8(src, end)
	swar.Store8(lower, end, swar.ToLowerWord(last))
	for i := 0; i <= end; i += swar.WordLen {
		w := swar.Load8(src, i)
		swar.Store8(dst, i, w)
		swar.Store8(lower, i, swar.ToLowerWord(w))
		mask |= laneBits(swar.MatchByteMask(w, c)) << uint(i) // nothing is left past 63
	}
	swar.Store8(dst, end, last)
	return mask | laneBits(swar.MatchByteMask(last, c))<<uint(end)
}

// laneBits gathers the 0x80 markers of the eight lanes of m in the low eight bits, lane 0 first.
func laneBits(m uint64) uint64 {
	// Bit 8i+7 times 2^(49-7i) is bit 56+i. The other products end up below bit 56 or past the word, no two in one place.
	return m * 0x0002040810204081 >> 56
}
