# Independent review of `debug/elf.R_LARCH.GoString`

**Verdict: FAITHFUL**

The pinned method narrows its signed `int` receiver to `uint32` and uses the enum formatter with package qualification enabled. The registered theorem fixes `elf.` before every exact label, every fallback in the gaps from 15 to 19 and 59 to 63, and the final predecessor label above 126. The shared table and independently indexed specification still match all 117 pinned Go names. The `String` theorem keeps its original statement and uses the generalized high-range proof with qualification disabled. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L2414-L2535) · [Lean model](../../../../lean/GoLean/Debug/ELF/LARCHRelocations.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 116,545 comparisons per method on Darwin/arm64. The corpus exhausts uint16, adds nine signed or narrowing edges, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Fifteen independent qualified controls and the 18 existing unqualified controls passed. Kernel checking rejected disabling the package qualifier entirely or only above 126. Moving the second gap's predecessor from 58 to 59 still fails the original `String` low-range proof. Local 32-bit Go execution remains unverified. [Comparison](../../../../difftest/debug/elf/larch-relocations/check.go) · [Reviewer control](../../../../difftest/debug/elf/larch-relocations/review-gostring/main.go)

Evidence SHA-256: `59e0f211b6666ef6da14543cb55dd3558dc932fba5dbbaccf905a50e45c7d601`
