# Independent review of `debug/elf.SectionIndex.String`

**Verdict: FAITHFUL**

The pinned method converts the signed section index to uint32, then uses the canonical name at an exact match or the nearest smaller named index plus the decimal distance. The independent piecewise theorem fixes all six names, their exact thresholds, and every intervening interval after conversion. Aliases with the same index therefore share the pinned canonical name. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L607-L616) · [Lean model](../../../lean/GoLean/Debug/ELF/SectionIndex.lean)

On Darwin/arm64, the exact Go 1.27.0 and Lean 4.35.0 replay passed 116,545 profiles. It exhausts all uint16 values and adds nine signed or narrowing boundaries and 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Fifteen independent cases matched fixed Go and Lean outputs, covering exact and neighboring names, decimal offsets above 65535, negative inputs, and wraparound across the uint32 boundary. Runtime execution on other platforms and exhaustive enumeration of the wider native int domain remain outside this evidence. [Comparison](../../../difftest/debug/elf/section-index/check.go) · [Reviewer control](../../../difftest/debug/elf/section-index/review/main.go)

Renaming the 65312 entry from `SHN_LOOS` to `SHN_HIOS` and narrowing the conversion to 16 bits each failed the registered theorem. [Lean model](../../../lean/GoLean/Debug/ELF/SectionIndex.lean)

The shared driver and control now check both `String` and `GoString`. The unqualified result and both mutation checks passed again after factoring out the enum table.

Evidence SHA-256: `e9bd1f97c4b1d19b55aec8f61aade852e60a5b03b59cabf9f836e3f10f2ef4e8`
