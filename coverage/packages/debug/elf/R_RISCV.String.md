# Independent review of `debug/elf.R_RISCV.String`

**Verdict: FAITHFUL**

The pinned method narrows its signed `int` receiver to `uint32`, then emits an exact table label or the nearest preceding label plus the unsigned decimal difference. All 54 labels in the implementation and the independent specification match the pinned Go table. Kernel computation checks all narrowed values through 57, including the gap from 12 to 15. The symbolic high-range proof fixes the final label and decimal offset above 57. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L3107-L3164) · [Lean model](../../../../lean/GoLean/Debug/ELF/RISCVRelocations.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 116,545 comparisons on Darwin/arm64. The suite exhausts uint16, adds nine signed or narrowing edges, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Eighteen independent paired controls passed, covering neighboring interior labels, the start and end of the gap, the upper tail and signed wraparound. Replacing the label at 24 or moving the gap's predecessor from 11 to 12 failed the exhaustive low-range proof. Narrowing to 16 bits failed the all-input specification theorem. Local 32-bit Go execution remains unverified. [Comparison](../../../../difftest/debug/elf/riscv-relocations/check.go) · [Reviewer control](../../../../difftest/debug/elf/riscv-relocations/review/main.go)

Evidence SHA-256: `7bf905202bc8556c79ee4b2c79a5cd07176a361218221de9dc229839999031b3`
