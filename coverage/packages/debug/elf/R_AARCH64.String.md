# Independent review of `debug/elf.R_AARCH64.String`

**Verdict: FAITHFUL**

The pinned method narrows its signed `int` receiver to `uint32`, then emits an exact table label or the nearest preceding label plus the unsigned decimal difference. All 130 labels in the implementation and the independently indexed block specification match the pinned Go table. Kernel computation checks all narrowed values through 1032, including every gap between named blocks. The symbolic high-range proof fixes the final label and decimal offset above 1032. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L1579-L1712) · [Lean model](../../../../lean/GoLean/Debug/ELF/AARCH64Relocations.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 116,545 comparisons on Darwin/arm64. The suite exhausts uint16, adds nine signed or narrowing edges, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Twenty-two independent paired controls passed, covering exact labels in several blocks, the transition to nearest-predecessor formatting, the wide internal gap before 1024, the upper tail and signed wraparound. Replacing the label at 1 or moving the first gap's predecessor from 21 to 22 failed the exhaustive low-range proof. Local 32-bit Go execution remains unverified. [Comparison](../../../../difftest/debug/elf/aarch64-relocations/check.go) · [Reviewer control](../../../../difftest/debug/elf/aarch64-relocations/review/main.go)

Evidence SHA-256: `60d5ec202ff108aada14a3757fcbe16dd9435bb4a29e0d5542b66955986288ec`
