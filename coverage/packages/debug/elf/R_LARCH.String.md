# Independent review of `debug/elf.R_LARCH.String`

**Verdict: FAITHFUL**

The pinned method narrows its signed `int` receiver to `uint32`, then emits an exact table label or the nearest preceding label plus the unsigned decimal difference. All 117 labels in the implementation and the independent specification match the pinned Go table. Kernel computation checks all narrowed values through 126, including gaps from 15 to 19 and 59 to 63. The symbolic high-range proof fixes the final label and decimal offset above 126. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L2414-L2534) · [Lean model](../../../../lean/GoLean/Debug/ELF/LARCHRelocations.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 116,545 comparisons on Darwin/arm64. The suite exhausts uint16, adds nine signed or narrowing edges, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Eighteen independent paired controls passed, covering interior labels, both ends of each gap, the upper tail and signed wraparound. Replacing the label at 44 or moving the second gap's predecessor from 58 to 59 failed the exhaustive low-range proof. Narrowing to 16 bits failed the all-input specification theorem. Local 32-bit Go execution remains unverified. [Comparison](../../../../difftest/debug/elf/larch-relocations/check.go) · [Reviewer control](../../../../difftest/debug/elf/larch-relocations/review/main.go)

Evidence SHA-256: `ecb6bb93bac402b2216e0ede78583b4d50d0995686382785c7623b18cb724a66`
