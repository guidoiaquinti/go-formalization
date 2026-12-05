# Independent review of `io.SectionReader.ReadAt`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,800 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by overwriting a callback error with EOF for capped reads.

The registered result equation now independently calculates section size, absolute offset and request cap from signed base and limit, and specifies all delegated outcomes. It requires EOF only on a capped successful callback and preserves an explicit callback failure. The separate cursor law covers independence from the existing offset. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L542-L556)

The initial review was HOLLOW because removing EOF after a capped successful read preserved every theorem. On runner row `8 3 0 1 2 3 0`, the mutation produced `ok 0 | 10 1 1 0` instead of `ok 0 | 10 1 1 1`. The repaired result theorem rejects that mutation as well as unconditional EOF for a capped read that returned an explicit error.

The exact comparison passed 50,800 profiles on Go 1.27.0 darwin/arm64, including 400 fixed cases and 16,800 per PCG seed pair (17, 0), (103, 0) and (2027, 0). The independent native and two Lean rows passed on the repaired evidence.

[Model](../../../lean/GoLean/IO/NewSectionReader.lean) · [Comparison](../../../difftest/io/section-reader-position/check.go) · [Independent control](../../../difftest/io/section-reader-position/review/main.go)

Evidence SHA-256: `fc12228e7a9921f7c78ae7d5b3c29649c7cc24aa20d5ec53b6cbb4405e2a0458`
