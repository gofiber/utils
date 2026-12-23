//go:build arm64

#include "textflag.h"

// All kernels load 32 bytes per step. The last step ends at the last byte and overlaps the one
// before it, whose bytes did not match, so the first match in it is still the first of all.
//
// R0 start, R4 position, R6 last position, V5 syndrome weights.

#define SETUP \
	MOVD $0x40100401, R5 \
	VMOV R5, V5.S4       \
	MOVD R0, R4          \
	ADD  R0, R1, R6      \
	SUB  $32, R6

// Goes to found if a lane of X or Y is set, to none after the last step, else on to loop.
#define STEP(X, Y) \
	VORR  X.B16, Y.B16, V20.B16  \
	VADDP V20.D2, V20.D2, V20.D2 \
	VMOV  V20.D[0], R7           \
	CBNZ  R7, found              \
	CMP   R6, R4                 \
	BHS   none                   \
	ADD   $32, R4                \
	CMP   R6, R4                 \
	CSEL  LO, R4, R6, R4         \
	B     loop

// The index of the first set lane into R0: two syndrome bits per lane, as in internal/bytealg.
#define INDEX(X, Y) \
	VAND  V5.B16, X.B16, X.B16 \
	VAND  V5.B16, Y.B16, Y.B16 \
	VADDP Y.B16, X.B16, X.B16  \
	VADDP X.B16, X.B16, X.B16  \
	VMOV  X.D[0], R7           \
	RBIT  R7, R7               \
	CLZ   R7, R7               \
	SUB   R0, R4, R4           \
	ADD   R7>>1, R4, R0

// func memchr2NEON(haystack []byte, needle1, needle2 byte) int
TEXT ·memchr2NEON(SB), NOSPLIT|NOFRAME, $0-40
	MOVD  haystack_base+0(FP), R0
	MOVD  haystack_len+8(FP), R1
	MOVBU needle1+24(FP), R2
	MOVBU needle2+25(FP), R3
	VMOV  R2, V0.B16
	VMOV  R3, V1.B16
	SETUP

loop:
	VLD1  (R4), [V2.B16, V3.B16]
	VCMEQ V0.B16, V2.B16, V6.B16
	VCMEQ V1.B16, V2.B16, V2.B16
	VCMEQ V0.B16, V3.B16, V7.B16
	VCMEQ V1.B16, V3.B16, V3.B16
	VORR  V2.B16, V6.B16, V6.B16
	VORR  V3.B16, V7.B16, V7.B16
	STEP(V6, V7)

found:
	INDEX(V6, V7)
	MOVD R0, ret+32(FP)
	RET

none:
	MOVD $-1, R0
	MOVD R0, ret+32(FP)
	RET

// func memchr3NEON(haystack []byte, needle1, needle2, needle3 byte) int
TEXT ·memchr3NEON(SB), NOSPLIT|NOFRAME, $0-40
	MOVD  haystack_base+0(FP), R0
	MOVD  haystack_len+8(FP), R1
	MOVBU needle1+24(FP), R2
	MOVBU needle2+25(FP), R3
	MOVBU needle3+26(FP), R8
	VMOV  R2, V0.B16
	VMOV  R3, V1.B16
	VMOV  R8, V4.B16
	SETUP

loop:
	VLD1  (R4), [V2.B16, V3.B16]
	VCMEQ V0.B16, V2.B16, V6.B16
	VCMEQ V1.B16, V2.B16, V16.B16
	VCMEQ V4.B16, V2.B16, V2.B16
	VCMEQ V0.B16, V3.B16, V7.B16
	VCMEQ V1.B16, V3.B16, V17.B16
	VCMEQ V4.B16, V3.B16, V3.B16
	VORR  V16.B16, V6.B16, V6.B16
	VORR  V17.B16, V7.B16, V7.B16
	VORR  V2.B16, V6.B16, V6.B16
	VORR  V3.B16, V7.B16, V7.B16
	STEP(V6, V7)

found:
	INDEX(V6, V7)
	MOVD R0, ret+32(FP)
	RET

none:
	MOVD $-1, R0
	MOVD R0, ret+32(FP)
	RET

// func memchrPairNEON(haystack []byte, byte1, byte2 byte, offset int) int
TEXT ·memchrPairNEON(SB), NOSPLIT|NOFRAME, $0-48
	MOVD  haystack_base+0(FP), R0
	MOVD  haystack_len+8(FP), R1
	MOVBU byte1+24(FP), R2
	MOVBU byte2+25(FP), R3
	MOVD  offset+32(FP), R9
	SUB   R9, R1                  // only positions with room for the offset
	VMOV  R2, V0.B16
	VMOV  R3, V1.B16
	SETUP

loop:
	ADD   R9, R4, R10
	VLD1  (R4), [V2.B16, V3.B16]
	VLD1  (R10), [V16.B16, V17.B16]
	VCMEQ V0.B16, V2.B16, V2.B16
	VCMEQ V0.B16, V3.B16, V3.B16
	VCMEQ V1.B16, V16.B16, V16.B16
	VCMEQ V1.B16, V17.B16, V17.B16
	VAND  V2.B16, V16.B16, V6.B16
	VAND  V3.B16, V17.B16, V7.B16
	STEP(V6, V7)

found:
	INDEX(V6, V7)
	MOVD R0, ret+40(FP)
	RET

none:
	MOVD $-1, R0
	MOVD R0, ret+40(FP)
	RET
