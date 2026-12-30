//go:build amd64

#include "textflag.h"

// Folding as in Intel's "Fast CRC Computation for Generic Polynomials Using PCLMULQDQ
// Instruction": the input is reduced to 16 bytes with the same checksum, first four 16-byte blocks
// at a time and then one.

// FOLD moves the block in acc forward by the distance that k stands for and adds next, the block at
// that place. t is scratch.
#define FOLD(k, acc, next, t) \
	MOVOA     acc, t;        \
	PCLMULQDQ $0x00, k, acc; \
	PCLMULQDQ $0x11, k, t;   \
	PXOR      t, acc;        \
	PXOR      next, acc

// func crcFold(state uint32, p []byte, folds *crcFolds, rest *[16]byte)
TEXT ·crcFold(SB), NOSPLIT, $0-48
	MOVL  state+0(FP), X0
	MOVQ  p_base+8(FP), SI
	MOVQ  p_len+16(FP), CX
	MOVQ  folds+32(FP), DX
	MOVQ  rest+40(FP), DI
	LEAQ  (SI)(CX*1), R8 // end of p
	LEAQ  -64(R8), R11   // last start of four blocks
	MOVOU 0(DX), X12     // far
	MOVOU 16(DX), X13    // near

	MOVOU 0(SI), X1
	MOVOU 16(SI), X2
	MOVOU 32(SI), X3
	MOVOU 48(SI), X4
	PXOR  X0, X1
	ADDQ  $64, SI
	CMPQ  SI, R11
	JA    join

	PCALIGN $32
loop64:
	MOVOU 0(SI), X5
	MOVOU 16(SI), X6
	MOVOU 32(SI), X7
	MOVOU 48(SI), X8
	FOLD(X12, X1, X5, X9)
	FOLD(X12, X2, X6, X10)
	FOLD(X12, X3, X7, X11)
	FOLD(X12, X4, X8, X9)
	ADDQ  $64, SI
	CMPQ  SI, R11
	JBE   loop64

join:
	FOLD(X13, X1, X2, X9)
	FOLD(X13, X1, X3, X9)
	FOLD(X13, X1, X4, X9)

loop16:
	CMPQ  SI, R8
	JE    done
	MOVOU (SI), X5
	FOLD(X13, X1, X5, X9)
	ADDQ  $16, SI
	JMP   loop16

done:
	MOVOU X1, (DI)
	RET
