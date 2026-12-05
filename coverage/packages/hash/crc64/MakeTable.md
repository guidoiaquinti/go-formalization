# Independent review of `hash/crc64.MakeTable`

**Verdict: FAITHFUL**

The remainder theorem covers every index. Exactly ISO and ECMA use the predefined cache path, and the Go controls check both repeated pointer identity for predefined tables and fresh allocation for custom polynomials. Synchronization and shared-table mutation are outside scope. [Model](../../../../lean/GoLean/Hash/Crc64/Table.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent oracle on 52,480 indexed results across 205 polynomials. Sampled cases used PCG seeds (17,0), (103,0), and (2027,0). The registered controls passed. [Comparison](../../../../difftest/hash/crc64/table/check.go) · [Reviewer control](../../../../difftest/hash/crc64/table/control/main.go)

Evidence SHA-256: `c977dc7d97cb0d570500828f58482e5006c1fea2b9e258388d9b4e7dc35afedb`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
