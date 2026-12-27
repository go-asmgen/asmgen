//go:build ignore

// Command gen produces fft_amd64.s with go-asmgen's fft/amd64 builders. Run
// with: go run gen.go
package main

import (
	"fmt"
	"os"

	"github.com/go-asmgen/asmgen/amd64"
	"github.com/go-asmgen/asmgen/emit"
	fft "github.com/go-asmgen/asmgen/fft/amd64"
)

func main() {
	f := emit.NewFile("amd64")
	fft.CMulSSE2(f, "cmulSSE2")
	fft.CMulAVX2(f, "cmulAVX2")
	// The radix-4 kernels read one row of the constants table: the rotation
	// sign mask, at offset 0 (see sign in fft.go).
	k := &fft.Kernels{K: fft.Consts{Sign: 0}}
	k.Pass(f, "pass4", 4)
	k.Last(f, "last4", 4)
	// The radix-12 final pass also reads Half and Sin120; its scaled twin
	// multiplies every store by s.
	k12 := &fft.Kernels{K: fft.Consts{Sign: 0, Half: 32, Sin120: 64}}
	k12.Last(f, "last12", 12)
	k12.LastScaled(f, "last12s", 12)
	// The radix-16 final pass, default and FMA, each with its scaled twin. Its
	// table is table16 in last16_test.go.
	k16 := fft.Consts{
		Sign: 0, H: 32,
		R16C1: 64, R16S1: 96, R16NH: 128, R16NC1: 160,
		R16SS1: 192, R16SSH: 224, R16SSC1: 256, R16SSN1: 288,
	}
	for _, v := range []struct {
		suffix string
		fma    bool
	}{{"", false}, {"FMA", true}} {
		k := &fft.Kernels{K: k16, FMA: v.fma}
		k.Last(f, "last16"+v.suffix, 16)
		k.LastScaled(f, "last16s"+v.suffix, 16)
	}
	f.Add(amd64.FeatureProbe("hasAVX2", amd64.AVX2))
	f.Add(amd64.FeatureProbe("hasFMA", amd64.FMA))
	if err := os.WriteFile("fft_amd64.s", []byte(f.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("wrote fft_amd64.s")
}
