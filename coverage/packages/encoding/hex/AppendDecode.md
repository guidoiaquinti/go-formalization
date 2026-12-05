# Independent review of `encoding/hex.AppendDecode`

**Verdict: FAITHFUL**

## Current revalidation

The model bases growth on the full input length and returns the decoded prefix on error. The native control checks both reuse and growth for a malformed suffix. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `f9a1591e817a657653d3dbe1866c5a203eb80871944851da218240a8da451111`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `217cf48c7caeb67f90db4e216543d2944eee2f749288f0c1d3a88863aa0de725`.


The theorem fixes the original prefix, all successfully decoded bytes and the first error. Its reuse condition uses the full half-length requirement even when decoding fails. The native oracle observes backing reuse and verifies the returned partial result. The integrated comparison passed 116,806 profiles and the native control.

The registered evidence passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Encoding/Hex/Decoding.lean) · [Comparison](../../../../difftest/encoding/hex/decoding/check.go) · [Reviewer control](../../../../difftest/encoding/hex/decoding/review/main.go)

Previous evidence digest `ef43a2715447ad39d8b70dc62720c9645b14302d1502227c231b56617279a6cf`.

## Previous HOLLOW verdict

The pinned method reserves space for the full input before decoding. The model tests reuse against that requirement and preserves successful writes before the first error. The independent fixture exercises growth when the previous backing has room for only the decoded prefix, and reuse when the whole requirement fits. Computing reuse using the eventual decoded count failed both append theorems.

On Go 1.27.0 darwin/arm64 the exact comparison passed 116,806 profiles, including exhaustive inputs through two bytes and 17,000 inputs per PCG seed (17,0), (103,0), and (2027,0). The independent overlay passed via `go run ./difftest/encoding/hex/decoding/review`.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The two theorems each fix a malformed source, `[255, 48]` and `[48, 65, 255, 48]`. They prove a growth decision and partial result only for those patterns. An implementation returning a wrong successful result for `"ff"` could satisfy both. The claim needs equations for arbitrary sources and capacity, including the complete prefix and error.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `39a53dc82e063cbdd499c7098776a3e15ee64b6536a8daaa6532ea667f9a71ad`.
