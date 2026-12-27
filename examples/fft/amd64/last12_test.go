//go:build amd64

package fft

import (
	"math"
	"math/cmplx"
	"math/rand/v2"
	"os"
	"testing"
)

// need skips without AVX2, but fails under CI: a silent skip there would
// leave last12 and last12s unexecuted, which is the gap this file closes.
func need(t *testing.T) {
	t.Helper()
	if hasAVX2() {
		return
	}
	if os.Getenv("CI") != "" {
		t.Fatal("no AVX2 on a CI runner: last12 and last12s would go unexecuted")
	}
	t.Skip("no AVX2")
}

// table12 is the constants table of the radix-12 passes: Sign at 0, Half at
// 32, Sin120 at 64 (see gen.go).
func table12() []float64 {
	s := math.Sin(math.Pi / 3)
	nz := math.Copysign(0, -1)
	return []float64{0, nz, 0, nz, 0.5, 0.5, 0.5, 0.5, s, s, s, s}
}

const guard12 = 16

// l1s covers an even and an odd l1, so both the two-blocks-per-register loop
// and the 128-bit tail run.
var l1s12 = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 15, 16, 17, 107, 108, 109}

// TestLast12DFT checks the unscaled pass against a direct 12-point DFT per
// block. The pass's sign convention is not assumed: the better of the two
// must match, the other being the conjugate transform.
func TestLast12DFT(t *testing.T) {
	need(t)
	k := table12()
	for _, l1 := range l1s12 {
		in := values(12*l1, uint64(l1))
		out := make([]complex128, 12*l1)
		last12(&in[0], &out[0], &k[0], l1)
		best := math.Inf(1)
		for _, sign := range []float64{-1, 1} {
			worst := 0.0
			for i := 0; i < l1; i++ {
				for m := 0; m < 12; m++ {
					var acc complex128
					for j := 0; j < 12; j++ {
						acc += in[i*12+j] * cmplx.Rect(1, sign*2*math.Pi*float64(j*m)/12)
					}
					worst = max(worst, cmplx.Abs(out[m*l1+i]-acc))
				}
			}
			best = min(best, worst)
		}
		if best > 1e-13 {
			t.Errorf("l1=%d: max error %g against the DFT", l1, best)
		}
	}
}

// TestLast12Scaled checks last12s == last12 times s, bit for bit, for scalars
// that include signed zeros, Inf, NaN, a denormal and the extremes; that no
// store lands outside dst; and that the input is not modified.
func TestLast12Scaled(t *testing.T) {
	need(t)
	k := table12()
	r := rand.New(rand.NewPCG(1, 2))
	scales := []float64{1.0 / 1296, 1, -1, 0, math.Copysign(0, -1), math.Inf(1), math.Inf(-1),
		math.NaN(), math.SmallestNonzeroFloat64, 1e300, -1e300, 1e-300, -1e-300}
	canary := complex(12345.678, -987.25)
	for _, l1 := range l1s12 {
		n := 12 * l1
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
				last12(&in[0], &plain[guard12], &k[0], l1)
				last12s(&in[0], &scaled[guard12], &k[0], l1, s)
				for i := 0; i < guard12; i++ {
					for _, v := range []complex128{plain[i], plain[n+guard12+i], scaled[i], scaled[n+guard12+i]} {
						if !same(v, canary) {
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
}
