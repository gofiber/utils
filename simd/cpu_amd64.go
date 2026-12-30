//go:build amd64

package simd

import (
	"golang.org/x/sys/cpu"
)

// hasAVX2 enables every AVX2 kernel in this package. golang.org/x/sys/cpu
// checks both the CPU and the OS support for saving the YMM registers.
var hasAVX2 = cpu.X86.HasAVX2

// hasPOPCNT guards countNonASCIIAVX2, the one kernel with an instruction
// outside AVX/AVX2. Every AVX2 CPU has POPCNT, but a hypervisor can mask the
// two separately, and running it then would raise SIGILL.
var hasPOPCNT = cpu.X86.HasPOPCNT
