package amd64

import "fmt"

// ----------------------------------------------------------------------------
// Lane insert and extract, register-count shifts and the other AVX2 ops a
// weighted prediction kernel is written in
// ----------------------------------------------------------------------------

func checkLane(mnemonic string, lane, lanes int) {
	if lane < 0 || lane >= lanes {
		panic(fmt.Sprintf("amd64: %s lane %d out of 0..%d", mnemonic, lane, lanes-1))
	}
}

// VPBROADCASTWReg emits dst = the low 16-bit lane of src in every lane (see
// VPBROADCASTW for a memory source).
func (b *Builder) VPBROADCASTWReg(dst VReg, src XReg) *Builder {
	b.yinsn("VPBROADCASTW %s, %s", src, dst)
	return b
}

// VPINSRDMem emits dst = x with its 32-bit lane (0..3) replaced by the word at
// mem.
func (b *Builder) VPINSRDMem(dst, x XReg, mem string, lane int) *Builder {
	checkLane("VPINSRD", lane, 4)
	b.yinsn("VPINSRD $%d, %s, %s, %s", lane, mem, x, dst)
	return b
}

// VPINSRQMem emits dst = x with its 64-bit lane (0 or 1) replaced by the word
// at mem.
func (b *Builder) VPINSRQMem(dst, x XReg, mem string, lane int) *Builder {
	checkLane("VPINSRQ", lane, 2)
	b.yinsn("VPINSRQ $%d, %s, %s, %s", lane, mem, x, dst)
	return b
}

// VPEXTRDStore emits a store of the 32-bit lane (0..3) of src.
func (b *Builder) VPEXTRDStore(mem string, src XReg, lane int) *Builder {
	checkLane("VPEXTRD", lane, 4)
	b.yinsn("VPEXTRD $%d, %s, %s", lane, src, mem)
	return b
}

// VPEXTRQStore emits a store of the 64-bit lane (0 or 1) of src.
func (b *Builder) VPEXTRQStore(mem string, src XReg, lane int) *Builder {
	checkLane("VPEXTRQ", lane, 2)
	b.yinsn("VPEXTRQ $%d, %s, %s", lane, src, mem)
	return b
}

// VEXTRACTI128Store is VEXTRACTI128 with a 16-byte memory destination.
func (b *Builder) VEXTRACTI128Store(mem string, src YReg, half int) *Builder {
	checkLane("VEXTRACTI128", half, 2)
	b.yinsn("VEXTRACTI128 $%d, %s, %s", half, src, mem)
	return b
}

// VPERMQ permutes the four 64-bit words of src across both halves: word i of
// dst is word (imm >> 2i) & 3 of src.
func (b *Builder) VPERMQ(imm uint8, dst, src YReg) *Builder {
	b.yinsn("VPERMQ $0x%02X, %s, %s", imm, src, dst)
	return b
}

// VPSRAWReg is VPSRAW with the count, for every lane, in the low 64 bits of
// count. Unlike the immediate form nothing bounds it: above 15 each lane fills
// with its sign.
func (b *Builder) VPSRAWReg(dst, x VReg, count XReg) *Builder {
	sameWidth("VPSRAW", dst, x)
	b.yinsn("VPSRAW %s, %s, %s", count, x, dst)
	return b
}

// VPSRADReg is VPSRAD with the count, for every lane, in the low 64 bits of
// count; above 31 each lane fills with its sign.
func (b *Builder) VPSRADReg(dst, x VReg, count XReg) *Builder {
	sameWidth("VPSRAD", dst, x)
	b.yinsn("VPSRAD %s, %s, %s", count, x, dst)
	return b
}

// VPMADDWD is VPMADDWDMem with both sources in registers:
// dst[j] = x[2j]*y[2j] + x[2j+1]*y[2j+1].
func (b *Builder) VPMADDWD(dst, x, y VReg) *Builder { return b.vexw3("VPMADDWD", dst, x, y) }
