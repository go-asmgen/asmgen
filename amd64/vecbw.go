package amd64

import "fmt"

// ----------------------------------------------------------------------------
// Byte- and word-lane vector ops (AVX2), on 128-bit (XReg) or 256-bit (YReg)
// registers
// ----------------------------------------------------------------------------

// XReg names one of the sixteen 128-bit registers X0..X15. Like YReg it is
// checked at generation time: X16 panics here, not in the assembler.
type XReg uint8

// The sixteen XMM registers.
const (
	X0 XReg = iota
	X1
	X2
	X3
	X4
	X5
	X6
	X7
	X8
	X9
	X10
	X11
	X12
	X13
	X14
	X15
)

// String returns the Plan 9 name of the register.
func (x XReg) String() string {
	if x > X15 {
		panic(fmt.Sprintf("amd64: invalid XMM register %d", uint8(x)))
	}
	return fmt.Sprintf("X%d", uint8(x))
}

// VReg is a vector register the VEX integer ops accept at either width: an
// XReg (128 bits) or a YReg (256 bits). All the registers of one instruction
// must have the same width; a mix panics at generation time. The unexported
// method keeps the set closed (ZReg is not a VReg: its ops are the *512 ones).
type VReg interface {
	String() string
	vecBits() int
}

func (XReg) vecBits() int { return 128 }
func (YReg) vecBits() int { return 256 }

// vexw3 is vex3 for a VReg trio: "mnemonic y, x, dst", dst = x op y in Intel
// order, after checking that the three registers have one width.
func (b *Builder) vexw3(mnemonic string, dst, x, y VReg) *Builder {
	sameWidth(mnemonic, dst, x, y)
	b.yinsn("%s %s, %s, %s", mnemonic, y, x, dst)
	return b
}

func sameWidth(mnemonic string, rs ...VReg) {
	for _, r := range rs[1:] {
		if r.vecBits() != rs[0].vecBits() {
			panic(fmt.Sprintf("amd64: %s mixes %d-bit and %d-bit registers", mnemonic, rs[0].vecBits(), r.vecBits()))
		}
	}
}

// VPMADDUBSW multiplies the unsigned bytes of x by the signed bytes of y and
// adds each adjacent pair of 16-bit products with signed saturation into a
// 16-bit lane of dst: dst[j] = sat16(x[2j]*y[2j] + x[2j+1]*y[2j+1]). The
// unsigned operand is x, the signed one y (Intel order, as every method here).
func (b *Builder) VPMADDUBSW(dst, x, y VReg) *Builder { return b.vexw3("VPMADDUBSW", dst, x, y) }

// VPADDSW emits dst = x + y on each 16-bit lane, signed saturating.
func (b *Builder) VPADDSW(dst, x, y VReg) *Builder { return b.vexw3("VPADDSW", dst, x, y) }

// VPMINSW emits the signed 16-bit minimum per lane, dst = min(x, y).
func (b *Builder) VPMINSW(dst, x, y VReg) *Builder { return b.vexw3("VPMINSW", dst, x, y) }

// VPMAXSW emits the signed 16-bit maximum per lane, dst = max(x, y).
func (b *Builder) VPMAXSW(dst, x, y VReg) *Builder { return b.vexw3("VPMAXSW", dst, x, y) }

// VPACKUSWB narrows the signed 16-bit lanes of x and y to bytes with unsigned
// saturation (the clip to 0..255): inside each 128-bit half, the low eight
// bytes of dst come from x and the high eight from y.
func (b *Builder) VPACKUSWB(dst, x, y VReg) *Builder { return b.vexw3("VPACKUSWB", dst, x, y) }

// VPUNPCKLBW interleaves the low eight bytes of each 128-bit half of x and y:
// dst = x0 y0 x1 y1 ... x7 y7 (per half).
func (b *Builder) VPUNPCKLBW(dst, x, y VReg) *Builder { return b.vexw3("VPUNPCKLBW", dst, x, y) }

// VPUNPCKHBW interleaves the high eight bytes of each 128-bit half of x and y:
// dst = x8 y8 ... x15 y15 (per half).
func (b *Builder) VPUNPCKHBW(dst, x, y VReg) *Builder { return b.vexw3("VPUNPCKHBW", dst, x, y) }

// VPAVGB emits the rounded unsigned byte average per lane,
// dst = (x + y + 1) >> 1.
func (b *Builder) VPAVGB(dst, x, y VReg) *Builder { return b.vexw3("VPAVGB", dst, x, y) }

// VPAVGBMem is VPAVGB with the second source in memory (mem is a Plan 9
// operand such as "(DI)"; it must be 16 bytes for X, 32 for Y, and need not be
// aligned under VEX).
func (b *Builder) VPAVGBMem(dst, x VReg, mem string) *Builder {
	sameWidth("VPAVGB", dst, x)
	b.yinsn("VPAVGB %s, %s, %s", mem, x, dst)
	return b
}

// VPSHUFB emits the per-128-bit-half byte shuffle: byte i of dst is zero when
// bit 7 of ctrl byte i is set, else the byte of the same half of src selected
// by the low four bits of ctrl byte i. Intel order: dst, src, ctrl. (The ZMM
// form is VPSHUFB512.)
func (b *Builder) VPSHUFB(dst, src, ctrl VReg) *Builder { return b.vexw3("VPSHUFB", dst, src, ctrl) }

// VPSRAW emits dst = x >> n (arithmetic) on each 16-bit lane, 0 <= n <= 15
// (the hardware also takes larger counts, which fill with the sign; they are
// refused here as the 32-bit shifts are, so a typo cannot pass for a mask).
func (b *Builder) VPSRAW(dst, x VReg, n int) *Builder {
	if n < 0 || n > 15 {
		panic(fmt.Sprintf("amd64: 16-bit lane shift count %d out of 0..15", n))
	}
	sameWidth("VPSRAW", dst, x)
	b.yinsn("VPSRAW $%d, %s, %s", n, x, dst)
	return b
}

// VPBROADCASTW emits dst = the 16-bit word at mem in every lane.
func (b *Builder) VPBROADCASTW(dst VReg, mem string) *Builder {
	b.yinsn("VPBROADCASTW %s, %s", mem, dst)
	return b
}

// VMOVD emits a 32-bit load into the low lane of dst, the rest zeroed.
func (b *Builder) VMOVD(dst XReg, mem string) *Builder {
	b.yinsn("VMOVD %s, %s", mem, dst)
	return b
}

// VMOVDStore emits a 32-bit store of the low lane of src.
func (b *Builder) VMOVDStore(mem string, src XReg) *Builder {
	b.yinsn("VMOVD %s, %s", src, mem)
	return b
}

// VMOVQ emits a 64-bit load into the low lane of dst, the rest zeroed.
func (b *Builder) VMOVQ(dst XReg, mem string) *Builder {
	b.yinsn("VMOVQ %s, %s", mem, dst)
	return b
}

// VMOVQStore emits a 64-bit store of the low lane of src.
func (b *Builder) VMOVQStore(mem string, src XReg) *Builder {
	b.yinsn("VMOVQ %s, %s", src, mem)
	return b
}
