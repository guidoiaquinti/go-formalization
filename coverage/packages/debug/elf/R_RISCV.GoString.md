# Independent review of `debug/elf.R_RISCV.GoString`

**Verdict: FAITHFUL**

The pinned method narrows its signed `int` receiver to `uint32` and uses the enum formatter with package qualification enabled. The registered theorem fixes `elf.` before every exact label, every fallback in the gap from 12 to 15, and the final predecessor label above 57. The shared table and independently indexed specification still match all 54 pinned Go names. The `String` theorem keeps its original statement and uses the generalized high-range proof with qualification disabled. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L3107-L3165) · [Lean model](../../../../lean/GoLean/Debug/ELF/RISCVRelocations.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 116,545 comparisons per method on Darwin/arm64. The corpus exhausts uint16, adds nine signed or narrowing edges, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Thirteen independent qualified controls and the 18 existing unqualified controls passed. Kernel checking rejected disabling the package qualifier entirely or only above 57. Moving the gap's predecessor from 11 to 12 still fails the original `String` low-range proof. Local 32-bit Go execution remains unverified. [Comparison](../../../../difftest/debug/elf/riscv-relocations/check.go) · [Reviewer control](../../../../difftest/debug/elf/riscv-relocations/review-gostring/main.go)

Evidence SHA-256: `c4389a3287a022483222bf511d16fc97d35942ecebbdda837ae45a84876bbea3`
