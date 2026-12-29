// Adapted from the coregex project, https://github.com/coregx/coregex
// (package simd), Copyright (c) 2025 Andrey Kolkov and contributors,
// MIT License. See the LICENSE file in this directory for the full text.
// Modified: VEX-encoded register moves to avoid AVX-SSE transition penalties, a
// 4x unrolled 128-byte block loop, an overlapping vector instead of the scalar
// tail, and kernels that locate and count.

//go:build amd64

#include "textflag.h"
#include "block_align_amd64.h"

// A byte is non-ASCII exactly when its high bit is set, and VPMOVMSKB gathers
// 32 of those bits in one instruction. ORing four vectors first keeps the
// answer for all 128 bytes, so a block needs only one VPMOVMSKB.

// func isASCIIAVX2(data []byte) bool
//
// The block loop ORs four 32-byte vectors, whose loads fold into the VPOR
// operands. A 32-byte loop takes the rest, and one overlapping window ends at
// the buffer end. The scalar loop only serves direct calls with under 32 bytes.
TEXT ·isASCIIAVX2(SB), NOSPLIT, $0-25
	// Load parameters
	MOVQ    data_base+0(FP), SI     // SI = data pointer
	MOVQ    data_len+8(FP), DX      // DX = data length

	// Empty data check
	TESTQ   DX, DX
	JZ      all_ascii

	// Calculate end pointer
	LEAQ    (SI)(DX*1), R8          // R8 = SI + length (end pointer)

	CMPQ    DX, $32
	JB      tail_loop               // sub-32 direct call: scalar

	LEAQ    -32(R8), R12            // last valid 32-byte window base
	LEAQ    -128(R8), R11           // last valid 128-byte block base
	CMPQ    SI, R11
	JA      loop32_entry

	BLOCKALIGN
loop128:
	VMOVDQU (SI), Y0
	VPOR    32(SI), Y0, Y0
	VPOR    64(SI), Y0, Y0
	VPOR    96(SI), Y0, Y0
	VPMOVMSKB Y0, AX
	TESTL   AX, AX
	JNZ     found_non_ascii

	ADDQ    $128, SI
	CMPQ    SI, R11
	JBE     loop128

loop32_entry:
	CMPQ    SI, R12
	JA      last32

loop32:
	// Load 32 bytes (unaligned load is safe and fast with AVX2) and
	// extract the high bit of each byte into a 32-bit mask.
	VMOVDQU (SI), Y0
	VPMOVMSKB Y0, AX
	TESTL   AX, AX
	JNZ     found_non_ascii

	ADDQ    $32, SI
	CMPQ    SI, R12
	JBE     loop32

last32:
	// Fewer than 32 bytes remain past SI; retest the final window.
	CMPQ    SI, R8
	JAE     all_ascii
	VMOVDQU (R12), Y0
	VPMOVMSKB Y0, AX
	TESTL   AX, AX
	JNZ     found_non_ascii
	JMP     all_ascii

tail_loop:
	// Load one byte and check high bit
	MOVBLZX (SI), AX                // AX = data[SI] (zero-extended)
	TESTB   $0x80, AL               // Check if high bit is set
	JNZ     found_non_ascii         // If set, non-ASCII found

	// Advance to next byte
	INCQ    SI
	CMPQ    SI, R8                  // Check if reached end
	JB      tail_loop               // Continue if SI < end

all_ascii:
	// All bytes are ASCII
	MOVB    $1, ret+24(FP)          // Return true
	VZEROUPPER                      // Clear upper YMM bits
	RET

found_non_ascii:
	MOVB    $0, ret+24(FP)          // Return false
	VZEROUPPER                      // Clear upper YMM bits
	RET

// func firstNonASCIIAVX2(data []byte) int
//
// The scan of isASCIIAVX2, but the block loop keeps its four vectors live, so that the
// hit path can extract them again in address order and BSF the first non-ASCII byte.
TEXT ·firstNonASCIIAVX2(SB), NOSPLIT, $0-32
	MOVQ    data_base+0(FP), SI
	MOVQ    data_len+8(FP), DX

	TESTQ   DX, DX
	JZ      fna_not_found

	MOVQ    SI, DI                  // DI = data start (preserved)
	LEAQ    (SI)(DX*1), R8

	CMPQ    DX, $32
	JB      fna_tail_loop           // sub-32 direct call: scalar

	LEAQ    -32(R8), R12
	LEAQ    -128(R8), R11
	CMPQ    SI, R11
	JA      fna_loop32_entry

	BLOCKALIGN
