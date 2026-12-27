//go:build amd64

package fft

import (
	"math"
	"math/cmplx"
	"math/rand/v2"
	"os"
	"testing"
)

// table16 is the constants table of the forward radix-16 passes, at the offsets
// gen.go gives: Sign, H, the four R16 cosines, the four ss rows (s = -1).
func table16() []float64 {
	nz := math.Copysign(0, -1)
	c, s, h := math.Cos(math.Pi/8), math.Sin(math.Pi/8), math.Sqrt2/2
	t := []float64{0, nz, 0, nz}
	for _, v := range []float64{h, c, s, -h, -c} {
		t = append(t, v, v, v, v)
	}
	// ss = s·sin θ for e = 1, 2 (and 6), 3 and 9.
	for _, ss := range []float64{-s, -h, -c, s} {
		t = append(t, -ss, ss, -ss, ss)
	}
	return t
}

var variants16 = []struct {
	name   string
	fma    bool
	plain  func(cc, ch *complex128, k *float64, l1 int)
	scaled func(cc, ch *complex128, k *float64, l1 int, s float64)
}{
	{"default", false, last16, last16s},
	{"fma", true, last16FMA, last16sFMA},
}

// need16 is need, plus FMA for the fused kernels, under the same CI rule.
func need16(t *testing.T, fma bool) {
	t.Helper()
	need(t)
	if !fma || hasFMA() {
		return
	}
	if os.Getenv("CI") != "" {
		t.Fatal("no FMA on a CI runner: the FMA radix-16 kernels would go unexecuted")
	}
	t.Skip("no FMA")
}

// TestLast16DFT checks the unscaled passes against a direct forward 16-point
// DFT per block.
func TestLast16DFT(t *testing.T) {
	k := table16()
	for _, v := range variants16 {
		t.Run(v.name, func(t *testing.T) {
			need16(t, v.fma)
			for _, l1 := range l1s12 {
				in := values(16*l1, uint64(l1))
				out := make([]complex128, 16*l1)
				v.plain(&in[0], &out[0], &k[0], l1)
				for i := 0; i < l1; i++ {
					for m := 0; m < 16; m++ {
						var acc complex128
						for j := 0; j < 16; j++ {
							acc += in[i*16+j] * cmplx.Rect(1, -2*math.Pi*float64(j*m%16)/16)
						}
						if d := cmplx.Abs(out[m*l1+i] - acc); d > 1e-12 {
							t.Fatalf("l1=%d block %d bin %d: error %g against the DFT", l1, i, m, d)
						}
					}
				}
			}
		})
	}
}

// TestLast16Scaled checks each scaled pass == its unscaled pass times s, bit
// for bit, on every output, for even and odd l1 (the 128-bit tail) and the
// scalars of TestLast12Scaled; that no store lands outside dst; and that the
// input is not modified.
func TestLast16Scaled(t *testing.T) {
	k := table16()
	scales := []float64{1.0 / 1024, 1.0 / 1296, 1, -1, 0, math.Copysign(0, -1), math.Inf(1), math.Inf(-1),
		math.NaN(), math.SmallestNonzeroFloat64, 1e300, -1e300, 1e-300, -1e-300}
	canary := complex(12345.678, -987.25)
	for _, v := range variants16 {
		t.Run(v.name, func(t *testing.T) {
			need16(t, v.fma)
			r := rand.New(rand.NewPCG(1, 2))
			for _, l1 := range l1s12 {
				n := 16 * l1
				for _, s := range scales {
					for trial := 0; trial < 3; trial++ {
						in := make([]complex128, n)
						for i := range in {
							in[i] = complex(r.NormFloat64()*math.Exp2(float64(r.IntN(40)-20)), r.NormFloat64())
						}
						keep := append([]complex128(nil), in...)
						plain := make([]complex128, n+2*guard12)
						scaled := make([]complex128, n+2*guard12)
						for i := range plain {
							plain[i], scaled[i] = canary, canary
						}
						v.plain(&in[0], &plain[guard12], &k[0], l1)
						v.scaled(&in[0], &scaled[guard12], &k[0], l1, s)
						for i := 0; i < guard12; i++ {
							for _, g := range []complex128{plain[i], plain[n+guard12+i], scaled[i], scaled[n+guard12+i]} {
								if !same(g, canary) {
									t.Fatalf("l1=%d s=%v: store outside dst (guard %d)", l1, s, i)
								}
							}
						}
						for i := 0; i < n; i++ {
							u := plain[guard12+i]
							want := complex(real(u)*s, imag(u)*s)
							if got := scaled[guard12+i]; !same(got, want) {
								t.Fatalf("l1=%d s=%v i=%d: got %v, want %v (unscaled %v)", l1, s, i, got, want, u)
							}
						}
						for i := range in {
							if !same(in[i], keep[i]) {
								t.Fatalf("l1=%d s=%v: input modified at %d", l1, s, i)
							}
						}
					}
				}
			}
		})
	}
}
