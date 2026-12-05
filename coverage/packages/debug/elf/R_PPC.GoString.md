# Independent review of `debug/elf.R_PPC.GoString`

**Verdict: FAITHFUL**

The pinned method converts the signed native enum to uint32 and invokes the common name lookup with Go-syntax qualification enabled. All projected values have a base name. For assigned values, it emits the exact name prefixed by `elf.`. For gaps and values above the last assigned value, it emits the qualified nearest lower name, a plus sign, and the unsigned decimal difference. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L2625-L2706) · [Shared Go formatter](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L3634-L3657)

The registered theorem covers all signed inputs and uses an independently specified suffix corpus for the three exact-name ranges and explicit arithmetic for the gaps. Lean checks the finite range through 116 in the kernel and proves the higher-value rule. The exact selector passed 116,545 cases per method on Darwin arm64, Go 1.27.0 and Lean 4.35.0. The domain includes all uint16 values, nine native boundary and narrowing values, and 17,000 inputs per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. [Model](../../../../lean/GoLean/Debug/ELF/PPCRelocations.lean) · [Comparison](../../../../difftest/debug/elf/ppc-relocations/check.go)

The independent reviewer control passed 15 literal expectations in Go and Lean, including transitions into and out of both interior gaps, the last named value, and large positive and negative inputs that wrap. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/debug/elf/ppc-relocations/review-go-string` after building the exact target. [Reviewer control](../../../../difftest/debug/elf/ppc-relocations/review-go-string/main.go)

Removing the qualifier by passing false to the shared formatter and narrowing at 16 bits each failed `rPPCGoString_spec`. Value 37 distinguishes missing qualification, and −1 distinguishes uint16 narrowing. The review covers enum formatting only.

Evidence SHA-256: `34c639be255d96c6dd42a8f1d9fcf02cdcd65f6d30f2c40a9f6a640df72df97e`
