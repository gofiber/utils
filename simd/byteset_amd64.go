//go:build amd64

package simd

// byteSetKernel reports whether byteSetScan takes an input of n bytes.
func byteSetKernel(n int) bool {
	return hasAVX2 && n >= 16
}

// byteSetScan returns the index of the first byte of p that is where want says, or -1. len(p) is at
// least 16.
//
//go:noescape
func byteSetScan(p []byte, rows *[32]byte, want uint32) int
