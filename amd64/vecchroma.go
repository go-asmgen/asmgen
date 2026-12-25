package amd64

import "fmt"

// ----------------------------------------------------------------------------
// The two AVX2 ops a bilinear interpolation kernel still lacked
// ----------------------------------------------------------------------------

// VPSRLW emits dst = x >> n (logical) on each 16-bit lane, 0 <= n <= 15 (see
// VPSRAW for the arithmetic shift and VPSRLW512 for the ZMM form).
func (b *Builder) VPSRLW(dst, x VReg, n int) *Builder {
	if n < 0 || n > 15 {
		panic(fmt.Sprintf("amd64: 16-bit lane shift count %d out of 0..15", n))
	}
	sameWidth("VPSRLW", dst, x)
	b.yinsn("VPSRLW $%d, %s, %s", n, x, dst)
	return b
}

// VPEXTRWStore emits a store of the 16-bit lane (0..7) of src.
func (b *Builder) VPEXTRWStore(mem string, src XReg, lane int) *Builder {
	checkLane("VPEXTRW", lane, 8)
	b.yinsn("VPEXTRW $%d, %s, %s", lane, src, mem)
	return b
}
