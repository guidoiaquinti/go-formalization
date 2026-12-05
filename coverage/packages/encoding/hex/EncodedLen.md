# Independent review of `encoding/hex.EncodedLen`

**Verdict: FAITHFUL**

## Current revalidation

Fixed-width doubling matches the pinned native signed multiply. The boundary control rejects saturation. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `465caf773dbc9f94ce84e295673ed5cb207827a3c057c5c38a4c53fd0fe15001`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `9748f7de017ae172ed347c1a179990ba017897e5c324a9e6cb7642da4bcfad4e`.


## Earlier revalidation

Independent review confirmed the existing proof and claim scope. The integrated Go 1.27.0 darwin/arm64 replay passed. The comparison passed 51,266 signed 64-bit inputs and the control rejected saturation on five fixtures.

Previous evidence digest `afb6c209b1dc2f08066e1d5d0df6f33b68ec1378ad62765b1b059e611de4ad7b`.


## Current independent review

The pinned helper multiplies by two in native signed int width. The theorem expresses the result as balanced modular reduction and gives ordinary multiplication under representability. Go and Lean matched 51,266 native 64-bit inputs. The signed boundary control rejects saturation on five of nine fixtures. The 32-bit Go entry point was not executed in this replay.

The comparison and control passed on Go 1.27.0 darwin/arm64. Sampled checks used PCG seed pairs (17, 0), (103, 0), and (2027, 0). The replay ran `go run ./difftest/encoding/hex/lengths/check.go` and `go run ./coverage/packages/encoding/hex/controls/Lengths/main.go`. [Model](../../../../lean/GoLean/Encoding/Hex/Lengths.lean) · [Comparison](../../../../difftest/encoding/hex/lengths/check.go) · [Reviewer control](controls/Lengths/main.go)

The pinned body multiplies its signed input by two at the width of Go int. The model performs signed fixed-width conversion of the product. Its theorems characterize balanced reduction and show that representable products are unchanged. The Go comparison uses an unsigned bit shift and converts the result back to int. The independent boundary control rejects saturation in five of nine cases and includes a positive overflow to MinInt and a negative overflow to MaxInt−1. Removing the fixed-width conversion failed to type-check with the existing proof.

Ran `make diff TARGET=encoding/hex PACKAGE=encoding/hex SYMBOL=EncodedLen` with Go 1.27.0 darwin/arm64. The shared differential matched 51,266 inputs per declaration, including all signed bytes, width boundaries, and PCG seeds (17,0), (103,0), and (2027,0). Ran `go run ./coverage/packages/encoding/hex/controls/Lengths` for the separate nine-fixture native control.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all five comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `1e6cfed5e0f8173ba1bd0874c30887c7dcd12d09d089d3a1d62042b18bf00732`.

Previous evidence digest `83c1b0d85fd44aaedef66d58a1f2f17894fe6d73f9b9b3bdb2a80c78a8581f45`.
