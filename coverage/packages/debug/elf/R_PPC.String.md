# Independent review of `debug/elf.R_PPC.String`

**Verdict: FAITHFUL**

The pinned method narrows its signed `int` receiver to `uint32`, then emits an exact table label or the nearest preceding label plus the unsigned decimal difference. All 77 labels in the implementation and the three independently indexed specification lists match the pinned source table. Kernel computation checks every narrowed value from 0 through 116, covering both internal gaps. The symbolic high-range proof fixes the final label and decimal offset above 116. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L2625-L2705) · [Lean model](../../../lean/GoLean/Debug/ELF/PPCRelocations.lean)

On pinned Go 1.27.0 and Lean 4.35.0, native Darwin/arm64 exact replay passed 116,545 cases. The suite exhausts uint16, adds nine signed and narrowing edges, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Eighteen independent paired controls passed, covering exact interior labels, predecessors and successors at both gaps, the upper tail, and signed wraparound. Three scratch mutations failed kernel checking. Replacing the label at 18 and moving the predecessor of the first gap from 36 to 37 each failed the exhaustive low-range proof. Narrowing to 16 bits failed the all-input specification theorem. This review covers enum formatting on the native host, with 32-bit Go execution unverified locally. [Comparison](../../../difftest/debug/elf/ppc-relocations/check.go) · [Reviewer control](../../../difftest/debug/elf/ppc-relocations/review/main.go)

After the shared driver gained paired `GoString` output, the `String` table, model, proof and literal controls still match the reviewed versions. The current driver retains direct `String` checks and the same corpus. The pinned replay passed all 116,545 cases per method and all 18 existing `String` controls. Replacing the label at 18 still fails the original `String` low-range proof.

Evidence SHA-256: `4fd662909d11a34818985fecff15caa36a093675f2f61fe767ff772f88126090`
