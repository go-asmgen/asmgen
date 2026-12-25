<p align="center"><img src="https://raw.githubusercontent.com/go-asmgen/brand/main/social/go-asmgen.png" alt="go-asmgen/asmgen" width="720"></p>

# go-asmgen

[![Docs](https://img.shields.io/badge/docs-mkdocs--material-0079A8)](https://go-asmgen.github.io/docs/)
[![License](https://img.shields.io/badge/license-BSD--3--Clause-blue)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.22%2B-00ADD8)](https://go.dev/dl/)
[![Status](https://img.shields.io/badge/status-6%20arches%20live-1a7f37)](#roadmap)

Ergonomic generation of Go-compatible Plan 9 assembly for **every 64-bit Go
target** — **amd64**, **arm64**, **riscv64**, **loong64**, **ppc64le**, and
**s390x**. Encoding is
delegated to the Go toolchain assembler (`cmd/asm`); go-asmgen computes the ABI0
frame layout and emits well-formed Plan 9 instruction text.

`avo` does this for amd64 by encoding instruction bytes itself — powerful, but
exactly what makes extending it to new ISAs expensive. go-asmgen instead emits
Plan 9 text and lets `cmd/asm` encode, so each architecture is just a thin
move/register surface over a **shared** ABI0 layout model ([`abi`](abi)). avo
remains the richer choice for amd64-specific work; go-asmgen's niche is **one
uniform builder across all six targets** (and it is the only such tool for the
non-amd64 ones — now including ppc64le's VSX and s390x's vector facility). The architectures differ only in their move tables:

| 8-byte int | float32 | float64 | |
|---|---|---|---|
| `MOVQ` | `MOVSS` | `MOVSD` | amd64 |
| `MOVD` | `FMOVS` | `FMOVD` | arm64 |
| `MOV` | `MOVF` | `MOVD` | riscv64 |
| `MOVV` | `MOVF` | `MOVD` | loong64 |
| `MOVD` | `FMOVS` | `FMOVD` | ppc64le |
| `MOVD` | `FMOVS` | `FMOVD` | s390x (big-endian) |

## Seventh target: wasm-SIMD (v128)

Go's compiler does not emit `v128` from Go source, and Plan 9 assembly has
no wasm dialect — so wasm-SIMD kernels have to be external, imported via
`//go:wasmimport`. The [`wasm`](wasm) package ports the same layering
pattern to a seventh target: a programmatic WAT text emitter that
`wat2wasm` compiles into `.wasm`, byte-equivalent to a hand-authored
kernel and drift-gated against the generator in consumer CI.

Thirteen kernels ship in [`examples/wasm/`](examples/wasm) (matchlen, hex,
hex_decode, popcount, toupper, memchr, isascii, utf8len, json_clean,
adler32, base64_encode, indexany4, base64_decode), each with a
golden-file test and a wazero cross-check against a Go stdlib reference.
The CI `wasm-e2e` job regenerates every kernel, drift-gates against the
committed golden, compiles via `wat2wasm`, and runs the wazero verifier
on all thirteen. See the
[wasm docs section](https://go-asmgen.github.io/docs/latest/wasm/) for
the emitter surface, kernel signatures, and the drift + regression CI
pattern used by consumers.

The wasm package was previously shipped as a standalone
`go-asmgen/wasm` module (tags v0.1.0 – v0.3.0) — that repo has since
been retired in favor of this fold. Pin
`github.com/go-asmgen/asmgen/wasm/…` and
`github.com/go-asmgen/asmgen/examples/wasm/<kernel>`.

## Status

v0 — **amd64**, **arm64**, **riscv64**, **loong64**, **ppc64le**, **s390x**,
**ABI0**. Correct for
sequences of scalars in any combination: signed/unsigned integers of 1/2/4/8
bytes, pointers, and 32/64-bit floats. Each builder selects the right move per
type and the shared layout computes ABI0 offsets (result area word-aligned,
sub-word loads sign/zero-extended). Every emitted offset and access width is
cross-checked by `go vet` asmdecl and exercised by runtime tests — natively on
amd64 and arm64, and under qemu-user for riscv64, loong64, ppc64le, and s390x
(s390x exercising the big-endian path).

**Aggregates and arrays** are supported: struct, slice, and string parameters
(fields addressed as `name_field+offset(FP)`, e.g. `s_base`/`s_len`/`s_cap`) and
fixed-size `[n]T` arrays passed by value (element-wise, `name_0…name_(n-1)`).
The layout math is architecture-independent and proven generically in `abi`'s
own tests; **amd64, arm64, riscv64, and loong64** additionally have dedicated,
runtime-tested example programs for both — see [`examples`](examples). ppc64le
and s390x don't have dedicated aggregate/array examples yet (SIMD examples
exist for all six — see below).

**SIMD** works through the `Raw` escape hatch over loaded pointers: go-asmgen lays
out the ABI0 frame and the vector body is emitted directly. Runtime-tested
packed-add on all six targets — **SSE2 + AVX2** (amd64), **NEON** (arm64),
**RVV** (riscv64), **LSX + LASX** (loong64), **VSX** (ppc64le), **vector facility**
(s390x, big-endian), up to 256-bit. See
[`examples/simd`](examples/simd).

**Stack frames and TEXT flags**: `NewFuncFlags` emits any flags (`NOSPLIT`,
`NOSPLIT|NOFRAME`, or none for the stack-growth preamble); `frameSize > 0`
reserves locals addressed `name-N(SP)`. See [`examples/frame`](examples/frame).

**CPU feature probes**: `amd64.FeatureProbe(name, amd64.AVX2)` emits the
CPUID/XGETBV gate a dispatched kernel needs in front of it, as a `func() bool`,
so a package that wants no runtime dependency does not have to hand-write CPUID
to get one. The OS half is the part hand-rolled probes drop: a CPU can report
AVX2 on a kernel that does not save YMM state. `POPCNT`, `FMA` (CPUID leaf 1,
separate from AVX2's leaf-7 bit), `AVX512F` and `AVX512DQ` are
there too (`AVX512F` also requires the OS to save opmask and ZMM state, XCR0
mask 0xE6; on macOS it answers false, since Darwin enables that state lazily;
`AVX512DQ` is F plus CPUID.7.0:EBX bit 17, what a kernel executing `KMOVB`
needs: Knights Landing has F without DQ; `AVX512BW` is F plus EBX bit 30, for
512-bit `VPSHUFB`/`VPSRLW`; `AVX512VBMI` adds ECX bit 1, for `VPERMB`; `GFNI` is
ECX bit 8 with F, for the 512-bit `VGF2P8AFFINEQB`; `AVX512VNNI` (ECX bit 11),
`AVX512VPOPCNTDQ` (ECX bit 14) and `VPCLMULQDQ` (ECX bit 10) are each ECX bit plus
F, in their 512-bit forms; `VPCLMULQDQ256` is the VEX.256 form (the same bit with
AVX and the YMM OS check, no AVX512F: Zen 3 and Alder Lake have it without
AVX-512) and `AVXVNNI` is the VEX-encoded VNNI (CPUID.7.1:EAX bit 4); `F16C` is leaf 1 ECX bit 29 with the YMM OS check, like
`FMA`; `BMI2` is CPUID.7.0:EBX bit 8, with no OS state to check),
and the list stops at what has callers. `amd64.VendorProbe(name, "GenuineIntel")`
(v0.12.0) compares CPUID leaf 0's vendor string, for tuning choices measured to
differ by vendor (go-fft's radix rule); it never gates correctness, since a
hypervisor may report its own vendor. `amd64.FamilyProbe(name, 0x19)` (v0.23.1)
reads the displayed CPU family (CPUID leaf 1, base plus extended family for base
0xF) the same way, to tell AMD Zen 4 (0x19 with AVX-512) from Zen 5 (0x1A);
pair it with `VendorProbe`, since family numbers are per vendor.
`amd64.SignatureProbe(name)` returns CPUID leaf 1's EAX as a `uint32` (stepping,
model, family, extended model and family, undecoded), for tuning that depends on
a model or a stepping, which the caller decodes in Go with its own tests; like
the others it is never a correctness gate, and a hypervisor's named CPU model can
report a signature the hardware under it does not have.

**amd64 256-bit integer ops (AVX2)**: `amd64.YReg` (`Y0`..`Y15`) and the
`Builder` methods `VPXOR`, `VPAND`, `VPOR`, `VPANDN`, `VPADDD`, `VPCMPEQD`/`Ones`,
`VPSLLD`, `VPSRLD`, `RotL32` (AVX2 has no vector rotate: shift, shift, or),
`VMOVDQA`/`VMOVDQU`/`VMOVDQUStore`, `VPBROADCASTD`, the four `VPUNPCK*` forms,
`Transpose4x32` (the 4x4 transpose of 32-bit words inside each 128-bit half, to
put word `w` of eight 16-byte blocks in one register) and `VZEROUPPER`. Operands
are in Intel order, destination first, and are emitted reversed as Plan 9 wants;
a register past `Y15` or a shift count past 31 panics at generation time instead
of in the assembler. They are what a bitsliced cipher is written in
(go-encryptions/serpent's 8-block kernel). `examples/simd/amd64` runs them on an
AVX2 machine against Go's own operators.

**amd64 byte- and word-lane ops (AVX2), 128 or 256 bits**: `amd64.XReg`
(`X0`..`X15`) and the `amd64.VReg` interface (an `XReg` or a `YReg`; the
registers of one instruction must share a width, a mix panics at generation
time). `VPMADDUBSW`, `VPADDSW`, `VPMINSW`, `VPMAXSW`, `VPSRAW` (count 0..15),
`VPACKUSWB`, `VPSHUFB`, `VPUNPCKLBW`/`VPUNPCKHBW`, `VPAVGB`/`VPAVGBMem`,
`VPBROADCASTW`, and the 32- and 64-bit scalar moves `VMOVD`/`VMOVQ` with their
`Store` forms; `VMOVDQU` and `VMOVDQUStore` now take either width. They are what
an 8-bit convolution is written in (go-videodsp/kernels `genvp9conv`). The
tests check the Intel-to-Plan 9 operand order and read every instruction back
through `cmd/asm` and `objdump`.

**amd64 widening, word and dword ops (AVX2)**: `VPMOVZXBW`/`VPMOVZXBWMem`,
`VPADDW`, `VPSUBW`, `VPMULLW`, `VPMULHRSW`, `VPMADDWDMem`, `VPSLLW` (count
0..15), `VPSRAD` (count 0..31), `VPACKSSDW`, `VPUNPCKLWD`/`VPUNPCKHWD`,
`VEXTRACTI128` and `VPBROADCASTDReg`; `VPADDD`, `VMOVDQA` and `VPBROADCASTD`
now take either width. They are what a six-tap interpolation filter is written
in (go-videodsp/kernels `genluma86`), tested the same way.

**amd64 weighted prediction ops (AVX2)**: `VPBROADCASTWReg`,
`VPINSRDMem`/`VPINSRQMem`, `VPEXTRDStore`/`VPEXTRQStore`,
`VEXTRACTI128Store`, `VPERMQ`, the register-count shifts `VPSRAWReg` and
`VPSRADReg`, and the register form `VPMADDWD`; `VPUNPCKLQDQ` now takes either
width. For go-videodsp/kernels `genweight86`, tested the same way.

**amd64 chroma interpolation ops (AVX2)**: `VPSRLW` (16-bit lanes) and
`VPEXTRWStore`. For go-videodsp/kernels `genchroma`, tested the same way.

**amd64 512-bit integer ops (AVX-512F)**: `amd64.ZReg` (`Z0`..`Z31`) with
`VPTERNLOGD` (one instruction for any three-input boolean function; the
immediate is the truth table, bit `dst<<2|x<<1|y`), `VPROLD` (the native
rotate), `VPXORD` and `VPXORDBcst` (XOR with a memory word broadcast to every
lane, no separate broadcast), `VPADDD512`, the shifts `VPSLLD512`/`VPSRLD512`,
`VMOVDQA32`/`VMOVDQU32`/`VMOVDQU32Store`, `VPBROADCASTD512`, the four
`VPUNPCK*512` forms and `Transpose4x32Z` (the 4x4 transpose inside each 128-bit
lane, putting word `w` of sixteen blocks in one register). Byte-level ops:
`VPANDD`, `VPORD`, `VPSRLW512` and `VPSHUFB512` (BW), `VPERMB` (VBMI),
`VGF2P8AFFINEQB` and its broadcast-matrix form (GFNI, multiplication by a
constant of any GF(2^8) as an 8x8 bit matrix on every byte), `VBROADCASTI32X4`
(a 16-byte table in all four lanes). Same conventions as the YMM ops; gate a
kernel with `FeatureProbe(name, AVX512F)` and one probe per extension it uses. Run on a Zen 4
in `examples/simd/amd64`.

**arm64 vector float64 arithmetic**: `Builder.VFADD2D`, `VFSUB2D`, `VFMUL2D`,
`VFNEG2D`, `VFMLA2D` and `VFMLS2D` emit `VFADD`/`VFSUB`/`VFMUL`/`VFNEG`/`VFMLA`/
`VFMLS` on the `.D2` arrangement and leave the encoding to `cmd/asm`, which has
had the first four since Go 1.27; the module therefore requires Go 1.27 (1.27.1 since v0.15.2). (Up
to v0.14 they were hand-encoded `WORD`s; the output is now mnemonics, the
machine code is the same.) A test assembles them with `cmd/asm` and compares
the result with the system assembler's encodings. Kernels built from them ran
on Apple M4 and Neoverse-N1 against Go's own arithmetic and `math.FMA`:
bit-identical over 2.4M lanes. Their float32 counterparts on the `.S4`
arrangement (four float32 lanes) are `VFADD4S`, `VFSUB4S`, `VFMUL4S`,
`VFNEG4S`, `VFMLA4S` and `VFMLS4S`, checked against the system assembler the
same way.

**arm64 vector integer ops**: `Builder.VUMULL8H`, `VUMLAL8H` (bytes widened
by a multiply), `VMUL8H`, `VMLA8H`, `VSRSHR8H`, `VXTN8B`, `VURHADD8B`,
`VORR16B`, `VDUP8B`/`VDUP8H` (from a general register), `VLD1x8B`/`VST1x8B`
and the lane moves `VMOVInsS`/`VMOVInsH`/`VMOVExtS`/`VMOVExtH`. Registers come
in A64 order (`d, n, m`) and the Plan 9 mnemonics are emitted, checked against
the system assembler like the float forms above. For go-videodsp/kernels
`genchroma`.

**arm64 multiply by element, which the Go assembler lacks**: `cmd/asm` has
the vector-by-vector `VFMLA`/`VFMLS`/`VFMUL` but not their indexed forms
(`fmla vd.2d, vn.2d, vm.d[i]`: every lane times one lane of Vm, the broadcast
a GEMM micro-kernel needs). `Builder.VFMLAElem2D`, `VFMLSElem2D`,
`VFMULElem2D` and their `.4S` counterparts `VFMLAElem4S`, `VFMLSElem4S`,
`VFMULElem4S` take `(d, n, m, index)` in A64 order and emit `WORD`s. Vm is any
of V0–V31, and the index is 0–3 for `.4S` and 0–1 for `.2D`. Each `WORD`
carries the spelling from [CL 764224](https://go.dev/cl/764224) (Jonathan
Swinney) as its comment, for example `VFMLA V20.D[0], V16.D2, V0.D2`. The 76
reference encodings come from `llvm-mc` 23, and GNU as 2.44 agrees on every
case. They include the sixteen `WORD`s go-ndarray's GEMM kernel writes by hand.
CL 764224 patchset 6, applied to master with the two CLs it is stacked on,
assembles all 76 identically (`goasmgap verify`). That CL is not one of ours,
so it is not in `goasm-patches/cls.txt`. The weekly check reports the day
master or a release assembles these forms.

**arm64 SQRSHRUN, which the Go assembler lacks**: signed saturating rounded
shift right unsigned narrow, the fused last step of every fixed-point pixel
filter (H.264's `Clip1Y((b1 + 16) >> 5)` is one `SQRSHRUN` with shift 5).
`cmd/asm` has `VSQXTUN` and `VSRSHR` but not this form. `Builder.VSQRSHRUN8B`
(`.8H` to `.8B`), `VSQRSHRUN4H` (`.4S` to `.4H`), `VSQRSHRUN2S` (`.2D` to
`.2S`) and the high-half forms `VSQRSHRUN2x16B`, `VSQRSHRUN2x8H`,
`VSQRSHRUN2x4S` take `(d, n, shift)` in A64 order, with the shift from 1 to the
narrow lane width, and emit `WORD`s whose comment is the proposed spelling, for
example `VSQRSHRUN $5, V6.H8, V16.B8`. The 24 reference encodings come from
Apple clang 21's integrated assembler, read back with `otool -t`.

**arm64 SSHL (shift by register), which the Go assembler lacks**: each lane of
Vn shifted by the signed low byte of the same lane of Vm, a negative count
being an arithmetic shift right. It is the variable right shift a codec needs
when the shift is a bitstream parameter (H.264 weighted prediction's logWD),
where the immediate `VSSHR`/`VSRSHR` do not apply. `Builder.VSSHL8B`,
`VSSHL16B`, `VSSHL4H`, `VSSHL8H`, `VSSHL2S`, `VSSHL4S` and `VSSHL2D` take
`(d, n, m)` in A64 order and emit `WORD`s commented with the proposed spelling,
for example `VSSHL V22.H8, V0.H8, V0.H8`. The 23 reference encodings come from
Apple clang 21's integrated assembler, read back with `otool -t`.

**ppc64le VSX float64 arithmetic the Go assembler lacks**: `cmd/asm` has the
VSX loads, stores and permutes (`LXVD2X`, `LXVDSX`, `STXVD2X`, `XXPERMDI`) but
no vector double arithmetic. `Builder.XVADDDP`, `XVSUBDP`, `XVMULDP`,
`XVDIVDP`, `XVMADDADP` (fused), `XVMAXDP`, `XVMINDP` and `XVSQRTDP` emit them as
`WORD`s over VSX registers 0–63. Each `WORD` carries the spelling proposed for
`cmd/asm` as its comment. The encodings are pinned against GNU as 2.44 on a
POWER9 (70 cases, every register field at 0, 31, 32 and 63). The example
kernels in `examples/simd/ppc64` were run on POWER8 and POWER9 against Go's
arithmetic, `math.Sqrt` and `math.FMA`, and the results were bit-identical.
(`XVMAXDP`/`XVMINDP` follow the ISA's NaN rule, not Go's NaN-propagating
`max`.)
Their float32 counterparts (four float32 lanes) are `XVADDSP`, `XVSUBSP`,
`XVMULSP`, `XVDIVSP`, `XVMADDASP`, `XVMAXSP`, `XVMINSP` and `XVSQRTSP`, pinned
the same way (70 cases, GNU as 2.44 and `llvm-mc` agreeing). go-ndarray's
float32 pairwise-sum block runs on `XVADDSP` and matches the scalar loop bit
for bit on a POWER9.

**s390x vector float32 arithmetic the Go assembler lacks**: `cmd/asm` has the
float64 forms (`VFADB`, `WFADB`, `VFMADB`, ...) but not the float32 ones added
by the vector-enhancements facility 1 (z14). `Builder.VFASB`, `VFSSB`, `VFMSB`,
`VFDSB`, `VFMASB`, `VFMSSB` (both fused) and `VFSQSB` work on four float32
lanes, and `WFASB` ... `WFSQSB` on element 0 only. Operands are vector registers
0–31 in ISA order, the target first: `b.VFASB(3, 1, 2)` is V3 = V1 + V2. The
instructions are 6 bytes long. Each one is emitted on a single line as
`WORD $0x<bytes 0–3>; BYTE $0x<byte 4>; BYTE $0x<byte 5>`, with the spelling from
[CL 846286](https://go.dev/cl/846286) as its comment. `cmd/asm` writes these
directives big-endian and without padding. The encodings are pinned against
GNU as 2.42 on an IBM z with vxe/vxe2 (126 cases, every register field at 0,
15, 16 and 31, so the RXB bits are covered). `llvm-mc` 23 agrees on every case.
Kernels emitted by these methods were run on that machine, with operands in
V5, V17, V30 and the result in V20. They matched Go's scalar float32
arithmetic, `math.Sqrt` and an exactly rounded fused reference bit for bit, over
8.4M lanes. A caller must check `cpu.S390X.HasVXE` before using them.

**loong64 LSX/LASX fused multiply-add and broadcast load**:
`Builder.XVFMADDD`/`VFMADDD` (float64, four/two lanes) and
`XVFMADDF`/`VFMADDF` (float32, eight/four lanes) are `WORD`s, because
`cmd/asm` has no vector float FMA (`VMADDV`/`XVMADDV` are the integer ones).
`XVLDREPLD`/`VLDREPLD` (one float64 into every lane) emit `XVMOVQ off(R),
X.V4` / `VMOVQ off(R), V.V2`, which is how `cmd/asm` spells `xvldrepl.d` /
`vldrepl.d`. It has done so since at least Go 1.26. The one exception is
offset −2048: the ISA allows it, `cmd/asm` refuses it, so it stays a `WORD`.
The encodings are pinned against GNU as 2.43 on a Loongson 3C5000L (32 cases),
and the example kernels in `examples/simd/loong64` were run on that machine
against `math.FMA`, with bit-identical results.

**loong64 privileged CSR access** (bare-metal code at PLV0): `Builder.CSRRD`,
`CSRWR` and `CSRXCHG` emit `csrrd`, `csrwr` and `csrxchg` as `WORD`s, because
`cmd/asm` has none of them. tamago's bare-metal loong64 port writes the same
`WORD`s by hand. The CSR number is 0 to 0x3fff. `CSRXCHG` refuses mask register
0 or 1, which would encode `csrrd` or `csrwr`. The 19 reference encodings come
from GNU as 2.44, and `llvm-mc` 23 agrees on every case. They are proposed for
`cmd/asm` as `CSRRD $csr, Rd`, `CSRWR $csr, Rd` and `CSRXCHG $csr, Rj, Rd` in
[CL 853786](https://go.dev/cl/853786).

**Instructions `cmd/asm` lacks are transitional.** Every `WORD` above has an
entry in `internal/gap`: its encoding, the independent references, the
opcode mask, and the Plan 9 spelling proposed upstream. `tools/goasmgap`
works from that registry:

- it finds an instruction in Go's test data by encoding, under whatever name
  Go gives it;
- it writes the `cmd/asm` test lines for an upstream patch;
- it holds a toolchain to every reference case.

The patches live in [`goasm-patches/`](goasm-patches/). A weekly workflow
opens an issue when a Go release or master gains one of these instructions,
and checks that the patches still apply to master and still encode correctly.

A typed vector-load helper (to drop the `Raw` boilerplate) and first-class vector
*types* are the main remaining items.

## Use it as a library

Three small packages: an architecture builder (`amd64` / `arm64` / `riscv64` /
`loong64` / `ppc64` / `s390x`), the ABI0 layout model (`abi`), and the Plan 9 file
writer (`emit`).

```sh
go get github.com/go-asmgen/asmgen@latest
```

```go
package main

import (
	"os"

	"github.com/go-asmgen/asmgen/arm64"
	"github.com/go-asmgen/asmgen/emit"
)

func main() {
	// func add(a, b int64) int64
	sig := arm64.Layout(
		[]string{"a", "b"}, []arm64.Type{arm64.Int64, arm64.Int64},
		[]string{"ret"}, []arm64.Type{arm64.Int64},
	)
	b := arm64.NewFunc("add", sig, 0)
	b.LoadArg("a", "R0").
		LoadArg("b", "R1").
		Raw("ADD R1, R0, R2").
		StoreRet("R2", "ret").
		Ret()

	f := emit.NewFile("arm64")
	f.Add(b.Func())
	os.WriteFile("add_arm64.s", []byte(f.String()), 0o644)
}
```

For struct/slice/string parameters, build the layout with
[`abi`](abi)`.LayoutArgs` and the `Struct`/`Slice`/`String` constructors; see
[`examples/aggregate`](examples/aggregate).

## FFT kernel builders (`fft/`)

The SIMD kernels of [go-fft](https://github.com/go-fft/fft) are built here,
one package per architecture, on top of the builders above:

| package | kernels |
|---|---|
| [`fft/amd64`](fft/amd64) | Stockham passes of radix 2, 3, 4, 5, 8, 9, 10, 12, 15, 16 and 20 (AVX2), and of radix 2, 4, 8, 10, 12, 15 and 20, and with fused multiply-adds 6, at 512 bits (`Pass512`; AVX-512F and AVX512DQ, for `KMOVB`); final passes, batched, strided and run-writing passes; the split layouts at 256 and 512 bits; radix-32 passes with fused multiply-adds (split layout at 256 and 512 bits, with the values between their stages in the output or in their frame, and the interleaved final pass); float32 passes; the real-FFT untangle and retangle; SSE2 and AVX2 complex products; the two- and three-pass stack-frame trampolines and their address table |
| [`fft/arm64`](fft/arm64) | NEON Stockham passes of radix 2, 3, 4, 5 and 8 in float64 and float32 (pass, final pass, batched pass, block-split layout); the untangle and retangle; the complex product |
| [`fft/riscv64`](fft/riscv64), [`fft/s390x`](fft/s390x) | the RVV and vector-facility complex products |

Each builder appends one TEXT block to an `emit.File`. The caller supplies
what belongs to it: the symbol, the offsets of the constants in its tables
(`Consts`, `SplitConsts`) and, on amd64, whether the products are fused
(`Kernels.FMA`). The arguments, registers and frame are the kernel's own and
are documented on each builder. go-fft keeps a thin generator that names its
kernels and writes its files:

```go
k := &fft.Kernels{K: fft.Consts{Sign: 0, Half: 32 /* ... */}}
f := emit.NewFile("amd64")
k.Pass(f, "skPass4AVX2", 4) // name(cc, ch, tw *complex128, k *float64, ido, l1 int)
k.Last(f, "skLast4AVX2", 4) // name(cc, ch *complex128, k *float64, l1 int)
```

Every kernel is bit-identical to a scalar Go reference in go-fft, whose tests
check it. Here, `testdata/gofft.sha256` pins every file go-fft generates to the
bytes go-fft commits, golden files pin one or two kernels of every builder,
every one of them goes through the Go assembler, and
[`examples/fft`](examples/fft) runs some of them (complex products, a 16-point
FFT) on each architecture.

## Validate locally (Go toolchain required)

The library packages (`abi`, `emit`, `amd64`, `arm64`, `riscv64`, `loong64`,
`ppc64`, `s390x`, `wasm`) are architecture-independent and held to 100% test
coverage:

```sh
go test ./abi/... ./emit/... ./amd64/... ./arm64/... ./riscv64/... ./loong64/... ./ppc64/... ./s390x/... ./wasm/... ./internal/...
```

The generated assembly is the real test of correctness. On an arm64 host (Apple
Silicon or arm64 Linux):

```sh
go generate ./examples/add/... ./examples/types/...
GOARCH=arm64 go vet ./examples/add/... ./examples/types/...   # asmdecl
go test ./examples/add/... ./examples/types/...               # runtime
```

riscv64, loong64, ppc64le and s390x have no common native host, so validate them statically
anywhere (asmdecl + `cmd/asm`) and run them under emulation (shown for riscv64;
loong64 is identical with `GOARCH=loong64` / `qemu-loongarch64-static`):

```sh
go generate ./examples/riscv64/...
GOOS=linux GOARCH=riscv64 go vet ./examples/riscv64/...    # asmdecl
GOOS=linux GOARCH=riscv64 go build ./examples/riscv64/...  # cmd/asm checks mnemonics
# runtime under qemu-user (e.g. in CI), or via Docker's emulation:
GOARCH=riscv64 go test -exec=qemu-riscv64-static ./examples/riscv64/...
```

### What CI checks (in order)

1. **`go vet` asmdecl passes.** The cheapest, strongest check: it verifies every
   `name+offset(FP)` in the `.s` matches the Go declaration. Wrong offsets are
   caught before runtime.
2. **`cmd/asm` accepts every instruction**, and the committed `.s` is regenerated
   and diffed — a stale or invalid `.s` fails the build.
3. **Runtime test** — the function is actually called and its result checked:
   natively on amd64 and arm64 runners, under qemu-user for riscv64, loong64,
   ppc64le and s390x.
4. **100% library coverage** is gated on `abi`, `emit`, `internal/gap` and the seven builders.
5. **govulncheck** finds no known vulnerability. [SECURITY.md](SECURITY.md)
   says what counts as one in a code generator, and how to report it.

## Roadmap

- v0: arm64, ABI0, 8-byte int/ptr args. (done)
- Widen arm64 scalar support: 1/2/4-byte signed/unsigned ints, pointers, float
  regs (F0.., `FMOVS`/`FMOVD`), word-aligned result area, sub-word sign/zero
  extension. Validated against asmdecl + runtime tests. (done)
- Extract the shared ABI0 model (`internal/abi`) and add **riscv64** as a thin
  second architecture over it, runtime-proven under qemu-user. (done)
- Add **loong64** as a third architecture — same recipe, just a move table
  (`MOVV`, `MOVF`/`MOVD`), runtime-proven under qemu-user. (done)
- **Aggregates**: struct/slice/string parameters laid out by Go's struct rules,
  fields addressed as `name_field+offset(FP)`, asmdecl- and runtime-validated.
  (done)
- Make the library importable: promote `abi` and `emit` out of `internal/`. (done)
- Add **amd64** (fourth target; richer move table with `MOVxQSX/ZX` sub-word
  loads and SSE float moves), runtime-proven natively, and **SIMD** examples
  (amd64 SSE + arm64 NEON packed add) through `Raw`. (done — here)
- First-class vector *types* (pass `[4]float32` by value; RVV on riscv64,
  LSX/LASX on loong64 — all six assemblers support SIMD), and array value args.
- Optional: derive instruction mnemonic tables from cmd/internal/obj to catch
  typos at generation time (still delegating encoding to cmd/asm).

## Design notes

- ABI0 not ABIInternal: ABIInternal is an unstable internal contract that can
  change between Go releases. ABI0 (stack-based, FP-relative) is stable and is
  what hand-written .s targets.
- NOSPLIT by default in v0: avoids stack-growth preamble. Revisit for functions
  with large frames or that call other functions.
