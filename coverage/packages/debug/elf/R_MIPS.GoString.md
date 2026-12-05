# Independent review of `debug/elf.R_MIPS.GoString`

**Verdict: FAITHFUL**

The pinned method narrows its signed `int` receiver to `uint32` and uses the enum formatter with package qualification enabled. The registered theorem fixes `elf.` before every exact label, every fallback in the gaps from 13 to 15 and 51 to 247, and the final predecessor label above 248. The shared table and independently indexed specification still match all 49 pinned Go labels. The `String` theorem keeps its original statement and uses the generalized high-range proof with qualification disabled. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L2236-L2289) · [Lean model](../../../../lean/GoLean/Debug/ELF/MIPSRelocations.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 116,545 comparisons per method on Darwin/arm64. The corpus exhausts uint16, adds nine signed or narrowing edges, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Fourteen independent qualified controls and the 18 existing unqualified controls passed. Kernel checking rejected disabling the package qualifier entirely or only above 248. Moving the first gap's predecessor from 12 to 13 still fails the original `String` low-range proof. Local 32-bit Go execution remains unverified. [Comparison](../../../../difftest/debug/elf/mips-relocations/check.go) · [Reviewer control](../../../../difftest/debug/elf/mips-relocations/review-gostring/main.go)

Evidence SHA-256: `a3c2933874335d1477fea96f2f29ddf1b709bcc5dce7020f6114df2f90560805`
