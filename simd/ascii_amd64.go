// Adapted from the coregex project, https://github.com/coregx/coregex
// (package simd), Copyright (c) 2025 Andrey Kolkov and contributors,
// MIT License. See the LICENSE file in this directory for the full text.

//go:build amd64

package simd

// The ASCII kernels are in ascii_amd64.s. They take any length: each one bounds
// its own vector loops and finishes short remainders itself.
//
//go:noescape
func isASCIIAVX2(data []byte) bool

//go:noescape
func firstNonASCIIAVX2(data []byte) int

//go:noescape
func countNonASCIIAVX2(data []byte) int

// isASCIIImpl dispatches to the AVX2 kernel for inputs large enough to amortize
// the vector setup; smaller inputs and pre-AVX2 CPUs take the SWAR path.
func isASCIIImpl(data []byte) bool {
	if hasAVX2 && len(data) >= MinLen {
		return isASCIIAVX2(data)
	}
	return isASCIIGeneric(data)
}

// firstNonASCIIImpl dispatches like isASCIIImpl.
func firstNonASCIIImpl(data []byte) int {
	if hasAVX2 && len(data) >= MinLen {
		return firstNonASCIIAVX2(data)
	}
	return firstNonASCIIGeneric(data)
}

// countNonASCIIImpl dispatches like isASCIIImpl, plus the POPCNT check its kernel
// needs. The kernel counts its own remainder, because a second call for it would
// put this scan behind its own fallback at MinLen (11.3ns vs 8.8ns at 32B).
func countNonASCIIImpl(data []byte) int {
	if hasAVX2 && hasPOPCNT && len(data) >= MinLen {
		return countNonASCIIAVX2(data)
	}
	return countNonASCIIGeneric(data)
}
