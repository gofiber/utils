//go:build amd64

package simd

// hasCopyLowerKernel is constant: the kernel keeps to SSE2, which every amd64 CPU has.
const hasCopyLowerKernel = true

// copyLowerKernel is CopyLowerMask for n > 0 bytes, 4 to 64 of them without a loop. A length that is no whole number of
// steps takes a last step that overlaps the one before it. Its bytes are stored ahead of the first ones, which callers
// read first: a load that has to collect its bytes from two stores waits until both are in the cache, which took 6 ns
// where the call takes 4.
//
//go:noescape
func copyLowerKernel(dst, lower, src *byte, n int, c byte) uint64
