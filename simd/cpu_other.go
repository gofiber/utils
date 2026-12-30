//go:build !amd64

package simd

// hasAVX2 is constant false off amd64, so the compiler drops the accelerated branches entirely.
const hasAVX2 = false
