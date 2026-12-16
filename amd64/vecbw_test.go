package amd64

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func vecbwBuilder() *Builder {
	b := ymmBuilder()
	b.VPMADDUBSW(Y1, Y2, Y3).VPADDSW(Y4, Y5, Y6).VPMINSW(Y7, Y8, Y9).VPMAXSW(Y10, Y11, Y12).
		VPACKUSWB(Y13, Y14, Y15).VPUNPCKLBW(Y0, Y1, Y2).VPUNPCKHBW(Y3, Y4, Y5).
		VPAVGB(Y6, Y7, Y8).VPAVGBMem(Y9, Y10, "32(DI)").VPSHUFB(Y11, Y12, Y13).
		VPSRAW(Y14, Y15, 7).VPBROADCASTW(Y0, "2(AX)").
		VMOVDQU(Y1, "(SI)(R11*1)").VMOVDQUStore("(DI)(R11*1)", Y2).
		VPMADDUBSW(X1, X2, X3).VPADDSW(X4, X5, X6).VPMINSW(X7, X8, X9).VPMAXSW(X10, X11, X12).
		VPACKUSWB(X13, X14, X15).VPUNPCKLBW(X0, X1, X2).VPUNPCKHBW(X3, X4, X5).
		VPAVGB(X6, X7, X8).VPAVGBMem(X9, X10, "(DI)").VPSHUFB(X11, X12, X13).
		VPSRAW(X14, X15, 15).VPBROADCASTW(X0, "(AX)").
		VMOVDQU(X1, "16(SI)").VMOVDQUStore("(DI)", X2).
		VMOVD(X3, "(SI)").VMOVDStore("4(DI)", X4).VMOVQ(X5, "(SI)").VMOVQStore("8(DI)", X6)
	return b
}

var vecbwWant = []string{
	"VPMADDUBSW Y3, Y2, Y1",
	"VPADDSW Y6, Y5, Y4",
	"VPMINSW Y9, Y8, Y7",
	"VPMAXSW Y12, Y11, Y10",
	"VPACKUSWB Y15, Y14, Y13",
	"VPUNPCKLBW Y2, Y1, Y0",
	"VPUNPCKHBW Y5, Y4, Y3",
	"VPAVGB Y8, Y7, Y6",
	"VPAVGB 32(DI), Y10, Y9",
	"VPSHUFB Y13, Y12, Y11",
	"VPSRAW $7, Y15, Y14",
	"VPBROADCASTW 2(AX), Y0",
	"VMOVDQU (SI)(R11*1), Y1",
	"VMOVDQU Y2, (DI)(R11*1)",
	"VPMADDUBSW X3, X2, X1",
	"VPADDSW X6, X5, X4",
	"VPMINSW X9, X8, X7",
	"VPMAXSW X12, X11, X10",
	"VPACKUSWB X15, X14, X13",
	"VPUNPCKLBW X2, X1, X0",
	"VPUNPCKHBW X5, X4, X3",
	"VPAVGB X8, X7, X6",
	"VPAVGB (DI), X10, X9",
	"VPSHUFB X13, X12, X11",
	"VPSRAW $15, X15, X14",
	"VPBROADCASTW (AX), X0",
	"VMOVDQU 16(SI), X1",
	"VMOVDQU X2, (DI)",
	"VMOVD (SI), X3",
	"VMOVD X4, 4(DI)",
	"VMOVQ (SI), X5",
	"VMOVQ X6, 8(DI)",
}

// TestVecBWOperandOrder pins the Intel-to-Plan 9 reversal and the memory
// forms of every byte/word op, at both widths.
func TestVecBWOperandOrder(t *testing.T) {
	checkInsns(t, vecbwBuilder(), vecbwWant)
}

func TestXRegString(t *testing.T) {
	if X0.String() != "X0" || X15.String() != "X15" {
		t.Fatalf("got %s %s", X0, X15)
	}
	mustPanic(t, "invalid XMM", func() { _ = XReg(16).String() })
}

func TestVecBWRefusals(t *testing.T) {
	b := ymmBuilder()
	mustPanic(t, "out of 0..15", func() { b.VPSRAW(Y0, Y0, 16) })
	mustPanic(t, "out of 0..15", func() { b.VPSRAW(X0, X0, -1) })
	mustPanic(t, "mixes", func() { b.VPADDSW(X0, Y1, Y2) })
	mustPanic(t, "mixes", func() { b.VPSHUFB(Y0, Y1, X2) })
	mustPanic(t, "mixes", func() { b.VPAVGBMem(X0, Y1, "(AX)") })
	mustPanic(t, "invalid XMM", func() { b.VPADDSW(XReg(16), X0, X0) })
	mustPanic(t, "invalid XMM", func() { b.VMOVD(XReg(16), "(AX)") })
	mustPanic(t, "invalid YMM", func() { b.VPBROADCASTW(YReg(16), "(AX)") })
}

// TestVecBWAssemblesAndDisassembles hands the text to cmd/asm and reads it
// back with objdump: each instruction must assemble, and the disassembly must
// name the same mnemonic and registers, which checks the operand order against
// the Go assembler's own decoder rather than against this package's idea of it.
func TestVecBWAssemblesAndDisassembles(t *testing.T) {
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Skipf("no go command to assemble with: %v", err)
	}
	dir := t.TempDir()
	s, o := filepath.Join(dir, "k.s"), filepath.Join(dir, "k.o")
	if err := os.WriteFile(s, []byte("#include \"textflag.h\"\n"+vecbwBuilder().Func().String()+"\tRET\n"), 0o644); err != nil {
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
		// "  k.s:12  0x5  c5f5fc..  VPADDSW Y3, Y2, Y1"
		if len(f) >= 4 && strings.HasPrefix(f[1], "0x") {
			got = append(got, strings.Join(f[3:], " "))
		}
	}
	if len(got) != len(vecbwWant)+1 { // + RET
		t.Fatalf("objdump shows %d instructions, want %d:\n%s", len(got), len(vecbwWant)+1, strings.Join(got, "\n"))
	}
	for i, w := range vecbwWant {
		if canonAsm(got[i]) != canonAsm(w) {
			t.Errorf("insn %d: assembled %q reads back as %q", i, w, got[i])
		}
	}
}

// canonAsm removes the spelling differences between the assembler's input and
// the disassembler's output: numbers are decimal ($0x7 is $7, 0x10(SI) is
// 16(SI)) and a zero displacement is omitted (0(SI) is (SI)).
func canonAsm(s string) string {
	fields := strings.Fields(strings.ReplaceAll(s, ",", " "))
	for i, f := range fields {
		imm := strings.HasPrefix(f, "$")
		f = strings.TrimPrefix(f, "$")
		disp, rest, mem := strings.Cut(f, "(")
		if !mem {
			disp, rest = f, ""
		} else {
			rest = "(" + rest
		}
		if n, err := strconv.ParseInt(disp, 0, 64); err == nil {
			disp = strconv.FormatInt(n, 10)
			if mem && n == 0 {
				disp = ""
			}
		}
		if imm {
			disp = "$" + disp
		}
		fields[i] = disp + rest
	}
	return strings.Join(fields, " ")
}
