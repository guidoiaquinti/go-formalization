# Independent review of `hash/crc64.buildSlicing8Tables`

**Verdict: FAITHFUL**

The theorem gives exact remainders for both predefined tables at every row and column. The fresh-process fixture checks both initially nil caches, distinct initialized pointers, and every entry. The separate OnceFunc wrapper and concurrent initialization are outside scope. [Model](../../../../lean/GoLean/Hash/Crc64/Slicing.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent oracle on all 4,096 entries of both predefined slicing tables. The registered controls passed. [Comparison](../../../../difftest/hash/crc64/slicing/check.go) · [Reviewer control](../../../../difftest/hash/crc64/table/control/main.go)

Evidence SHA-256: `eefff795b512fa642b448462f76a96975d4aee6f81c7adecddafc4f79a5578bf`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
