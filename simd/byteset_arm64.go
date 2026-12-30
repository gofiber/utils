//go:build arm64

package simd

// byteSetKernel reports whether byteSetScan takes an input of n bytes.
func byteSetKernel(n int) bool {
	return n >= 8
}

// byteSetScan, in memchr_arm64.s, returns the index of the first byte of p that is inside or
// outside the set, as want says, or -1. len(p) is at least 8.
//
//go:noescape
func byteSetScan(p []byte, rows *[32]byte, want uint32) int
