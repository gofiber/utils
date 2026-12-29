//go:build !amd64 && !arm64

package simd

// hasCopyLowerKernel is constant false here, so the compiler drops the call of copyLowerKernel.
const hasCopyLowerKernel = false

func copyLowerKernel(_, _, _ *byte, _ int, _ byte) uint64 { return 0 }
