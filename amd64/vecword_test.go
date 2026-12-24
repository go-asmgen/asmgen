package amd64

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func vecwordBuilder() *Builder {
	b := ymmBuilder()
	b.VPMOVZXBW(Y1, X2).VPMOVZXBWMem(Y3, "-2(SI)(CX*1)").VPADDW(Y4, Y5, Y6).VPSUBW(Y7, Y8, Y9).
		VPMULLW(Y10, Y11, Y12).VPMULHRSW(Y13, Y14, Y15).VPMADDWDMem(Y0, Y12, "32(R14)").
		VPSLLW(Y1, Y2, 2).VPSRAD(Y3, Y4, 10).VPACKSSDW(Y0, Y0, Y3).VPUNPCKLWD(Y7, Y6, Y2).
		VPUNPCKHWD(Y7, Y6, Y2).VPADDD(Y0, Y1, Y2).VMOVDQA(Y6, Y2).VEXTRACTI128(X8, Y2, 1).
		VPBROADCASTDReg(Y9, X9).VPBROADCASTD(Y9, "(AX)").
		VPMOVZXBW(X1, X2).VPMOVZXBWMem(X3, "(SI)").VPADDW(X4, X5, X6).VPSUBW(X7, X8, X9).
		VPMULLW(X10, X11, X12).VPMULHRSW(X13, X14, X15).VPMADDWDMem(X0, X12, "(R14)").
		VPSLLW(X1, X2, 15).VPSRAD(X3, X4, 31).VPACKSSDW(X0, X0, X0).VPUNPCKLWD(X7, X6, X2).
		VPUNPCKHWD(X7, X6, X2).VPADDD(X0, X1, X2).VMOVDQA(X6, X2).VEXTRACTI128(X8, Y2, 0).
		VPBROADCASTDReg(X9, X9)
	return b
}

var vecwordWant = []string{
	"VPMOVZXBW X2, Y1",
	"VPMOVZXBW -2(SI)(CX*1), Y3",
	"VPADDW Y6, Y5, Y4",
	"VPSUBW Y9, Y8, Y7",
	"VPMULLW Y12, Y11, Y10",
	"VPMULHRSW Y15, Y14, Y13",
	"VPMADDWD 32(R14), Y12, Y0",
	"VPSLLW $2, Y2, Y1",
	"VPSRAD $10, Y4, Y3",
	"VPACKSSDW Y3, Y0, Y0",
	"VPUNPCKLWD Y2, Y6, Y7",
	"VPUNPCKHWD Y2, Y6, Y7",
	"VPADDD Y2, Y1, Y0",
	"VMOVDQA Y2, Y6",
	"VEXTRACTI128 $1, Y2, X8",
	"VPBROADCASTD X9, Y9",
	"VPBROADCASTD (AX), Y9",
	"VPMOVZXBW X2, X1",
	"VPMOVZXBW (SI), X3",
	"VPADDW X6, X5, X4",
	"VPSUBW X9, X8, X7",
	"VPMULLW X12, X11, X10",
	"VPMULHRSW X15, X14, X13",
	"VPMADDWD (R14), X12, X0",
	"VPSLLW $15, X2, X1",
	"VPSRAD $31, X4, X3",
	"VPACKSSDW X0, X0, X0",
	"VPUNPCKLWD X2, X6, X7",
	"VPUNPCKHWD X2, X6, X7",
	"VPADDD X2, X1, X0",
	"VMOVDQA X2, X6",
	"VEXTRACTI128 $0, Y2, X8",
	"VPBROADCASTD X9, X9",
}

// TestVecWordOperandOrder pins the Intel-to-Plan 9 reversal, the memory forms
// and the immediates, at both widths.
func TestVecWordOperandOrder(t *testing.T) {
	checkInsns(t, vecwordBuilder(), vecwordWant)
}

func TestVecWordRefusals(t *testing.T) {
	b := ymmBuilder()
	mustPanic(t, "out of 0..15", func() { b.VPSLLW(Y0, Y0, 16) })
	mustPanic(t, "out of 0..15", func() { b.VPSLLW(X0, X0, -1) })
	mustPanic(t, "out of 0..31", func() { b.VPSRAD(Y0, Y0, 32) })
	mustPanic(t, "out of 0..1", func() { b.VEXTRACTI128(X0, Y0, 2) })
	mustPanic(t, "out of 0..1", func() { b.VEXTRACTI128(X0, Y0, -1) })
	mustPanic(t, "mixes", func() { b.VPMADDWDMem(X0, Y1, "(AX)") })
	mustPanic(t, "mixes", func() { b.VPSLLW(X0, Y1, 1) })
	mustPanic(t, "mixes", func() { b.VPSRAD(Y0, X1, 1) })
	mustPanic(t, "mixes", func() { b.VPADDD(Y0, Y1, X2) })
	mustPanic(t, "mixes", func() { b.VMOVDQA(X0, Y1) })
	mustPanic(t, "invalid XMM", func() { b.VPMOVZXBW(Y0, XReg(16)) })
	mustPanic(t, "invalid YMM", func() { b.VEXTRACTI128(X0, YReg(16), 0) })
}

// TestVecWordAssemblesAndDisassembles reads every instruction back through
// cmd/asm and objdump, as TestVecBWAssemblesAndDisassembles does.
func TestVecWordAssemblesAndDisassembles(t *testing.T) {
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Skipf("no go command to assemble with: %v", err)
	}
	dir := t.TempDir()
	s, o := filepath.Join(dir, "k.s"), filepath.Join(dir, "k.o")
	if err := os.WriteFile(s, []byte("#include \"textflag.h\"\n"+vecwordBuilder().Func().String()+"\tRET\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		cmd := exec.Command("go", args...)
		cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=amd64")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return string(out)
	}
	run("tool", "asm", "-p", "k", "-I", filepath.Join(strings.TrimSpace(string(goroot)), "pkg", "include"), "-o", o, s)
	var got []string
	for _, line := range strings.Split(run("tool", "objdump", o), "\n") {
		f := strings.Fields(line)
		if len(f) >= 4 && strings.HasPrefix(f[1], "0x") {
			got = append(got, strings.Join(f[3:], " "))
		}
	}
	if len(got) != len(vecwordWant)+1 { // + RET
		t.Fatalf("objdump shows %d instructions, want %d:\n%s", len(got), len(vecwordWant)+1, strings.Join(got, "\n"))
	}
	for i, w := range vecwordWant {
		if canonAsm(got[i]) != canonAsm(w) {
			t.Errorf("insn %d: assembled %q reads back as %q", i, w, got[i])
		}
	}
}
