//go:build amd64

#include "textflag.h"

// Three constants for LOWER, each in 16 lanes: what it adds to move 'A' to 'Z' to the top of the
// signed range, the value just below those, and the case bit.
DATA  lowerConsts<>+0(SB)/8, $0x2525252525252525
DATA  lowerConsts<>+8(SB)/8, $0x2525252525252525
DATA  lowerConsts<>+16(SB)/8, $0x6565656565656565
DATA  lowerConsts<>+24(SB)/8, $0x6565656565656565
DATA  lowerConsts<>+32(SB)/8, $0x2020202020202020
DATA  lowerConsts<>+40(SB)/8, $0x2020202020202020
GLOBL lowerConsts<>(SB), RODATA|NOPTR, $48

// LOWER sets the case bit of the lanes of v that hold 'A' to 'Z', with lowerConsts in X7, X8 and X9. It uses X5.
#define LOWER(v) \
	MOVO    v, X5;  \
	PADDB   X7, X5; \
	PCMPGTB X8, X5; \
	PAND    X9, X5; \
	POR     X5, v

// MASK sets a bit of r for each lane of v that holds c. X6 has c in every lane. It uses X5.
#define MASK(v, r) \
	MOVO     v, X5;  \
	PCMPEQB  X6, X5; \
	PMOVMSKB X5, r

// func copyLowerKernel(dst, lower, src *byte, n int, c byte) uint64
TEXT ·copyLowerKernel(SB), NOSPLIT, $0-48
	MOVQ    dst+0(FP), DI
	MOVQ    lower+8(FP), R8
	MOVQ    src+16(FP), SI
	MOVQ    n+24(FP), DX
	MOVBLZX c+32(FP), AX
	CMPQ    DX, $4
	JB      bytes
	IMUL3L  $0x01010101, AX, AX
	MOVL    AX, X6
	PSHUFD  $0, X6, X6
	MOVOU   lowerConsts<>+0(SB), X7
	MOVOU   lowerConsts<>+16(SB), X8
	MOVOU   lowerConsts<>+32(SB), X9
	CMPQ    DX, $8
	JB      dwords
	CMPQ    DX, $16
	JB      qwords
	CMPQ    DX, $32
	JBE     two
	CMPQ    DX, $64
	JA      long

	// 33 to 64 bytes: the first 32 and the last 32
	MOVOU (SI), X0
	MOVOU 16(SI), X1
	MOVOU -32(SI)(DX*1), X2
	MOVOU -16(SI)(DX*1), X3
	MOVOU X2, -32(DI)(DX*1)
	MOVOU X3, -16(DI)(DX*1)
	MOVOU X0, (DI)
	MOVOU X1, 16(DI)
	MASK(X0, AX)
	MASK(X1, BX)
	MASK(X2, R9)
	MASK(X3, R10)
	LOWER(X0)
	LOWER(X1)
	LOWER(X2)
	LOWER(X3)
	MOVOU X2, -32(R8)(DX*1)
	MOVOU X3, -16(R8)(DX*1)
	MOVOU X0, (R8)
	MOVOU X1, 16(R8)
	SHLL  $16, BX
	ORL   BX, AX
	SHLL  $16, R10
	ORL   R10, R9
	LEAQ  -32(DX), CX
	SHLQ  CX, R9
	ORQ   R9, AX
	MOVQ  AX, ret+40(FP)
	RET

two:
	// 16 to 32 bytes
	MOVOU (SI), X0
	MOVOU -16(SI)(DX*1), X1
	MOVOU X1, -16(DI)(DX*1)
	MOVOU X0, (DI)
	MASK(X0, AX)
	MASK(X1, BX)
	LOWER(X0)
	LOWER(X1)
	MOVOU X1, -16(R8)(DX*1)
	MOVOU X0, (R8)
	LEAQ  -16(DX), CX
	SHLQ  CX, BX
	ORQ   BX, AX
	MOVQ  AX, ret+40(FP)
	RET

