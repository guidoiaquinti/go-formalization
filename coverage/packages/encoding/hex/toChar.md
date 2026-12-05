# Independent review of `encoding/hex.toChar`

**Verdict: FAITHFUL**

## Current revalidation

The proof and all 256 byte profiles agree that only ASCII 32 through 126 passes through. The native control checks both sides of the boundaries. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `8bbfa9f7eb029b77e9d62cefc71e844e99618a6cfb99f2360de797b005e49e14`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `c669b9aea061ff83061830441f5aa9b5ae082a8f3998aa2390ed8843fb7f7e1e`.


## Earlier revalidation

Independent review confirmed the existing proof and claim scope. The integrated Go 1.27.0 darwin/arm64 replay passed. The comparison exhausted all 256 byte receivers. The control distinguishes the first and last printable bytes from neighboring replacements.

Previous evidence digest `7447e0bf7a2519d6d2ae62f9f6440d349a4f4c8632d24ae0ae174df75eef05a9`.


## Current independent review

The pinned helper passes bytes 32 through 126 and maps all others to period. The two general equations fix the output on either side of the inclusive range. Go and Lean matched all 256 byte receivers, and the shared native control checked the transition at 31, 32, 126 and 127.

The comparison and control passed on Go 1.27.0 darwin/arm64. The replay ran `go run ./difftest/encoding/hex/decoding/check.go` and `go run ./difftest/encoding/hex/decoding/review/main.go`. [Model](../../../../lean/GoLean/Encoding/Hex/Decoding.lean) · [Comparison](../../../../difftest/encoding/hex/decoding/check.go) · [Reviewer control](../../../../difftest/encoding/hex/decoding/review/main.go)

The pinned helper admits exactly ASCII space through tilde. The theorem covers both sides of that boundary and the Go comparison exhausts all byte values. The control checks the bytes adjacent to both printable endpoints and 0xff. Admitting DEL failed the outside-range theorem.

On Go 1.27.0 darwin/arm64 the exact comparison passed all 256 bytes. The independent overlay passed via `go run ./difftest/encoding/hex/decoding/review`.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all five comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `16238b2c6756a139de5d27bf796ca3d084a7d3c988fbf5cc2ff19f1039829757`.

Previous evidence digest `697d1892be3e3fab15ad0adf54a31a66350b07e8c4402a774503ab307453b9c2`.
