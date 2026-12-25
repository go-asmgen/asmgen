package arm64

import "fmt"

// Vector integer operations of an eight-wide interpolation kernel: bytes are
// widened into sixteen-bit lanes by a multiply, accumulated, rounded, shifted
// and narrowed back.
//
// Like the float forms in vfp.go these emit cmd/asm mnemonics and leave the
// encoding to the Go assembler. A method is named for the instruction and the
// arrangement it writes; its registers come destination first (d, n, m), the
// A64 order, and the emitted text is in Plan 9 order, sources first. A
// general-purpose register or an address register is named as cmd/asm spells
// it ("R7").

// VURHADD8B emits Vd.8B = (Vn.8B + Vm.8B + 1) >> 1, unsigned.
func (b *Builder) VURHADD8B(d, n, m int) *Builder { return b.vint3("VURHADD", "B8", "B8", d, n, m) }

// VUMULL8H emits Vd.8H = Vn.8B × Vm.8B, the unsigned widening product.
func (b *Builder) VUMULL8H(d, n, m int) *Builder { return b.vint3("VUMULL", "B8", "H8", d, n, m) }

// VUMLAL8H emits Vd.8H += Vn.8B × Vm.8B, unsigned.
func (b *Builder) VUMLAL8H(d, n, m int) *Builder { return b.vint3("VUMLAL", "B8", "H8", d, n, m) }

// VMUL8H emits Vd.8H = Vn.8H × Vm.8H, the low sixteen bits.
func (b *Builder) VMUL8H(d, n, m int) *Builder { return b.vint3("VMUL", "H8", "H8", d, n, m) }

// VMLA8H emits Vd.8H += Vn.8H × Vm.8H.
func (b *Builder) VMLA8H(d, n, m int) *Builder { return b.vint3("VMLA", "H8", "H8", d, n, m) }

// VORR16B emits Vd.16B = Vn.16B | Vm.16B; with n == m it is the register move.
func (b *Builder) VORR16B(d, n, m int) *Builder { return b.vint3("VORR", "B16", "B16", d, n, m) }

// VSRSHR8H emits the signed rounded shift right of each lane,
// Vd.8H = (Vn.8H + 2^(shift-1)) >> shift, with shift in 1..16.
func (b *Builder) VSRSHR8H(d, n, shift int) *Builder {
	vreg(d)
	vreg(n)
	if shift < 1 || shift > 16 {
		panic(fmt.Sprintf("arm64: 16-bit lane right shift %d out of 1..16", shift))
	}
	return b.Raw("VSRSHR $%d, V%d.H8, V%d.H8", shift, n, d)
}

// VXTN8B emits Vd.8B = the low byte of each lane of Vn.8H.
func (b *Builder) VXTN8B(d, n int) *Builder {
	vreg(d)
	vreg(n)
	return b.Raw("VXTN V%d.H8, V%d.B8", n, d)
}

// VDUP8B emits the low byte of the general register src in all lanes of Vd.8B.
func (b *Builder) VDUP8B(d int, src string) *Builder { return b.vdup("B8", d, src) }

// VDUP8H emits the low halfword of the general register src in all lanes of
// Vd.8H.
func (b *Builder) VDUP8H(d int, src string) *Builder { return b.vdup("H8", d, src) }

// VLD1x8B loads the eight bytes at the address in ptr into Vt.8B.
func (b *Builder) VLD1x8B(t int, ptr string) *Builder {
	vreg(t)
	return b.Raw("VLD1 (%s), [V%d.B8]", ptr, t)
}

// VST1x8B stores Vt.8B at the address in ptr.
func (b *Builder) VST1x8B(t int, ptr string) *Builder {
	vreg(t)
	return b.Raw("VST1 [V%d.B8], (%s)", t, ptr)
}

// VMOVInsS emits Vd.S[lane] = the general register src, the other lanes kept.
func (b *Builder) VMOVInsS(d, lane int, src string) *Builder {
	checkVLane(d, "S", lane, 4)
	return b.Raw("VMOV %s, V%d.S[%d]", src, d, lane)
}

// VMOVInsH emits Vd.H[lane] = the low halfword of the general register src.
func (b *Builder) VMOVInsH(d, lane int, src string) *Builder {
	checkVLane(d, "H", lane, 8)
	return b.Raw("VMOV %s, V%d.H[%d]", src, d, lane)
}

// VMOVExtS emits the general register dst = Vn.S[lane].
func (b *Builder) VMOVExtS(dst string, n, lane int) *Builder {
	checkVLane(n, "S", lane, 4)
	return b.Raw("VMOV V%d.S[%d], %s", n, lane, dst)
}

// VMOVExtH emits the general register dst = Vn.H[lane], zero extended.
func (b *Builder) VMOVExtH(dst string, n, lane int) *Builder {
	checkVLane(n, "H", lane, 8)
	return b.Raw("VMOV V%d.H[%d], %s", n, lane, dst)
}

func (b *Builder) vdup(arr string, d int, src string) *Builder {
	vreg(d)
	return b.Raw("VDUP %s, V%d.%s", src, d, arr)
}

// vint3 emits a three-register vector integer instruction whose sources have
// arrangement src and whose destination has arrangement dst.
func (b *Builder) vint3(mnemonic, src, dst string, d, n, m int) *Builder {
	vreg(d)
	vreg(n)
	vreg(m)
	return b.Raw("%s V%d.%s, V%d.%s, V%d.%s", mnemonic, m, src, n, src, d, dst)
}

func checkVLane(r int, arr string, lane, lanes int) {
	vreg(r)
	if lane < 0 || lane >= lanes {
		panic(fmt.Sprintf("arm64: V%d.%s lane %d out of 0..%d", r, arr, lane, lanes-1))
	}
}
