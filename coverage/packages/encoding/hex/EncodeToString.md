# Independent review of `encoding/hex.EncodeToString`

**Verdict: FAITHFUL**

## Current revalidation

The theorem fixes two lowercase digits per input byte and the Go control checks the exact lowercase byte output. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `9e851478e88467537ee5ec27180fec02de21ad5fe16cbc52016fac1c4d8c0c27`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `f753a6c637b72ea23631db8695674bfb26a69922f6cb217e10f300efdb8b00e7`.


## Earlier revalidation

Independent review confirmed the existing proof and claim scope. The integrated Go 1.27.0 darwin/arm64 replay passed. The 52,026-profile comparison and control checked the complete lowercase output.

Previous evidence digest `1c8b0ece0003584b1e58bd65e6dc2dd2eb899d4914d373e87e462dba299c081c`.


## Current independent review

The source allocates exactly the encoded length and delegates all digit writes to Encode. The exact theorem specifies the encoded byte list, including empty input. The mixed-digit case 00af10 distinguishes using upper-case digits. Go and Lean passed 52,026 profiles and the registered control.

The comparison and control passed on Go 1.27.0 darwin/arm64. Sampled checks used PCG seed pairs (17, 0), (103, 0), and (2027, 0). The replay ran `go run ./difftest/encoding/hex/encoding/check.go` and `go run ./coverage/packages/encoding/hex/controls/Encoding/main.go`. [Model](../../../../lean/GoLean/Encoding/Hex/Encoding.lean) · [Comparison](../../../../difftest/encoding/hex/encoding/check.go) · [Reviewer control](controls/Encoding/main.go)

The pinned implementation allocates an exactly sized destination, delegates to Encode, and returns its bytes as a string. The kernel theorem states that the concatenated digit pairs preserve order. The independent oracle compares the actual lowercase string for bytes 00, AF and 10 and distinguishes uppercase output; the broad differential also covers empty input. Reversing the source in the model failed encodeToString_state.

Pinned Go 1.27.0 darwin/arm64 agreed with Lean on 52,026 profiles per encoding declaration, including all one-byte values at four destination lengths and 17,000 arbitrary profiles per PCG seed (17,0), (103,0), and (2027,0). The independent controls passed via `go run ./coverage/packages/encoding/hex/controls/Encoding`. The Encode and AppendEncode claims assume disjoint source and destination storage.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all five comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `dd15b3d3326f828747660138dcbe92ab1ba6322d2ae1838071da6181da167576`.

Previous evidence digest `a1f15f8768be4493168ee97e450d068cdacca29a0484584e57b933f0b21005d2`.
