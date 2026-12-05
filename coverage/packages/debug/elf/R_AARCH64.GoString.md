# Independent review of `debug/elf.R_AARCH64.GoString`

**Verdict: FAITHFUL**

The pinned method narrows its signed `int` receiver to `uint32` and uses the enum formatter with package qualification enabled. The qualifier proof treats zero as a named entry, and every larger word either finds an exact name or has at least the zero entry as a predecessor. The registered theorem therefore fixes `elf.` before the complete output of the independently indexed block specification. The 130 names, block specification and original `String` theorem are unchanged. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L1579-L1713) · [Lean model](../../../../lean/GoLean/Debug/ELF/AARCH64Relocations.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 116,545 comparisons per method on Darwin/arm64. The corpus exhausts uint16, adds nine signed or narrowing edges, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Sixteen independent qualified controls and the 22 existing unqualified controls passed. Kernel checking rejected disabling the package qualifier. Moving the first gap's predecessor from 21 to 22 still fails the original `String` low-range proof. Local 32-bit Go execution remains unverified. [Comparison](../../../../difftest/debug/elf/aarch64-relocations/check.go) · [Reviewer control](../../../../difftest/debug/elf/aarch64-relocations/review-gostring/main.go)

Evidence SHA-256: `dfa25d67e282233cbaae1b5e11c5866e8bd240986babd95923d878fd04d41c6d`
