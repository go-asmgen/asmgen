package arm64

import (
	"fmt"
	"strings"
	"testing"
)

// neonIntGolden (neonint_golden_test.go) was produced like vfpGolden: by the
// system assembler (Apple clang's `as -arch arm64`, read back with `otool -t`)
// from the A64 line in each comment.
func TestVectorIntegerEncodings(t *testing.T) {
	b := NewFunc("k", Layout(nil, nil, nil, nil), 0)
	for _, g := range neonIntGolden {
		r := g.regs
		gpr := func(i int) string { return fmt.Sprintf("R%d", r[i]) }
		switch g.op {
		case "urhadd8b":
			b.VURHADD8B(r[0], r[1], r[2])
		case "umull8h":
			b.VUMULL8H(r[0], r[1], r[2])
		case "umlal8h":
			b.VUMLAL8H(r[0], r[1], r[2])
		case "mul8h":
			b.VMUL8H(r[0], r[1], r[2])
		case "mla8h":
			b.VMLA8H(r[0], r[1], r[2])
		case "orr16b":
			b.VORR16B(r[0], r[1], r[2])
		case "srshr8h":
			b.VSRSHR8H(r[0], r[1], r[2])
		case "xtn8b":
			b.VXTN8B(r[0], r[1])
		case "dup8b":
			b.VDUP8B(r[0], gpr(1))
		case "dup8h":
			b.VDUP8H(r[0], gpr(1))
		case "ld1":
			b.VLD1x8B(r[0], gpr(1))
		case "st1":
			b.VST1x8B(r[0], gpr(1))
		case "inss":
			b.VMOVInsS(r[0], r[1], gpr(2))
		case "exts":
			b.VMOVExtS(gpr(2), r[0], r[1])
		case "insh":
			b.VMOVInsH(r[0], r[1], gpr(2))
		case "exth":
			b.VMOVExtH(gpr(2), r[0], r[1])
		default:
			t.Fatalf("golden row %q has no method", g.op)
		}
	}
	src := b.Func().String()
	got := assembleArm64(t, src)
	if len(got) < len(neonIntGolden) {
		t.Fatalf("cmd/asm produced %d words for %d instructions:\n%s", len(got), len(neonIntGolden), src)
	}
	lines := strings.Split(strings.TrimSpace(src), "\n")[1:]
	for i, g := range neonIntGolden {
		if got[i] != g.want {
			t.Errorf("%s %v: %q assembled to %#08x, the system assembler gives %#08x",
				g.op, g.regs, strings.TrimSpace(lines[i]), got[i], g.want)
		}
	}
}

func TestVectorIntegerRefusals(t *testing.T) {
	for i, f := range []func(*Builder){
		func(b *Builder) { b.VURHADD8B(32, 0, 0) },
		func(b *Builder) { b.VUMULL8H(0, -1, 0) },
		func(b *Builder) { b.VMLA8H(0, 0, 32) },
		func(b *Builder) { b.VSRSHR8H(32, 0, 1) },
		func(b *Builder) { b.VSRSHR8H(0, 32, 1) },
		func(b *Builder) { b.VSRSHR8H(0, 0, 0) },
		func(b *Builder) { b.VSRSHR8H(0, 0, 17) },
		func(b *Builder) { b.VXTN8B(32, 0) },
		func(b *Builder) { b.VXTN8B(0, -1) },
		func(b *Builder) { b.VDUP8B(32, "R0") },
		func(b *Builder) { b.VLD1x8B(-1, "R0") },
		func(b *Builder) { b.VST1x8B(32, "R0") },
		func(b *Builder) { b.VMOVInsS(32, 0, "R0") },
		func(b *Builder) { b.VMOVInsS(0, 4, "R0") },
		func(b *Builder) { b.VMOVInsH(0, 8, "R0") },
		func(b *Builder) { b.VMOVExtS("R0", 0, -1) },
		func(b *Builder) { b.VMOVExtH("R0", 0, 8) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("case %d: an operand out of range was emitted instead of refused", i)
				}
			}()
			f(NewFunc("k", Layout(nil, nil, nil, nil), 0))
		}()
	}
}
