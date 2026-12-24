package amd64

import "fmt"

// ----------------------------------------------------------------------------
// Widening, word- and dword-lane vector ops (AVX2), the set a six-tap
// interpolation filter is written in
// ----------------------------------------------------------------------------

// VPMOVZXBW zero-extends the low bytes of src into the 16-bit lanes of dst:
// eight bytes for an XReg destination, sixteen for a YReg one.
func (b *Builder) VPMOVZXBW(dst VReg, src XReg) *Builder {
	b.yinsn("VPMOVZXBW %s, %s", src, dst)
	return b
}

// VPMOVZXBWMem is VPMOVZXBW reading its bytes from memory: 8 for an XReg
// destination, 16 for a YReg one.
func (b *Builder) VPMOVZXBWMem(dst VReg, mem string) *Builder {
	b.yinsn("VPMOVZXBW %s, %s", mem, dst)
	return b
}

// VPADDW emits dst = x + y on each 16-bit lane, wrapping.
func (b *Builder) VPADDW(dst, x, y VReg) *Builder { return b.vexw3("VPADDW", dst, x, y) }

// VPSUBW emits dst = x - y on each 16-bit lane, wrapping.
func (b *Builder) VPSUBW(dst, x, y VReg) *Builder { return b.vexw3("VPSUBW", dst, x, y) }

// VPMULLW emits the low 16 bits of x * y on each 16-bit lane.
func (b *Builder) VPMULLW(dst, x, y VReg) *Builder { return b.vexw3("VPMULLW", dst, x, y) }

// VPMULHRSW emits the rounded high half of the signed product per 16-bit lane,
// dst = (x*y + 1<<14) >> 15.
func (b *Builder) VPMULHRSW(dst, x, y VReg) *Builder { return b.vexw3("VPMULHRSW", dst, x, y) }

// VPMADDWDMem multiplies the signed 16-bit lanes of x by those at mem and adds
// each adjacent pair of products into a 32-bit lane of dst:
// dst[j] = x[2j]*m[2j] + x[2j+1]*m[2j+1]. mem is 16 bytes for X, 32 for Y, and
// need not be aligned under VEX.
func (b *Builder) VPMADDWDMem(dst, x VReg, mem string) *Builder {
	sameWidth("VPMADDWD", dst, x)
	b.yinsn("VPMADDWD %s, %s, %s", mem, x, dst)
	return b
}

// VPSLLW emits dst = x << n on each 16-bit lane, 0 <= n <= 15.
func (b *Builder) VPSLLW(dst, x VReg, n int) *Builder {
	if n < 0 || n > 15 {
		panic(fmt.Sprintf("amd64: 16-bit lane shift count %d out of 0..15", n))
	}
	sameWidth("VPSLLW", dst, x)
	b.yinsn("VPSLLW $%d, %s, %s", n, x, dst)
	return b
}

// VPSRAD emits dst = x >> n (arithmetic) on each 32-bit lane, 0 <= n <= 31.
func (b *Builder) VPSRAD(dst, x VReg, n int) *Builder {
	checkShift32(n)
	sameWidth("VPSRAD", dst, x)
	b.yinsn("VPSRAD $%d, %s, %s", n, x, dst)
	return b
}

// VPACKSSDW narrows the signed 32-bit lanes of x and y to 16 bits with signed
// saturation: inside each 128-bit half, the low four words of dst come from x
// and the high four from y.
func (b *Builder) VPACKSSDW(dst, x, y VReg) *Builder { return b.vexw3("VPACKSSDW", dst, x, y) }

// VPUNPCKLWD interleaves the low four 16-bit words of each 128-bit half of x
// and y: dst = x0 y0 x1 y1 x2 y2 x3 y3 (per half).
func (b *Builder) VPUNPCKLWD(dst, x, y VReg) *Builder { return b.vexw3("VPUNPCKLWD", dst, x, y) }

// VPUNPCKHWD interleaves the high four 16-bit words of each 128-bit half of x
// and y: dst = x4 y4 ... x7 y7 (per half).
func (b *Builder) VPUNPCKHWD(dst, x, y VReg) *Builder { return b.vexw3("VPUNPCKHWD", dst, x, y) }

// VEXTRACTI128 copies one 128-bit half of src into dst: half 0 is the low one,
// 1 the high one.
func (b *Builder) VEXTRACTI128(dst XReg, src YReg, half int) *Builder {
	if half < 0 || half > 1 {
		panic(fmt.Sprintf("amd64: 128-bit half %d out of 0..1", half))
	}
	b.yinsn("VEXTRACTI128 $%d, %s, %s", half, src, dst)
	return b
}

// VPBROADCASTDReg emits dst = the low 32-bit lane of src in every lane.
func (b *Builder) VPBROADCASTDReg(dst VReg, src XReg) *Builder {
	b.yinsn("VPBROADCASTD %s, %s", src, dst)
	return b
}
