//go:build amd64

package simd

// hasCopyLowerKernel is constant, because the kernel only needs SSE2, which every amd64 CPU has.
const hasCopyLowerKernel = true

// copyLowerKernel is CopyLowerMask for n > 0 bytes, with no loop for 4 to 64 of them. The last step overlaps the one
// before it and is stored first, because callers read the first bytes first. A load that collects its bytes from two
// recent stores has to wait for both, which took 6 ns where the call takes 4.
//
//go:noescape
func copyLowerKernel(dst, lower, src *byte, n int, c byte) uint64
