//go:build arm64

package simd

// hasCopyLowerKernel is constant: every arm64 CPU has NEON.
const hasCopyLowerKernel = true

// copyLowerKernel is CopyLowerMask for n > 0 bytes, with no loop for 4 to 64 of them. As on amd64, the last bytes
// are stored before the first ones, which overlap them.
//
//go:noescape
func copyLowerKernel(dst, lower, src *byte, n int, c byte) uint64
