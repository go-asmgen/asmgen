package amd64

import (
	"fmt"

	asm "github.com/go-asmgen/asmgen/amd64"
	"github.com/go-asmgen/asmgen/emit"
)

// ---------------------------------------------------------------------------
// Radix-15 and radix-20 passes at 512 bits: radix10z.go's shape (Pass512's
// four points per ZMM register around the prime-factor butterfly of pfa.go)
// for q = 3 and q = 4. FFTW 3.3.10 runs the same two radices as twiddled
// 512-bit codelets, dft/simd/common/t1fv_15.c and t1fv_20.c at VL 4 (the
// avx512 build of simd-support/simd-avx512.h); like t1fv_10.c they are
// decimation in time with FMA forms, ours is a Stockham pass with the twiddle
// on the outputs, so only the split carries over.
//
// The stage-1 values (5·q of them) stay in registers: slot s = q·k1 + n2 lives
// in Z(16+s) for s < 16, which holds all of radix 15 and all but four values of
// radix 20 (k1 = 4: those four go to the frame, 64 bytes each from offset 0,
// where the AVX2 tail bodies keep theirs at other times). The radix-5
// butterfly works in Z0..Z12, the radix-3 and radix-4 butterflies in Z0..Z11
// and the twiddle product in Z12..Z15, as the YMM kernel's. Every operation is
// the AVX2 kernel's, so the result is bit-identical to it. ido >= 4; ido mod 4
// is finished by the AVX2 kernel's own pair and single bodies on the same
// frame.

// comp5qZSlot is where stage-1 value slot s lives: a register number, or -1
// and the frame offset.
func comp5qZSlot(s int) (reg int, mem string) {
	if s < 16 {
		return 16 + s, ""
	}
	return -1, fmt.Sprintf("%d(SP)", 64*(s-16))
}

// comp5qZBody emits one radix-15 or radix-20 butterfly over four points.
func (e skEmit) comp5qZBody(m comp2Map, first bool) {
	q := m.q
	for n2 := range q {
		y := e.comp2Bfly5(m.in[n2])
		for k1, r := range y {
			if d, mem := comp5qZSlot(q*k1 + n2); d >= 0 {
				e.raw("VMOVAPD %s, %s", e.v(r), e.v(d))
			} else {
				e.raw("VMOVUPD %s, %s", e.v(r), mem)
			}
		}
	}
	for k1 := range 5 {
		var in [4]int
		for n2 := range q {
			if d, mem := comp5qZSlot(q*k1 + n2); d >= 0 {
				in[n2] = d
			} else {
				in[n2] = n2
				e.raw("VMOVUPD %s, %s", mem, e.v(n2))
			}
		}
		var z []int
		if q == 3 {
			e.comp12Bfly3([3]int{in[0], in[1], in[2]}, [3]int{3, 4, 5}, [3]int{6, 7, 8})
			z = []int{3, 4, 5}
		} else {
			e.bfly4r(in, [4]int{4, 5, 6, 7}, [4]int{8, 9, 10, 11})
			z = []int{8, 9, 10, 11}
		}
		for k2, r := range z {
			if j := m.out[k1][k2]; j == 0 {
				e.st(r, e.outAddr(0))
			} else {
				e.twStore(r, j, 12, 13, 14, 15, first)
			}
		}
	}
}

// pass5qz512 emits Pass512's radix-15 (q = 3) and radix-20 (q = 4) passes.
func (c *Kernels) pass5qz512(f *emit.File, name string, q int) {
	r := 5 * q
	m := comp2NewMap(q)
	spill := 32 * r
	blocks, groups := spill, spill+8
	sig := asm.Layout(
		[]string{"cc", "ch", "tw", "k", "ido", "l1"},
		[]asm.Type{asm.Ptr, asm.Ptr, asm.Ptr, asm.Ptr, asm.Int64, asm.Int64}, nil, nil,
	)
	b := asm.NewFunc(name, sig, spill+16)
	z := skEmit{c: c, b: b, w: "Z", wide: true, g: 4, addr: comp2Addr}
	p := skEmit{c: c, b: b, w: "Y", wide: true, g: 2, addr: comp2Addr}
	x := skEmit{c: c, b: b, w: "X", wide: true, g: 1, addr: comp2Addr}
	b.Raw("MOVQ $3, R9").Raw("KMOVB R9, K1") // lanes 0-1: the i = 0 point
	b.LoadArg("cc", "AX").LoadArg("ch", "BX").LoadArg("k", "R14").
		LoadArg("ido", "CX").LoadArg("l1", "R8")
	b.Raw("MOVQ CX, DX").
		Raw("IMULQ R8, DX").
		Raw("SHLQ $4, CX"). // S
		Raw("SHLQ $4, DX"). // OS
		Raw("LEAQ (CX)(CX*2), R12").
		Raw("LEAQ (DX)(DX*2), R13").
		Raw("MOVQ R8, %d(SP)", blocks).
		Raw("kloop:").
		Raw("CMPQ %d(SP), $0", blocks).
		Raw("JEQ done").
		Raw("MOVQ CX, R9").
		Raw("SHRQ $6, R9"). // four-point groups = ido/4
		Raw("MOVQ R9, %d(SP)", groups)
	// Base t+1 is base t plus five strides.
	for t := 1; t < q; t++ {
		b.Raw("LEAQ (%s)(CX*4), %s", comp2InBase[t-1], comp2InBase[t]).
			Raw("ADDQ CX, %s", comp2InBase[t]).
			Raw("LEAQ (%s)(DX*4), %s", comp2OutBase[t-1], comp2OutBase[t]).
			Raw("ADDQ DX, %s", comp2OutBase[t])
	}
	b.LoadArg("tw", "R10")
	z.comp5qZBody(m, true)
	comp2Advance(b, q, 64)
	z.twNext(r)
	b.Raw("DECQ %d(SP)", groups).
		Raw("qloop:").
		Raw("CMPQ %d(SP), $0", groups).
		Raw("JEQ pair")
	z.comp5qZBody(m, false)
	comp2Advance(b, q, 64)
	z.twNext(r)
	b.Raw("DECQ %d(SP)", groups).
		Raw("JMP qloop").
		Raw("pair:").
		Raw("TESTQ $32, CX"). // ido & 2
		Raw("JZ single")
	p.comp2Body(m, false)
	comp2Advance(b, q, 32)
	p.twNext(r)
	b.Raw("single:").
		Raw("TESTQ $16, CX"). // ido & 1
		Raw("JZ knext")
	x.comp2Body(m, false)
	comp2Advance(b, q, 16)
	b.Raw("knext:").
		Raw("LEAQ (%s)(CX*4), AX", comp2InBase[q-1]).
		Raw("DECQ %d(SP)", blocks).
		Raw("JMP kloop").
		Raw("done:")
	zeroHighZ(b)
	b.Raw("VZEROUPPER").
		Ret()
	f.Add(b.Func())
}
