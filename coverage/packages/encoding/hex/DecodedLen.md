# Independent review of `encoding/hex.DecodedLen`

**Verdict: FAITHFUL**

## Current revalidation

The quotient matches signed truncation toward zero, including negative odd inputs. The boundary control rejects floor division. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `d9f72d946ed6cba10ff51da34617c795b601a50b40f63a92640ae1a74edaf0fc`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `c3e51ac30cf718e96fca5b41e71cc10eb4c935f3618e2c9233b0b8989b21b12b`.


## Earlier revalidation

Independent review confirmed the existing proof and claim scope. The integrated Go 1.27.0 darwin/arm64 replay passed. The comparison passed 51,266 signed 64-bit inputs and the control rejected floor division on four fixtures.

Previous evidence digest `399644e9d8de127f45fc7c03d258a6dca30add29242944ddaec02ee5b4cc7d45`.


## Current independent review

The pinned helper divides its signed input by two. The theorem converts truncation toward zero to floor division with an adjustment for negative odd inputs. Go and Lean matched 51,266 native 64-bit inputs. The signed boundary control rejects floor division on four of nine fixtures. The 32-bit Go entry point was not executed in this replay.

The comparison and control passed on Go 1.27.0 darwin/arm64. Sampled checks used PCG seed pairs (17, 0), (103, 0), and (2027, 0). The replay ran `go run ./difftest/encoding/hex/lengths/check.go` and `go run ./coverage/packages/encoding/hex/controls/Lengths/main.go`. [Model](../../../../lean/GoLean/Encoding/Hex/Lengths.lean) · [Comparison](../../../../difftest/encoding/hex/lengths/check.go) · [Reviewer control](controls/Lengths/main.go)

The pinned body divides its signed input by two with truncation toward zero. The model uses truncating integer division and the theorem identifies exactly the correction to floor division. The Go comparison checks that correction with a signed shift and an odd-negative predicate. The independent boundary control rejects floor division in four of nine cases, including −1 and MinInt+1. Replacing truncating division with floor division failed the existing proof.

Ran `make diff TARGET=encoding/hex PACKAGE=encoding/hex SYMBOL=DecodedLen` with Go 1.27.0 darwin/arm64. The shared differential matched 51,266 inputs per declaration, including all signed bytes, width boundaries, and PCG seeds (17,0), (103,0), and (2027,0). Ran `go run ./coverage/packages/encoding/hex/controls/Lengths` for the separate nine-fixture native control.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all five comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `e3ff3af2022bc284f7f1608df1f5fc66a3d8b8c63ec20056592c9b56e62356c2`.

Previous evidence digest `fddc4fc9e31c1c3ebedb08a6cdf3dbe268d1afa8715a56cb7bb790b3729a4bcd`.
