# Independent review of `io.SectionReader.Read`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,625 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by forwarding an uncapped request at the section boundary.

The registered result equation now covers every signed cursor and limit with compliant callback counts. It independently computes the mathematical span, establishes the pre-delegation bounds panic at the signed overflow boundary, and specifies the capped request, returned count and error, and cursor update. The new arithmetic bridge separates the specification from the implementation wrapping helper. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L509-L519)

The initial review was HOLLOW because returning EOF instead of a bounds panic when the remaining span is negative preserved every theorem. On runner row `-2 -1 3 2 0`, the mutation returned `none 0 1 -2` instead of `bounds panic`. The repaired result theorem rejects the mutation. The arithmetic bridge also rejects replacing signed wrapping with the identity.

The exact comparison passed 50,625 profiles on Go 1.27.0 darwin/arm64, including 225 fixed cases and 16,800 per PCG seed pair (17, 0), (103, 0) and (2027, 0). The independent Go and Lean wrapped-span control passed on the repaired evidence.

[Model](../../../lean/GoLean/IO/NewSectionReader.lean) · [Comparison](../../../difftest/io/section-reader-read/check.go) · [Independent control](../../../difftest/io/section-reader-read/review/main.go)

Evidence SHA-256: `7a8ba08ad9add262d8beeaaded17d527b23a443c71bd6c927d8801d44ef0d0ff`