fna_loop128:
	VMOVDQU (SI), Y0
	VMOVDQU 32(SI), Y1
	VMOVDQU 64(SI), Y2
	VMOVDQU 96(SI), Y3
	VPOR    Y0, Y1, Y4
	VPOR    Y2, Y3, Y5
	VPOR    Y4, Y5, Y4
	VPMOVMSKB Y4, CX
	TESTL   CX, CX
	JNZ     fna_found_in_block

	ADDQ    $128, SI
	CMPQ    SI, R11
	JBE     fna_loop128

fna_loop32_entry:
	CMPQ    SI, R12
	JA      fna_last32

fna_loop32:
	VMOVDQU (SI), Y0
	VPMOVMSKB Y0, CX
	TESTL   CX, CX
	JNZ     fna_found_in_vector

	ADDQ    $32, SI
	CMPQ    SI, R12
	JBE     fna_loop32

fna_last32:
	// Fewer than 32 bytes remain past SI; rescan the final window. Lanes
	// before SI are known ASCII, so the first set lane falls in the new
	// bytes.
	CMPQ    SI, R8
	JAE     fna_not_found
	MOVQ    R12, SI
	VMOVDQU (SI), Y0
	VPMOVMSKB Y0, CX
	TESTL   CX, CX
	JNZ     fna_found_in_vector
	JMP     fna_not_found

fna_tail_loop:
	MOVBLZX (SI), AX
	TESTB   $0x80, AL
	JNZ     fna_found_scalar
	INCQ    SI
	CMPQ    SI, R8
	JB      fna_tail_loop

fna_not_found:
	MOVQ    $-1, AX
	MOVQ    AX, ret+24(FP)
	VZEROUPPER
	RET

fna_found_in_block:
	VPMOVMSKB Y0, CX
	TESTL   CX, CX
	JNZ     fna_found_in_vector
	ADDQ    $32, SI
	VPMOVMSKB Y1, CX
	TESTL   CX, CX
	JNZ     fna_found_in_vector
	ADDQ    $32, SI
	VPMOVMSKB Y2, CX
	TESTL   CX, CX
	JNZ     fna_found_in_vector
	ADDQ    $32, SI
	VPMOVMSKB Y3, CX

fna_found_in_vector:
	BSFL    CX, CX
	SUBQ    DI, SI
	ADDQ    SI, CX
	MOVQ    CX, ret+24(FP)
	VZEROUPPER
	RET

fna_found_scalar:
	SUBQ    DI, SI
	MOVQ    SI, ret+24(FP)
	VZEROUPPER
	RET

// func countNonASCIIAVX2(data []byte) int
//
// Counting cannot finish with an overlapping window, because the rescanned
// bytes would count twice. The vector loops stop at the last whole vector and a
// branch-free byte loop takes the remaining 0-31 bytes.
//
// The block loop counts in vector byte lanes. A signed compare against zero
// turns each non-ASCII byte into 0xFF, and subtracting that lane from an
// accumulator adds one. Extracting and population-counting four masks per block
// would hold it to about half the throughput of the ASCII scans, because only
// one port runs VPMOVMSKB. Two accumulators alternate.
//
// A byte lane holds up to 255 and gains at most two per block, so both
// accumulators are flushed every 127 blocks, with VPSADBW into four 64-bit
// lanes. Reducing those to one scalar takes ten cycles, which 1-3 vectors
// cannot amortize, so vectors outside a block are extracted and
// population-counted instead. Each POPCNT writes the register its VPMOVMSKB
// just wrote, which avoids the false dependency on its destination.