qwords:
	// 8 to 15 bytes, the first and the last eight in one vector
	MOVQ       (SI), X0
	MOVQ       -8(SI)(DX*1), X1
	MOVQ       X1, -8(DI)(DX*1)
	MOVQ       X0, (DI)
	PUNPCKLQDQ X1, X0
	MASK(X0, AX)
	LOWER(X0)
	MOVHPS     X0, -8(R8)(DX*1)
	MOVQ       X0, (R8)
	MOVBLZX    AX, BX
	SHRL       $8, AX
	LEAQ       -8(DX), CX
	SHLL       CX, AX
	ORL        BX, AX
	MOVQ       AX, ret+40(FP)
	RET

dwords:
	// 4 to 7 bytes, the first and the last four in one vector
	MOVL    (SI), BX
	MOVL    -4(SI)(DX*1), R9
	MOVL    R9, -4(DI)(DX*1)
	MOVL    BX, (DI)
	SHLQ    $32, R9
	ORQ     R9, BX
	MOVQ    BX, X0
	MASK(X0, AX)
	LOWER(X0)
	MOVQ    X0, BX
	MOVQ    BX, R9
	SHRQ    $32, R9
	MOVL    R9, -4(R8)(DX*1)
	MOVL    BX, (R8)
	MOVL    AX, BX
	ANDL    $0x0F, BX
	SHRL    $4, AX
	ANDL    $0x0F, AX // the upper half of X0 is zero, which matches if c is zero
	LEAQ    -4(DX), CX
	SHLL    CX, AX
	ORL     BX, AX
	MOVQ    AX, ret+40(FP)
	RET

bytes:
	// 1 to 3 bytes
	XORL BX, BX
	XORL CX, CX
byte:
	MOVBLZX (SI)(CX*1), R9
	MOVB    R9, (DI)(CX*1)
	CMPL    R9, AX
	JNE     fold
	BTSL    CX, BX
fold:
	LEAL    -65(R9), R10
	CMPL    R10, $26
	JAE     folded
	ORL     $0x20, R9
folded:
	MOVB    R9, (R8)(CX*1)
	INCQ    CX
	CMPQ    CX, DX
	JB      byte
	MOVQ    BX, ret+40(FP)
	RET

long:
	// The last 16 bytes are loaded first, because the loop may overwrite them when dst overlaps
	// src.
	MOVOU -16(SI)(DX*1), X4
	MOVOU (SI), X0
	MOVOU 16(SI), X1
	MOVOU 32(SI), X2
	MOVOU 48(SI), X3
	MOVOU X0, (DI)
	MOVOU X1, 16(DI)
	MOVOU X2, 32(DI)
	MOVOU X3, 48(DI)
	MASK(X0, AX)
	MASK(X1, BX)
	MASK(X2, R9)
	MASK(X3, R10)
	SHLL  $16, BX
	ORL   BX, AX
	SHLL  $16, R10
	ORL   R10, R9
	SHLQ  $32, R9
	ORQ   R9, AX
	MOVQ  AX, ret+40(FP)
	LOWER(X0)
	LOWER(X1)
	LOWER(X2)
	LOWER(X3)
	MOVOU X0, (R8)
	MOVOU X1, 16(R8)
	MOVOU X2, 32(R8)
	MOVOU X3, 48(R8)
	MOVL  $64, CX
	LEAQ  -16(DX), DX // where the last step starts
	CMPQ  CX, DX
	JAE   last
step:
	MOVOU (SI)(CX*1), X0
	MOVOU X0, (DI)(CX*1)
	LOWER(X0)
	MOVOU X0, (R8)(CX*1)
	ADDQ  $16, CX
	CMPQ  CX, DX
	JB    step
last:
	MOVOU X4, (DI)(DX*1)
	LOWER(X4)
	MOVOU X4, (R8)(DX*1)
	RET
