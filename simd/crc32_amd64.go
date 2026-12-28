//go:build amd64

package simd

import (
	"golang.org/x/sys/cpu"
)

// hasCLMUL gates the folding kernel in crc32_amd64.s, which takes PCLMULQDQ and SSE2 and no AVX.
var hasCLMUL = cpu.X86.HasPCLMULQDQ

// crcFold folds p into rest. len(p) is a multiple of 16 and at least crcFoldMinLen.
//
//go:noescape
func crcFold(state uint32, p []byte, folds *crcFolds, rest *[16]byte)
