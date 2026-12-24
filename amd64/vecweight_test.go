package amd64

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func vecweightBuilder() *Builder {
	b := ymmBuilder()
	b.VPBROADCASTWReg(Y10, X9).VPBROADCASTWReg(X10, X9).
		VPINSRDMem(X1, X2, "(SI)(CX*1)", 1).VPINSRDMem(X3, X4, "(DI)", 3).
		VPINSRQMem(X5, X6, "(SI)(CX*1)", 1).VPINSRQMem(X7, X8, "8(R10)", 0).
		VPEXTRDStore("(DI)(DX*1)", X0, 1).VPEXTRDStore("(R9)", X12, 3).
		VPEXTRQStore("(DI)(DX*1)", X0, 1).VPEXTRQStore("(R9)", X12, 0).
		VEXTRACTI128Store("(DI)(DX*1)", Y2, 1).VEXTRACTI128Store("(AX)", Y12, 0).
		VPERMQ(0xD8, Y2, Y3).VPERMQ(0x01, Y12, Y13).
		VPSRAWReg(Y1, Y2, X13).VPSRAWReg(X1, X2, X13).
		VPSRADReg(Y3, Y4, X13).VPSRADReg(X3, X4, X13).
		VPMADDWD(Y2, Y3, Y10).VPMADDWD(X2, X3, X10).
		VPUNPCKLQDQ(X1, X2, X3).VPUNPCKLQDQ(Y1, Y2, Y3)
	return b
}

var vecweightWant = []string{
	"VPBROADCASTW X9, Y10",
	"VPBROADCASTW X9, X10",
	"VPINSRD $1, (SI)(CX*1), X2, X1",
	"VPINSRD $3, (DI), X4, X3",
	"VPINSRQ $1, (SI)(CX*1), X6, X5",
	"VPINSRQ $0, 8(R10), X8, X7",
	"VPEXTRD $1, X0, (DI)(DX*1)",
	"VPEXTRD $3, X12, (R9)",
	"VPEXTRQ $1, X0, (DI)(DX*1)",
	"VPEXTRQ $0, X12, (R9)",
	"VEXTRACTI128 $1, Y2, (DI)(DX*1)",
	"VEXTRACTI128 $0, Y12, (AX)",
	"VPERMQ $0xD8, Y3, Y2",
	"VPERMQ $0x01, Y13, Y12",
	"VPSRAW X13, Y2, Y1",
	"VPSRAW X13, X2, X1",
	"VPSRAD X13, Y4, Y3",
	"VPSRAD X13, X4, X3",
	"VPMADDWD Y10, Y3, Y2",
	"VPMADDWD X10, X3, X2",
	"VPUNPCKLQDQ X3, X2, X1",
	"VPUNPCKLQDQ Y3, Y2, Y1",
}

// TestVecWeightOperandOrder pins the Intel-to-Plan 9 reversal, the memory forms
// and the immediates.
func TestVecWeightOperandOrder(t *testing.T) {
	checkInsns(t, vecweightBuilder(), vecweightWant)
}

func TestVecWeightRefusals(t *testing.T) {
	b := ymmBuilder()
	mustPanic(t, "out of 0..3", func() { b.VPINSRDMem(X0, X0, "(AX)", 4) })
	mustPanic(t, "out of 0..3", func() { b.VPINSRDMem(X0, X0, "(AX)", -1) })
	mustPanic(t, "out of 0..1", func() { b.VPINSRQMem(X0, X0, "(AX)", 2) })
	mustPanic(t, "out of 0..1", func() { b.VPINSRQMem(X0, X0, "(AX)", -1) })
	mustPanic(t, "out of 0..3", func() { b.VPEXTRDStore("(AX)", X0, 4) })
	mustPanic(t, "out of 0..3", func() { b.VPEXTRDStore("(AX)", X0, -1) })
	mustPanic(t, "out of 0..1", func() { b.VPEXTRQStore("(AX)", X0, 2) })
	mustPanic(t, "out of 0..1", func() { b.VPEXTRQStore("(AX)", X0, -1) })
	mustPanic(t, "out of 0..1", func() { b.VEXTRACTI128Store("(AX)", Y0, 2) })
	mustPanic(t, "out of 0..1", func() { b.VEXTRACTI128Store("(AX)", Y0, -1) })
	mustPanic(t, "mixes", func() { b.VPSRAWReg(X0, Y1, X2) })
	mustPanic(t, "mixes", func() { b.VPSRADReg(Y0, X1, X2) })
	mustPanic(t, "mixes", func() { b.VPMADDWD(Y0, Y1, X2) })
	mustPanic(t, "mixes", func() { b.VPUNPCKLQDQ(X0, X1, Y2) })
	mustPanic(t, "invalid XMM", func() { b.VPBROADCASTWReg(Y0, XReg(16)) })
	mustPanic(t, "invalid XMM", func() { b.VPSRAWReg(Y0, Y0, XReg(16)) })
	mustPanic(t, "invalid XMM", func() { b.VPINSRDMem(XReg(16), X0, "(AX)", 0) })
	mustPanic(t, "invalid YMM", func() { b.VPERMQ(0, YReg(16), Y0) })
	mustPanic(t, "invalid YMM", func() { b.VEXTRACTI128Store("(AX)", YReg(16), 0) })
}

// TestVecWeightAssemblesAndDisassembles reads every instruction back through
// cmd/asm and objdump, as TestVecBWAssemblesAndDisassembles does.
func TestVecWeightAssemblesAndDisassembles(t *testing.T) {
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Skipf("no go command to assemble with: %v", err)
	}
	dir := t.TempDir()
	s, o := filepath.Join(dir, "k.s"), filepath.Join(dir, "k.o")
	if err := os.WriteFile(s, []byte("#include \"textflag.h\"\n"+vecweightBuilder().Func().String()+"\tRET\n"), 0o644); err != nil {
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
	if len(got) != len(vecweightWant)+1 { // + RET
		t.Fatalf("objdump shows %d instructions, want %d:\n%s", len(got), len(vecweightWant)+1, strings.Join(got, "\n"))
	}
	for i, w := range vecweightWant {
		if canonAsm(got[i]) != canonAsm(w) {
			t.Errorf("insn %d: assembled %q reads back as %q", i, w, got[i])
		}
	}
}
