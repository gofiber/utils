//go:build !amd64 && !arm64

package simd

// hasCLMUL is constant false here, so the compiler drops the call of crcFold.
const hasCLMUL = false

func crcFold(uint32, []byte, *crcFolds, *[16]byte) {}