// FLUSH folds the two byte accumulators Y4 and Y5 into the 64-bit lane
// totals in Y8 and clears them. Y7 is the zero vector; Y0 and Y1 are
// scratch.
#define FLUSH \
	VPSADBW Y7, Y4, Y0; \
	VPSADBW Y7, Y5, Y1; \
	VPADDQ  Y0, Y8, Y8; \
	VPADDQ  Y1, Y8, Y8; \
	VPXOR   Y4, Y4, Y4; \
	VPXOR   Y5, Y5, Y5

TEXT ·countNonASCIIAVX2(SB), NOSPLIT, $0-32
	MOVQ    data_base+0(FP), SI
	MOVQ    data_len+8(FP), DX

	XORQ    R9, R9                  // R9 = block loop total
	XORQ    R10, R10                // R10 = remainder total (kept apart so
	                                // the remainder need not wait for the
	                                // vector reduction)

	TESTQ   DX, DX
	JZ      cna_done

	LEAQ    (SI)(DX*1), R8          // R8 = end pointer
	CMPQ    DX, $32
	JB      cna_tail                // no whole vector: byte loop only

	LEAQ    -32(R8), R12            // last valid 32-byte window base
	LEAQ    -128(R8), R11           // last valid 128-byte block base
	CMPQ    SI, R11
	JA      cna_loop32_entry        // no whole block: extract and count

	VPXOR   Y7, Y7, Y7              // Y7 = zero (compare and SAD operand)
	VPXOR   Y4, Y4, Y4              // Y4 = byte accumulator A
	VPXOR   Y5, Y5, Y5              // Y5 = byte accumulator B
	VPXOR   Y8, Y8, Y8              // Y8 = 64-bit lane totals
	MOVQ    $127, R13               // blocks until a byte lane could overflow

	// This loop carries a third fused pair, the DECQ/JZ flush countdown,
	// which at BLOCKALIGN's offset would straddle a window boundary; see
	// block_align_amd64.h.
	BLOCKALIGN_LONG
cna_loop128:
	// 0 > byte is exactly "high bit set"; the compares read their data
	// operand from memory.
	VPCMPGTB (SI), Y7, Y0
	VPCMPGTB 32(SI), Y7, Y1
	VPCMPGTB 64(SI), Y7, Y2
	VPCMPGTB 96(SI), Y7, Y3
	VPSUBB  Y0, Y4, Y4              // lane -= 0xFF, i.e. += 1 where non-ASCII
	VPSUBB  Y1, Y5, Y5
	VPSUBB  Y2, Y4, Y4
	VPSUBB  Y3, Y5, Y5

	ADDQ    $128, SI
	DECQ    R13
	JZ      cna_flush

cna_loop128_next:
	CMPQ    SI, R11
	JBE     cna_loop128
	JMP     cna_block_done

cna_flush:
	FLUSH
	MOVQ    $127, R13
	JMP     cna_loop128_next

cna_block_done:
	// Fold the accumulators into the lane totals and the four totals into
	// one scalar: high half onto low, then the high 64-bit lane onto the
	// low one.
	VPSADBW Y7, Y4, Y0
	VPSADBW Y7, Y5, Y1
	VPADDQ  Y0, Y8, Y8
	VPADDQ  Y1, Y8, Y8
	VEXTRACTI128 $1, Y8, X0
	VPADDQ  X0, X8, X8
	VPSRLDQ $8, X8, X0
	VPADDQ  X0, X8, X8
	VMOVQ   X8, R9

cna_loop32_entry:
	CMPQ    SI, R12
	JA      cna_tail

cna_loop32:
	VMOVDQU (SI), Y0
	VPMOVMSKB Y0, AX
	POPCNTL AX, AX
	ADDQ    AX, R10
	ADDQ    $32, SI
	CMPQ    SI, R12
	JBE     cna_loop32

cna_tail:
	// 0-31 bytes left. Shifting the byte down to its high bit turns the
	// test into an add, so the loop carries no data-dependent branch.
	CMPQ    SI, R8
	JAE     cna_done
	MOVBLZX (SI), AX
	SHRL    $7, AX
	ADDQ    AX, R10
	INCQ    SI
	JMP     cna_tail

cna_done:
	ADDQ    R10, R9
	MOVQ    R9, ret+24(FP)
	VZEROUPPER
	RET
