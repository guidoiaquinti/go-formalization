# Independent review of `debug/elf.R_PPC64.String`

**Verdict: FAITHFUL**

The pinned method narrows its signed `int` receiver to `uint32`, then emits an exact table label or the nearest preceding label plus the unsigned decimal difference. All 161 labels in the implementation and the independently indexed block specification match the pinned Go table. Kernel computation checks all narrowed values through 254, including the gaps between named blocks. The symbolic high-range proof fixes the final label and decimal offset above 254. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L2880-L3044) · [Lean model](../../../../lean/GoLean/Debug/ELF/PPC64Relocations.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 116,545 comparisons on Darwin/arm64. The suite exhausts uint16, adds nine signed or narrowing edges, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Twenty-two independent paired controls passed, covering exact labels, gaps, unsigned decimal offsets, and signed wraparound. Replacing the label at 19 or moving the first gap's predecessor from 17 to 18 failed the exhaustive low-range proof. Narrowing to 16 bits failed the all-input specification theorem. Local 32-bit Go execution remains unverified. [Comparison](../../../../difftest/debug/elf/ppc64-relocations/check.go) · [Reviewer control](../../../../difftest/debug/elf/ppc64-relocations/review/main.go)

Evidence SHA-256: `9fb9cc8eec504829ef78d75420eadb7f01689119896218e976e4e3823704d171`
