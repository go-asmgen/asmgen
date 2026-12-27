//go:build amd64 || generate

// Package fft runs kernels built by go-asmgen's fft/amd64 package: the
// pointwise complex products and a 16-point FFT of two radix-4 passes.
package fft

//go:generate go run gen.go

// cmulSSE2 computes a[i] *= b[i] for i < n (fft.CMulSSE2).
func cmulSSE2(a, b *complex128, n int)

// cmulAVX2 computes dst[i] = a[i]·b[i] for i < 4·quads (fft.CMulAVX2).
func cmulAVX2(dst, a, b *complex128, quads int)

// pass4 is a radix-4 Stockham pass for ido >= 2 and last4 its final pass
// (Kernels.Pass, Kernels.Last). k is the constants table.
func pass4(cc, ch, tw *complex128, k *float64, ido, l1 int)
func last4(cc, ch *complex128, k *float64, l1 int)

// last12 is the radix-12 final pass (Kernels.Last, ido == 1) and last12s its
// twin that multiplies every store by s (Kernels.LastScaled). k is a table of
// 12 float64: Sign at 0, Half at 32, Sin120 at 64.
func last12(cc, ch *complex128, k *float64, l1 int)
func last12s(cc, ch *complex128, k *float64, l1 int, s float64)

// last16 is the radix-16 final pass (Kernels.Last, ido == 1) and last16s its
// twin that multiplies every store by s (Kernels.LastScaled); the FMA pair is
// built with Kernels.FMA. k is table16's 40 float64.
func last16(cc, ch *complex128, k *float64, l1 int)
func last16s(cc, ch *complex128, k *float64, l1 int, s float64)
func last16FMA(cc, ch *complex128, k *float64, l1 int)
func last16sFMA(cc, ch *complex128, k *float64, l1 int, s float64)

// hasFMA reports whether the CPU and the OS support FMA3, which last16FMA and
// last16sFMA need besides AVX2.
func hasFMA() bool

// hasAVX2 reports whether the CPU and the OS support AVX2, which cmulAVX2,
// pass4 and last4 need.
func hasAVX2() bool
