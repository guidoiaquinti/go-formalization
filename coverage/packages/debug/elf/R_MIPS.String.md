# Independent review of `debug/elf.R_MIPS.String`

**Verdict: FAITHFUL**

The pinned method narrows its signed `int` receiver to `uint32`, then emits an exact table label or the nearest preceding label plus the unsigned decimal difference. All 49 labels in the implementation and the independent specification match the pinned Go table. Kernel computation checks all narrowed values through 248, including the gaps from 13 to 15 and 51 to 247. The symbolic high-range proof fixes the final label and decimal offset above 248. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L2236-L2288) · [Lean model](../../../../lean/GoLean/Debug/ELF/MIPSRelocations.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 116,545 comparisons on Darwin/arm64. The suite exhausts uint16, adds nine signed or narrowing edges, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Eighteen independent paired controls passed, covering interior labels, both ends of each gap, the upper tail and signed wraparound. Replacing the label at 34 or moving the first gap's predecessor from 12 to 13 failed the exhaustive low-range proof. Narrowing to 16 bits failed the all-input specification theorem. Local 32-bit Go execution remains unverified. [Comparison](../../../../difftest/debug/elf/mips-relocations/check.go) · [Reviewer control](../../../../difftest/debug/elf/mips-relocations/review/main.go)

Evidence SHA-256: `35572566dcc53a97f358ad49d39946f687bc0ac987e7a913528f186c96e65cfa`
