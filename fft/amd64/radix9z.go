package amd64

import (
	asm "github.com/go-asmgen/asmgen/amd64"
	"github.com/go-asmgen/asmgen/emit"
)

// ---------------------------------------------------------------------------
// Radix-9 pass at 512 bits: Pass512's four points per ZMM register around the
// radix-9 3x3 butterfly of radix9.go (three radix-3 butterflies over n1, the
// W9 rotations, three radix-3 butterflies over n2). FFTW's t1fv_9.c
// (dft/simd/common, fftw-3.3.10) is the same 3x3 split, a decimation-in-time
// codelet that multiplies the inputs by their twiddles first; ours is a
// Stockham pass with the twiddle on the outputs, so only the split carries
// over.
//
// The nine stage-1 values stay in Z0..Z8 and Z9..Z15 are scratch, exactly the
// YMM kernel's registers: with one ZMM holding the four points the YMM kernel
// runs as two halves, nothing is spilled and no register above Z15 is
// touched (so no zeroHighZ). Every operation is the AVX2 kernel's, including
// the twiddle product (fmaProduct for the FMA kernels), so the result is
// bit-identical to it. ido >= 4; ido mod 4 is finished by the AVX2 kernel's
// own pair and single bodies, on the same frame.

// pass9z512 emits Pass512's radix-9 pass.
func (c *Kernels) pass9z512(f *emit.File, name string) {
	sig := asm.Layout(
		[]string{"cc", "ch", "tw", "k", "ido", "l1"},
		[]asm.Type{asm.Ptr, asm.Ptr, asm.Ptr, asm.Ptr, asm.Int64, asm.Int64}, nil, nil,
	)
	b := asm.NewFunc(name, sig, cs9Frame)
	z := skEmit{c: c, b: b, w: "Z", wide: true, g: 4}
	y := skEmit{c: c, b: b, w: "Y", wide: true, g: 2}
	x := skEmit{c: c, b: b, w: "X", wide: true, g: 1}
	b.Raw("MOVQ $3, R9").Raw("KMOVB R9, K1") // lanes 0-1: the i = 0 point
	b.LoadArg("cc", "AX").LoadArg("ch", "BX").LoadArg("tw", "R15").LoadArg("k", "R14").
		LoadArg("ido", "CX").LoadArg("l1", "R8")
	b.Raw("MOVQ CX, DX").
		Raw("IMULQ R8, DX").
		Raw("SHLQ $4, CX"). // S
		Raw("SHLQ $4, DX"). // OS
		Raw("LEAQ (CX)(CX*2), R12").
		Raw("LEAQ (DX)(DX*2), R13").
		Raw("MOVQ R8, %d(SP)", cs9Blocks).
		Raw("kloop:").
		Raw("CMPQ %d(SP), $0", cs9Blocks).
		Raw("JEQ done").
		Raw("LEAQ (AX)(CX*4), SI").
		Raw("LEAQ (AX)(CX*8), R8").
		Raw("LEAQ (BX)(DX*4), DI").
		Raw("LEAQ (BX)(DX*8), R11").
		Raw("MOVQ R15, R10")
	z.csBody9(true)
	z.comp12Advance(64)
	z.twNext(9)
	b.Raw("MOVQ CX, R9").
		Raw("SHRQ $6, R9"). // quads = ido/4
		Raw("DECQ R9").
		Raw("iloop:").
		Raw("TESTQ R9, R9").
		Raw("JZ pair")
	z.csBody9(false)
	z.comp12Advance(64)
	z.twNext(9)
	b.Raw("DECQ R9").
		Raw("JMP iloop").
		Raw("pair:").
		Raw("TESTQ $32, CX"). // ido & 2
		Raw("JZ single")
	y.csBody9(false)
	y.comp12Advance(32)
	y.twNext(9)
	b.Raw("single:").
		Raw("TESTQ $16, CX"). // ido & 1
		Raw("JZ knext")
	x.csBody9(false)
	x.comp12Advance(16)
	// P advanced by S over the block; the next block starts 9·S after this one.
	b.Raw("knext:").
		Raw("LEAQ (AX)(CX*8), AX").
		Raw("DECQ %d(SP)", cs9Blocks).
		Raw("JMP kloop").
		Raw("done:").
		Raw("VZEROUPPER").
		Ret()
	f.Add(b.Func())
}
