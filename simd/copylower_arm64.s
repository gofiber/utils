//go:build arm64

#include "textflag.h"

// LOWER sets the case bit of the lanes of v that hold 'A' to 'Z', which are those at most 25
// after subtracting 'A'.
#define LOWER(v) \
	VSUB  V16.B16, v.B16, V20.B16   \
	VUMIN V17.B16, V20.B16, V21.B16 \
	VCMEQ V20.B16, V21.B16, V20.B16 \
	VAND  V18.B16, V20.B16, V20.B16 \
	VORR  V20.B16, v.B16, v.B16

// HITS leaves, in each lane of e where v holds c, the bit for the lane's place among eight. Three
// pairwise additions then gather eight lanes into one.
#define HITS(v, e) \
	VCMEQ V19.B16, v.B16, e.B16 \
	VAND  V22.B16, e.B16, e.B16

// ENDS points R6, R7 and R8 at the last size bytes of src, dst and lower.
#define ENDS(size) \
	SUB size, R3, R5 \
	ADD R5, R2, R6   \
	ADD R5, R0, R7   \
	ADD R5, R1, R8

// func copyLowerKernel(dst, lower, src *byte, n int, c byte) uint64
TEXT ·copyLowerKernel(SB), NOSPLIT|NOFRAME, $0-48
	MOVD  dst+0(FP), R0
	MOVD  lower+8(FP), R1
	MOVD  src+16(FP), R2
	MOVD  n+24(FP), R3
	MOVBU c+32(FP), R4
	CMP   $4, R3
	BLO   bytes
	VMOVI $65, V16.B16
	VMOVI $25, V17.B16
	VMOVI $32, V18.B16
	VMOV  R4, V19.B16
	MOVD  $0x8040201008040201, R9
	VMOV  R9, V22.D2
	CMP   $8, R3
	BLO   dwords
	CMP   $16, R3
	BLO   qwords
	CMP   $32, R3
	BLS   two
	CMP   $64, R3
	BHI   long

	// 33 to 64 bytes: the first 32 and the last 32
	ENDS($32)
	VLD1  (R2), [V0.B16, V1.B16]
	VLD1  (R6), [V2.B16, V3.B16]
	VST1  [V2.B16, V3.B16], (R7)
	VST1  [V0.B16, V1.B16], (R0)
	HITS(V0, V4)
	HITS(V1, V5)
	HITS(V2, V6)
	HITS(V3, V7)
	LOWER(V0)
	LOWER(V1)
	LOWER(V2)
	LOWER(V3)
	VST1  [V2.B16, V3.B16], (R8)
	VST1  [V0.B16, V1.B16], (R1)
	VADDP V5.B16, V4.B16, V4.B16
	VADDP V7.B16, V6.B16, V6.B16
	VADDP V6.B16, V4.B16, V4.B16
	VADDP V4.B16, V4.B16, V4.B16
	VMOV  V4.D[0], R9
	LSR   $32, R9, R10
	MOVWU R9, R9
	B     join

two:
	// 16 to 32 bytes
	ENDS($16)
	VLD1  (R2), [V0.B16]
	VLD1  (R6), [V1.B16]
	VST1  [V1.B16], (R7)
	VST1  [V0.B16], (R0)
	HITS(V0, V4)
	HITS(V1, V5)
	LOWER(V0)
	LOWER(V1)
	VST1  [V1.B16], (R8)
	VST1  [V0.B16], (R1)
	VADDP V5.B16, V4.B16, V4.B16
	VADDP V4.B16, V4.B16, V4.B16
	VADDP V4.B16, V4.B16, V4.B16
	VMOV  V4.S[0], R9
	LSR   $16, R9, R10
	AND   $0xFFFF, R9
	B     join

qwords:
	// 8 to 15 bytes, the first and the last eight in one vector
	ENDS($8)
	FMOVD (R2), F0
	VLD1  (R6), V0.D[1]
	VST1  V0.D[1], (R7)
	FMOVD F0, (R0)
	HITS(V0, V4)
	LOWER(V0)
	VST1  V0.D[1], (R8)
	FMOVD F0, (R1)
	VADDP V4.B16, V4.B16, V4.B16
	VADDP V4.B16, V4.B16, V4.B16
	VADDP V4.B16, V4.B16, V4.B16
	VMOV  V4.H[0], R9
	LSR   $8, R9, R10
	AND   $0xFF, R9
	B     join

dwords:
	// 4 to 7 bytes, the first and the last four in one vector
	ENDS($4)
	MOVWU (R2), R9
	MOVWU (R6), R10
	MOVW  R10, (R7)
	MOVW  R9, (R0)
	ORR   R10<<32, R9
	FMOVD R9, F0
	HITS(V0, V4)
	LOWER(V0)
	FMOVD F0, R9
	LSR   $32, R9, R10
	MOVW  R10, (R8)
	MOVW  R9, (R1)
	VADDP V4.B16, V4.B16, V4.B16
	VADDP V4.B16, V4.B16, V4.B16
	VADDP V4.B16, V4.B16, V4.B16
	VMOV  V4.B[0], R9
	LSR   $4, R9, R10
	AND   $0x0F, R9

join:
	// R9 is the mask of the first window and R10 that of the last one, which starts R5 bytes later.
	LSL  R5, R10
	ORR  R10, R9
	MOVD R9, ret+40(FP)
	RET

bytes:
	// 1 to 3 bytes
	MOVD ZR, R9
	MOVD ZR, R5
	MOVD $1, R10
byte:
	MOVBU (R2)(R5), R6
	MOVB  R6, (R0)(R5)
	CMP   R4, R6
	BNE   fold
	ORR   R10, R9
fold:
	SUBW  $65, R6, R7
	CMPW  $26, R7
	BHS   folded
	ORR   $0x20, R6
folded:
	MOVB  R6, (R1)(R5)
	LSL   $1, R10
	ADD   $1, R5
	CMP   R3, R5
	BLO   byte
	MOVD  R9, ret+40(FP)
	RET

long:
	// The last 16 bytes are loaded first, because the loop may overwrite them when dst overlaps
	// src.
	ENDS($16)
	VLD1   (R6), [V23.B16]
	VLD1.P 64(R2), [V0.B16, V1.B16, V2.B16, V3.B16]
	VST1.P [V0.B16, V1.B16, V2.B16, V3.B16], 64(R0)
	HITS(V0, V4)
	HITS(V1, V5)
	HITS(V2, V6)
	HITS(V3, V7)
	LOWER(V0)
	LOWER(V1)
	LOWER(V2)
	LOWER(V3)
	VST1.P [V0.B16, V1.B16, V2.B16, V3.B16], 64(R1)
	VADDP  V5.B16, V4.B16, V4.B16
	VADDP  V7.B16, V6.B16, V6.B16
	VADDP  V6.B16, V4.B16, V4.B16
	VADDP  V4.B16, V4.B16, V4.B16
	VMOV   V4.D[0], R9
	MOVD   R9, ret+40(FP)
	CMP    R7, R0
	BHS    last
step:
	VLD1.P 16(R2), [V0.B16]
	VST1.P [V0.B16], 16(R0)
	LOWER(V0)
	VST1.P [V0.B16], 16(R1)
	CMP    R7, R0
	BLO    step
last:
	VST1 [V23.B16], (R7)
	LOWER(V23)
	VST1 [V23.B16], (R8)
	RET
