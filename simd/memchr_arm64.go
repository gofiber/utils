//go:build arm64

package simd

// NEON kernels in memchr_arm64.s. Unlike the AVX2 ones, they do not take short input: a
// haystack needs MinLen bytes, or MinLen+offset for the pair scan.
//
//go:noescape
func memchr2NEON(haystack []byte, needle1, needle2 byte) int

//go:noescape
func memchr3NEON(haystack []byte, needle1, needle2, needle3 byte) int

//go:noescape
func memchrPairNEON(haystack []byte, byte1, byte2 byte, offset int) int

func memchr2Impl(haystack []byte, needle1, needle2 byte) int {
	if len(haystack) >= MinLen {
		return memchr2NEON(haystack, needle1, needle2)
	}
	return memchr2Generic(haystack, needle1, needle2)
}

func memchr3Impl(haystack []byte, needle1, needle2, needle3 byte) int {
	if len(haystack) >= MinLen {
		return memchr3NEON(haystack, needle1, needle2, needle3)
	}
	return memchr3Generic(haystack, needle1, needle2, needle3)
}

// memchrPairImpl: the caller guarantees offset >= 1 and len(haystack) > offset.
func memchrPairImpl(haystack []byte, byte1, byte2 byte, offset int) int {
	if len(haystack)-offset >= MinLen {
		return memchrPairNEON(haystack, byte1, byte2, offset)
	}
	return memchrPairGeneric(haystack, byte1, byte2, offset)
}
