//go:build amd64

package simd

import (
	"golang.org/x/sys/cpu"
)

// hasAVX2 enables every AVX2 kernel in this package. golang.org/x/sys/cpu
// checks both the CPU capability and OS support for saving the YMM register
// state. The value is read once at init, so the per-call dispatch is a single
// predictable branch.
var hasAVX2 = cpu.X86.HasAVX2

// hasPOPCNT enables countNonASCIIAVX2, the one kernel that needs an instruction
// outside AVX/AVX2: its remainder loop turns a vector's high-bit mask into a
// lane count with POPCNT. That instruction has its own CPUID bit (01H:ECX[23]),
// independent of AVX2's. Every shipping AVX2 part has it, but a hypervisor can
// mask the two separately, and running POPCNT without it would raise SIGILL. So
// the count dispatch checks both and takes the SWAR path if either is missing.
var hasPOPCNT = cpu.X86.HasPOPCNT
