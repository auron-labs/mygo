//go:build !amd64.v3

#include "textflag.h"

// func blendTexelsSSE(dst, top, bottom *byte, cols *imageColumn, n int, wy, cov float32)
//
// What blendTexelsGo does, with the four channels of a pixel side by side:
// the same float32 operations in the same order, so the same bytes. All of
// it is SSE2, which every amd64 has.
TEXT ·blendTexelsSSE(SB), NOSPLIT, $0-48
	MOVQ dst+0(FP), DI
	MOVQ top+8(FP), SI
	MOVQ bottom+16(FP), DX
	MOVQ cols+24(FP), CX
	MOVQ n+32(FP), BX
	MOVSS wy+40(FP), X12
	MOVSS cov+44(FP), X14
	SHUFPS $0, X12, X12
	SHUFPS $0, X14, X14
	PXOR X8, X8
	MOVL $0x437f0000, AX // 255
	MOVL AX, X9
	SHUFPS $0, X9, X9
	MOVL $0x3f800000, AX // 1
	MOVL AX, X10
	SHUFPS $0, X10, X10
	MOVL $0x3f000000, AX // 0.5
	MOVL AX, X11
	SHUFPS $0, X11, X11
	MOVAPS X10, X13
	SUBPS X12, X13 // 1-wy
	TESTQ BX, BX
	JLE done

loop:
	MOVLQSX 0(CX), R8
	MOVLQSX 4(CX), R9
	MOVL (SI)(R8*1), X0
	MOVL (SI)(R9*1), X1
	MOVL (DX)(R8*1), X2
	MOVL (DX)(R9*1), X3
	PUNPCKLBW X8, X0
	PUNPCKLBW X8, X1
	PUNPCKLBW X8, X2
	PUNPCKLBW X8, X3
	PUNPCKLWL X8, X0
	PUNPCKLWL X8, X1
	PUNPCKLWL X8, X2
	PUNPCKLWL X8, X3
	CVTPL2PS X0, X0
	CVTPL2PS X1, X1
	CVTPL2PS X2, X2
	CVTPL2PS X3, X3
	MOVSS 8(CX), X4
	SHUFPS $0, X4, X4 // wx
	MOVAPS X10, X5
	SUBPS X4, X5 // 1-wx
	MULPS X5, X0
	MULPS X4, X1
	ADDPS X1, X0
	MULPS X5, X2
	MULPS X4, X3
	ADDPS X3, X2
	MULPS X13, X0
	MULPS X12, X2
	ADDPS X2, X0
	DIVPS X9, X0
	MULPS X14, X0

	MOVAPS X0, X6
	SHUFPS $0xff, X6, X6 // alpha
	SHUFPS $0xc6, X0, X0 // RGBA to BGRA
	MOVL X6, AX
	TESTL AX, AX
	JZ next // transparent
	CMPL AX, $0x3f800000
	JEQ store // opaque

	MOVL (DI), X1
	PUNPCKLBW X8, X1
	PUNPCKLWL X8, X1
	CVTPL2PS X1, X1
	DIVPS X9, X1
	MOVAPS X10, X7
	SUBPS X6, X7
	MULPS X7, X1
	ADDPS X1, X0

store:
	MINPS X10, X0
	MAXPS X8, X0
	MULPS X9, X0
	ADDPS X11, X0
	CVTTPS2PL X0, X0
	PACKSSLW X0, X0
	PACKUSWB X0, X0
	MOVL X0, (DI)

next:
	ADDQ $16, CX
	ADDQ $4, DI
	DECQ BX
	JNZ loop

done:
	RET
