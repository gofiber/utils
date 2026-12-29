//go:build arm64

package simd

import (
	"golang.org/x/sys/cpu"
)

// hasCLMUL enables the folding kernel in crc32_arm64.s.
var hasCLMUL = cpu.ARM64.HasPMULL

// crcFold folds p into rest. len(p) is a multiple of 16 and at least crcFoldMinLen.
//
//go:noescape
func crcFold(state uint32, p []byte, folds *crcFolds, rest *[16]byte)
