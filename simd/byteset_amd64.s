//go:build amd64

#include "textflag.h"
#include "block_align_amd64.h"

// OUTSIDE leaves 0xFF in the lanes of v whose byte is not in the set, and 0 in the others. A byte is
// in the set if the entry for its low four bits has the bit for its high four bits set. There are
// two tables of entries, one for the bytes below 0x80 and one for the rest. VPSHUFB gives 0 for an
// index with the top bit set, so each table only answers for its own half, and flipping that bit
// selects the other one.
//
// Y0 and Y1 are the tables, Y2 the bits, Y3 0x0F and Y4 0x80 in every lane, Y5 zero.
#define OUTSIDE(v) \
	VPSHUFB  v, Y0, Y8;    \
	VPXOR    v, Y4, Y9;    \
	VPSHUFB  Y9, Y1, Y9;   \
	VPOR     Y8, Y9, Y8;   \
	VPSRLW   $4, v, Y9;    \
	VPAND    Y3, Y9, Y9;   \
	VPSHUFB  Y9, Y2, Y9;   \
	VPAND    Y8, Y9, v;    \
	VPCMPEQB Y5, v, v

// BROADCAST fills the lanes of y, whose low half is x, with the eight bytes of c.
#define BROADCAST(c, x, y) \
	MOVQ         $c, AX; \
	VMOVQ        AX, x;  \
	VPBROADCASTQ x, y

// func byteSetScan(p []byte, rows *[32]byte, want uint32) int
//
// The shuffles are the bottleneck of this loop, so it takes one vector per step where the
// other scans take four.
TEXT ·byteSetScan(SB), NOSPLIT, $0-48
	MOVQ    p_base+0(FP), SI
	MOVQ    p_len+8(FP), DX
	MOVQ    rows+24(FP), CX
	MOVL    want+32(FP), BX
	MOVQ    SI, DI           // start of p
	LEAQ    (SI)(DX*1), R8   // end of p
	VBROADCASTI128 0(CX), Y0
	VBROADCASTI128 16(CX), Y1
	BROADCAST(0x8040201008040201, X2, Y2)
	BROADCAST(0x0F0F0F0F0F0F0F0F, X3, Y3)
	BROADCAST(0x8080808080808080, X4, Y4)
	VPXOR   Y5, Y5, Y5
	CMPQ    DX, $32
	JB      short

	LEAQ    -32(R8), R11     // last start of a vector
	BLOCKALIGN
loop:
	VMOVDQU (SI), Y6
	OUTSIDE(Y6)
	VPMOVMSKB Y6, AX
	XORL    BX, AX
	JNZ     found
	ADDQ    $32, SI
	CMPQ    SI, R11
	JBE     loop

	CMPQ    SI, R8
	JE      none
	MOVQ    R11, SI          // the last vector overlaps the one before, where nothing was found
	VMOVDQU (SI), Y6
	OUTSIDE(Y6)
	VPMOVMSKB Y6, AX
	XORL    BX, AX
	JZ      none

found:
	VZEROUPPER
	BSFL    AX, AX
	SUBQ    DI, SI
	ADDQ    SI, AX
	MOVQ    AX, ret+40(FP)
	RET

short:
	CMPQ    DX, $16
	JB      tiny
	// The first 16 bytes and the last 16, which overlap them, as one vector. The last 16 are loaded
	// on their own, because QEMU 8.2 reads 32 bytes for a VINSERTI128 from memory.
	VMOVDQU (SI), X6
	VMOVDQU -16(R8), X7
	VINSERTI128 $1, X7, Y6, Y6
	OUTSIDE(Y6)
	VPMOVMSKB Y6, AX
	XORL    BX, AX
	JZ      none
	VZEROUPPER
	BSFL    AX, AX
	CMPL    AX, $16
	JB      done
	LEAQ    -32(AX)(DX*1), AX
done:
	MOVQ    AX, ret+40(FP)
	RET

tiny:
	// The same for 8 to 15 bytes, in the lower half. The upper half holds no input.
	VMOVQ   (SI), X6
	VPINSRQ $1, -8(R8), X6, X6
	OUTSIDE(Y6)
	VPMOVMSKB Y6, AX
	XORL    BX, AX
	ANDL    $0xFFFF, AX
	JZ      none
	VZEROUPPER
	BSFL    AX, AX
	CMPL    AX, $8
	JB      done
	LEAQ    -16(AX)(DX*1), AX
	JMP     done

none:
	VZEROUPPER
	MOVQ    $-1, ret+40(FP)
	RET
