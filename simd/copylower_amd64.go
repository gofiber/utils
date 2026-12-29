//go:build amd64

package simd

// hasCopyLowerKernel is constant, because the kernel only needs SSE2, which every amd64 CPU has.
const hasCopyLowerKernel = true

// copyLowerKernel is CopyLowerMask for n > 0 bytes, with no loop for 4 to 64 of them. If n is not a whole number of
// steps, the last step overlaps the one before it. Its bytes are stored before the first ones, because callers read the
// first ones first, and a load that has to collect its bytes from two stores waits until both are in the cache. That
// wait took 6 ns where the call takes 4.
//
//go:noescape
func copyLowerKernel(dst, lower, src *byte, n int, c byte) uint64
