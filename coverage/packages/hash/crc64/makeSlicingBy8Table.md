# Independent review of `hash/crc64.makeSlicingBy8Table`

**Verdict: FAITHFUL**

The theorem gives the remainder after advancing the source entry by the row number of zero bytes. The control confirms row zero is copied and validates later rows. Shifting by seven bits instead of eight broke the general proof. Nil-table panics are outside scope. [Model](../../../../lean/GoLean/Hash/Crc64/Slicing.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent oracle on 57,344 indexed results across 28 nonnil input tables. Sampled cases used PCG seeds (17,0), (103,0), and (2027,0). The registered controls passed. [Comparison](../../../../difftest/hash/crc64/slicing/check.go) · [Reviewer control](../../../../difftest/hash/crc64/table/control/main.go)

Evidence SHA-256: `f28aa08bc9cecdc46cd47715a52eac52c6dfbf87b91d498fa1d4c8bae3b52dfd`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
