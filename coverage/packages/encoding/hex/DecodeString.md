# Independent review of `encoding/hex.DecodeString`

**Verdict: FAITHFUL**

## Current revalidation

The model preserves the decoded prefix and full decoded-length capacity even when input is malformed. The native control checks capacity and the returned prefix. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `5981bdf94a8fb287478594ae844d88580c4fd953d4b30f89bb74e650ef7f4983`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `e0a4f65490dbb418b3edad123e9e48d77d68152def3dd42d9cff6b05e5b8d833`.


The theorem fixes the exact decoded prefix, error and half-length capacity. The native control distinguishes preserving partial bytes from returning an empty slice and checks capacity on odd input. The integrated comparison passed 116,806 profiles.

The registered evidence passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Encoding/Hex/Decoding.lean) · [Comparison](../../../../difftest/encoding/hex/decoding/check.go) · [Reviewer control](../../../../difftest/encoding/hex/decoding/review/main.go)

Previous evidence digest `c49fbaaea372016e7e45de374158b9f305fff5deb4f68ed676b9696169b6b6c6`.

## Previous HOLLOW verdict

The pinned method allocates the decoded-length buffer and returns only the successful prefix, with its original capacity. The independent fixture compares the result for a trailing valid digit, a trailing invalid byte, and empty input. Returning the whole allocation failed the partial-output theorem.

On Go 1.27.0 darwin/arm64 the exact comparison passed 116,806 profiles, including exhaustive inputs through two bytes and 17,000 inputs per PCG seed (17,0), (103,0), and (2027,0). The independent overlay passed via `go run ./difftest/encoding/hex/decoding/review`.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The registered theorems establish exact outputs for `"0A\xff0"` and `"Ff0"` only. They place no restriction on a different input such as `"0000"`, including its full result and capacity. The Go fixtures exercise general success and errors, but an input-quantified theorem is still needed.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `af1357225493a41438c23f728743e0d3415899d4bfbfd913ca7fbe40e7b784be`.
