package amd64

import (
	asm "github.com/go-asmgen/asmgen/amd64"
	"github.com/go-asmgen/asmgen/emit"
)

// ---------------------------------------------------------------------------
// Radix-6 pass at 512 bits: Pass512's four points per ZMM register around the
// prime-factor butterfly of radix 6 = 2·3 (two radix-3 butterflies over the
// inputs 0, 2, 4 and 3, 5, 1, then three radix-2 butterflies, no twiddle in
// between; outputs (4·k1 + 3·k2) mod 6). FFTW 3.3.10 runs the same radix as a
// twiddled 512-bit codelet, dft/simd/common/t1fv_6.c at VL 4 (the avx512 build
// of simd-support/simd-avx512.h), with the same 2x3 split and the FMA forms of
// the radix-3 butterfly (KP500000000, KP866025403); it is decimation in time,
// ours is a Stockham pass with the twiddle on the outputs, so only the split
// and the fused forms carry over.
//
// It has no 256-bit twin: radix 6 exists for FMA plans on a machine with
// AVX-512 only, so every product is fused (Kernels.FMA must be set). The
// radix-3 butterfly is
//
//	t1 = x1 + x2, t2 = x1 − x2, y0 = x0 + t1, ca = fma(−½, t1, x0),
//	y1 = fma(swap(t2), [−ss, ss], ca), y2 = fma(−swap(t2), [−ss, ss], ca)
//
// with ss = s·sin(2π/3) (row Consts.SS3), which is ca ± rotS(sin(2π/3)·t2)
// with one rounding per component. Everything lives in Z0..Z15: nothing is
// spilled and no register above Z15 is touched. ido >= 4; ido mod 4 is
// finished by the same body at 256 and 128 bits.

// comp6Bfly3 emits the fused radix-3 butterfly of x into (y0, y1, x[0]); t0
// and t1 are scratch, x[0] is overwritten.
func (e skEmit) comp6Bfly3(x [3]int, y0, y1, t0, t1 int) {
	e.add(t0, x[1], x[2]) // t1
	e.sub(t1, x[1], x[2]) // t2
	e.add(y0, x[0], t0)
	e.raw("VFNMADD231PD %d(R14), %s, %s", e.k(e.c.K.Half), e.v(t0), e.v(x[0])) // ca
	e.perm("swap", t1, t1)
	e.raw("VMOVAPD %s, %s", e.v(x[0]), e.v(y1))
	e.raw("VFMADD231PD %d(R14), %s, %s", e.k(e.c.K.SS3), e.v(t1), e.v(y1))
	e.raw("VFNMADD231PD %d(R14), %s, %s", e.k(e.c.K.SS3), e.v(t1), e.v(x[0]))
}

// comp6Body emits one radix-6 butterfly over the points the register width
// holds, with the outer twiddles.
func (e skEmit) comp6Body(first bool) {
	e.in(0, 0)
	e.in(1, 2)
	e.in(2, 4)
	e.comp6Bfly3([3]int{0, 1, 2}, 3, 4, 5, 6)
	e.in(1, 3)
	e.in(2, 5)
	e.in(5, 1)
	e.comp6Bfly3([3]int{1, 2, 5}, 6, 7, 8, 9)
	a, b := [3]int{3, 4, 0}, [3]int{6, 7, 1}
	for k1 := range 3 {
		e.add(10, a[k1], b[k1])
		e.sub(11, a[k1], b[k1])
		for k2, r := range [2]int{10, 11} {
			if j := (4*k1 + 3*k2) % 6; j == 0 {
				e.st(r, e.outAddr(0))
			} else {
				e.twStore(r, j, 12, 13, 14, 15, first)
			}
		}
	}
}

// pass6z512 emits Pass512's radix-6 pass.
func (c *Kernels) pass6z512(f *emit.File, name string) {
	if !c.FMA {
		panic("fft/amd64: Pass512: radix 6 is an FMA kernel")
	}
	sig := asm.Layout(
		[]string{"cc", "ch", "tw", "k", "ido", "l1"},
		[]asm.Type{asm.Ptr, asm.Ptr, asm.Ptr, asm.Ptr, asm.Int64, asm.Int64}, nil, nil,
	)
	b := asm.NewFunc(name, sig, 0)
	z := skEmit{c: c, b: b, w: "Z", wide: true, g: 4, dup: c.DupTW}
	y := skEmit{c: c, b: b, w: "Y", wide: true, g: 2, dup: c.DupTW}
	x := skEmit{c: c, b: b, w: "X", wide: true, g: 1, dup: c.DupTW}
	b.Raw("MOVQ $3, R9").Raw("KMOVB R9, K1") // lanes 0-1: the i = 0 point
	b.LoadArg("cc", "AX").LoadArg("ch", "BX").LoadArg("tw", "R15").LoadArg("k", "R14").
		LoadArg("ido", "CX").LoadArg("l1", "R8")
	b.Raw("MOVQ CX, DX").
		Raw("IMULQ R8, DX").
		Raw("SHLQ $4, CX"). // S
		Raw("SHLQ $4, DX"). // OS
		Raw("LEAQ (CX)(CX*2), R12").
		Raw("LEAQ (DX)(DX*2), R13").
		Raw("kloop:").
		Raw("TESTQ R8, R8").
		Raw("JZ done").
		Raw("LEAQ (AX)(CX*4), SI").
		Raw("LEAQ (BX)(DX*4), DI").
		Raw("MOVQ R15, R10")
	z.comp6Body(true)
	z.advance(64)
	z.twNext(6)
	b.Raw("MOVQ CX, R9").
		Raw("SHRQ $6, R9"). // quads = ido/4
		Raw("DECQ R9").
		Raw("iloop:").
		Raw("TESTQ R9, R9").
		Raw("JZ pair")
	z.comp6Body(false)
	z.advance(64)
	z.twNext(6)
	b.Raw("DECQ R9").
		Raw("JMP iloop").
		Raw("pair:").
		Raw("TESTQ $32, CX"). // ido & 2
		Raw("JZ single")
	y.comp6Body(false)
	y.advance(32)
	y.twNext(6)
	b.Raw("single:").
		Raw("TESTQ $16, CX"). // ido & 1
		Raw("JZ knext")
	x.comp6Body(false)
	x.advance(16)
	// P advanced by S over the block; the next block starts 6·S after this one.
	b.Raw("knext:").
		Raw("LEAQ (AX)(CX*4), AX").
		Raw("ADDQ CX, AX").
		Raw("DECQ R8").
		Raw("JMP kloop").
		Raw("done:").
		Raw("VZEROUPPER").
		Ret()
	f.Add(b.Func())
}
