# Independent review of `debug/elf.R_ARM.String`

**Verdict: FAITHFUL**

The repaired specification uses an independent suffix sequence for named relocations. Both tables were checked against the 144 pinned Go entries. Lean compares all 256 low inputs against the independent specification, which also gives an explicit formula above 255. The earlier label mutation at 28 and a second wrong-label mutation at 252 both fail the kernel check. The registered theorem depends on `propext` and `Quot.sound`.

The refreshed exact replay passed all 116,545 profiles on Go 1.27.0 and Lean 4.35.0, Darwin/arm64. The registered fifteen-case control also passed. The review concerns enum string formatting, with wider native int values sampled. [Comparison](../../../difftest/debug/elf/arm-relocations/check.go) · [Reviewer control](../../../difftest/debug/elf/arm-relocations/review/main.go)

## Previous HOLLOW verdict

The pinned method converts the index to uint32 and prints a named relocation or the nearest smaller named index followed by the decimal delta. The registered theorem establishes the gap and upper-range behavior, but the specification gets most exact names from the implementation table through `nameAt`. Consequently the theorem does not constrain those names independently. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L1933-L2081) · [Lean model](../../../lean/GoLean/Debug/ELF/ARMRelocations.lean)

On Darwin/arm64, the exact Go 1.27.0 and Lean 4.35.0 replay passed 116,545 profiles. It exhausts the uint16 domain, checks nine signed and narrowing boundaries, and adds 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Fifteen independent cases passed against fixed expected names and deltas, including both gaps, exact boundary names, and uint32 wraparound. [Comparison](../../../difftest/debug/elf/arm-relocations/check.go) · [Reviewer control](../../../difftest/debug/elf/arm-relocations/review/main.go)

Renaming the entry at 28 from `R_ARM_CALL` to `R_ARM_JUMP24` compiled the entire model and kept its registered theorem. The reviewer control rejected the modified result at index 28. [Reviewer control](../../../difftest/debug/elf/arm-relocations/review/main.go)

The later shared GoString update preserves the String definition, both name tables, and its independent specification. The upper-range proof now also accepts a qualification flag; the String theorem applies it with that flag disabled. The original label mutation is still rejected, and the paired driver passed 116,545 cases per method plus the fifteen shared reviewer cases. This refresh confirms the String verdict.

Evidence SHA-256: `8071aa6b611cb227f53f89e17994215ec9a7ca57c05bd6d8cfe07461d1c97c80`
