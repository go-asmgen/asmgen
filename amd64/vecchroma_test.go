package amd64

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func vecchromaBuilder() *Builder {
	b := ymmBuilder()
	b.VPSRLW(X5, X6, 6).VPSRLW(Y1, Y12, 15).VPSRLW(X9, X9, 0).
		VPEXTRWStore("(DI)", X5, 0).VPEXTRWStore("(DI)(DX*1)", X12, 7)
	return b
}

var vecchromaWant = []string{
	"VPSRLW $6, X6, X5",
	"VPSRLW $15, Y12, Y1",
	"VPSRLW $0, X9, X9",
	"VPEXTRW $0, X5, (DI)",
	"VPEXTRW $7, X12, (DI)(DX*1)",
}

func TestVecChromaOperandOrder(t *testing.T) {
	checkInsns(t, vecchromaBuilder(), vecchromaWant)
}

func TestVecChromaRefusals(t *testing.T) {
	b := ymmBuilder()
	mustPanic(t, "out of 0..15", func() { b.VPSRLW(X0, X0, 16) })
	mustPanic(t, "out of 0..15", func() { b.VPSRLW(X0, X0, -1) })
	mustPanic(t, "mixes", func() { b.VPSRLW(X0, Y1, 1) })
	mustPanic(t, "invalid XMM", func() { b.VPSRLW(XReg(16), X0, 1) })
	mustPanic(t, "out of 0..7", func() { b.VPEXTRWStore("(AX)", X0, 8) })
	mustPanic(t, "out of 0..7", func() { b.VPEXTRWStore("(AX)", X0, -1) })
	mustPanic(t, "invalid XMM", func() { b.VPEXTRWStore("(AX)", XReg(16), 0) })
}

// TestVecChromaAssemblesAndDisassembles reads every instruction back through
// cmd/asm and objdump, as TestVecWeightAssemblesAndDisassembles does.
func TestVecChromaAssemblesAndDisassembles(t *testing.T) {
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Skipf("no go command to assemble with: %v", err)
	}
	dir := t.TempDir()
	s, o := filepath.Join(dir, "k.s"), filepath.Join(dir, "k.o")
	if err := os.WriteFile(s, []byte("#include \"textflag.h\"\n"+vecchromaBuilder().Func().String()+"\tRET\n"), 0o644); err != nil {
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
	if len(got) != len(vecchromaWant)+1 { // + RET
		t.Fatalf("objdump shows %d instructions, want %d:\n%s", len(got), len(vecchromaWant)+1, strings.Join(got, "\n"))
	}
	for i, w := range vecchromaWant {
		if canonAsm(got[i]) != canonAsm(w) {
			t.Errorf("insn %d: assembled %q reads back as %q", i, w, got[i])
		}
	}
}
