# Independent review of `debug/elf.R_SPARC.String`

**Verdict: FAITHFUL**

The pinned method narrows its signed `int` receiver to `uint32`, then emits the exact label for values 0 through 55 or `R_SPARC_UA16+` and the unsigned decimal difference from 55. All 56 labels in the implementation and the independently indexed specification list match the pinned Go table. Kernel computation checks the full named interval. The symbolic high-range proof fixes the fallback label and offset for every larger value. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L3363-L3422) · [Lean model](../../../../lean/GoLean/Debug/ELF/SPARCRelocations.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 116,545 comparisons on Darwin/arm64. The suite exhausts uint16, adds nine signed or narrowing edges, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Eighteen independent paired controls passed, covering exact interior labels, the transition to fallback, decimal offsets, and signed wraparound. Replacing the label at 33 or the final label at 55 failed the exhaustive low-range proof. Narrowing to 16 bits failed the all-input specification theorem. This review covers enum formatting, with local 32-bit Go execution unverified. [Comparison](../../../../difftest/debug/elf/sparc-relocations/check.go) · [Reviewer control](../../../../difftest/debug/elf/sparc-relocations/review/main.go)

Evidence SHA-256: `8bfe3fcae269767f36df6573813e9299f7d5b300d56dd1fd48d9e1292ac96c33`
