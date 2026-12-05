# Independent review of `hash/crc64.makeTable`

**Verdict: FAITHFUL**

The remainder theorem covers all eight reflected division steps for every polynomial and index. Executing seven shifts broke the general proof. Go controls check fresh allocation for direct calls even for predefined polynomials. [Model](../../../../lean/GoLean/Hash/Crc64/Table.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent oracle on 52,480 indexed results across 205 polynomials. Sampled cases used PCG seeds (17,0), (103,0), and (2027,0). The registered controls passed. [Comparison](../../../../difftest/hash/crc64/table/check.go) · [Reviewer control](../../../../difftest/hash/crc64/table/control/main.go)

Evidence SHA-256: `fc0d71b16e6d289c39ddb36a896e39aba41a9c5d33d8caa13adb19be1041bdcc`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
