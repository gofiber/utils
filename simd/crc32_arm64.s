//go:build arm64

#include "textflag.h"

// The algorithm of crc32_amd64.s, with PMULL for PCLMULQDQ.

// FOLD moves the block in acc forward by the distance that k stands for and adds next, the block at
// that place. t is scratch.
#define FOLD(k, acc, next, t) \
	VPMULL  k.D1, acc.D1, t.Q1      \
	VPMULL2 k.D2, acc.D2, acc.Q1    \
	VEOR    t.B16, acc.B16, acc.B16 \
	VEOR    next.B16, acc.B16, acc.B16

// func crcFold(state uint32, p []byte, folds *crcFolds, rest *[16]byte)
TEXT ·crcFold(SB), NOSPLIT|NOFRAME, $0-48
	MOVWU state+0(FP), R0
	MOVD  p_base+8(FP), R1
	MOVD  p_len+16(FP), R2
	MOVD  folds+32(FP), R3
	MOVD  rest+40(FP), R4
	ADD   R1, R2             // end of p
	SUB   $64, R2, R5        // last start of four blocks
	VLD1  (R3), [V12.B16, V13.B16] // far, near

	VLD1.P 64(R1), [V1.B16, V2.B16, V3.B16, V4.B16]
	VEOR   V0.B16, V0.B16, V0.B16
	VMOV   R0, V0.S[0]
	VEOR   V0.B16, V1.B16, V1.B16
	CMP    R5, R1
	BHI    join

loop64:
	VLD1.P 64(R1), [V5.B16, V6.B16, V7.B16, V8.B16]
	FOLD(V12, V1, V5, V9)
	FOLD(V12, V2, V6, V10)
	FOLD(V12, V3, V7, V11)
	FOLD(V12, V4, V8, V9)
	CMP    R5, R1
	BLS    loop64

join:
	FOLD(V13, V1, V2, V9)
	FOLD(V13, V1, V3, V9)
	FOLD(V13, V1, V4, V9)

loop16:
	CMP    R2, R1
	BEQ    done
	VLD1.P 16(R1), [V5.B16]
	FOLD(V13, V1, V5, V9)
	B      loop16

done:
	VST1 [V1.B16], (R4)
	RET
