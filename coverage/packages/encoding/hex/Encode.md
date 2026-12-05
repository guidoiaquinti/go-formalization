# Independent review of `encoding/hex.Encode`

**Verdict: FAITHFUL**

## Current revalidation

The destination-state theorem matches high digit followed by low digit, including the partially written prefix before a short-buffer panic. The native control checks guard bytes. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `e9432a33848ba9f1a77dfd6be7835ac0238ade73d9211c165e72fc9e46cef9d8`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `f43d223560fef3d02ce09bf9c53c3e45af69260842941ac031dd3021aac25821`.


## Earlier revalidation

Independent review confirmed the existing proof and claim scope. The integrated Go 1.27.0 darwin/arm64 replay passed. The 52,026-profile comparison and control checked full and partial destination writes. The control distinguishes skipping the last high digit before a bounds panic.

Previous evidence digest `46bd45e7d94ac501b1d4b870f586f15458608ca4f2e579270048f91436c57c8d`.


## Current independent review

The source writes the high digit before the low digit, so a failed low write leaves the high digit in place. The main equation fixes either the returned count or panic together with all final destination bytes. The native oracle also checks guards and covers every one-byte input at four destination lengths. The control demonstrates the partial write on a three-byte destination. Go and Lean passed 52,026 profiles and the registered control.

The comparison and control passed on Go 1.27.0 darwin/arm64. Sampled checks used PCG seed pairs (17, 0), (103, 0), and (2027, 0). The replay ran `go run ./difftest/encoding/hex/encoding/check.go` and `go run ./coverage/packages/encoding/hex/controls/Encoding/main.go`. [Model](../../../../lean/GoLean/Encoding/Hex/Encoding.lean) · [Comparison](../../../../difftest/encoding/hex/encoding/check.go) · [Reviewer control](controls/Encoding/main.go)

The pinned method writes a high digit and then a low digit, with each destination index checked independently. The kernel theorem gives the output prefix and the preserved suffix, including a partial final byte pair. The native checker independently constructs lowercase digits and observes the guard bytes. The independent control uses a three-byte destination for bytes A5 and BC, requiring the stored prefix a5b before the panic, and detects an implementation that skips the last high digit. Replacing that high digit with zero failed the kernel proof.

Pinned Go 1.27.0 darwin/arm64 agreed with Lean on 52,026 profiles per encoding declaration, including all one-byte values at four destination lengths and 17,000 arbitrary profiles per PCG seed (17,0), (103,0), and (2027,0). The independent controls passed via `go run ./coverage/packages/encoding/hex/controls/Encoding`. The Encode and AppendEncode claims assume disjoint source and destination storage.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all five comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `23ead57ee1ec597d02182cb63a1552dc8164c78f3db11ae87309f71b75924878`.

Previous evidence digest `27b579203746bfd8d289af4d4c2cef6e4e778861153788de316bbfd4d4bd3996`.
