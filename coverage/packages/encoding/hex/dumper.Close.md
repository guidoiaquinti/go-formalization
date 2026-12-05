# Independent review of `encoding/hex.dumper.Close`

**Verdict: FAITHFUL**

## Current revalidation

The padding checkpoint theorem marks the dumper closed before the first write. The native control checks the first padding failure, silent retry and exact right-column alignment. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `571cf19c8d554de08e56e19dd27c236c2aa8b37e4219d42bf3d908ef35984ea1`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `b69ff068eb5bc8721fda7ab9aab7ff62c96ee0d9000b53b2641a77a0accc6bb6`.


The universal padding proof fixes the attempted fields, commits only accepted cursor changes and prevents right-column output after failure. The comparator observes the closed flag during every callback, and the native control distinguishes an early padding failure and a silent repeated Close. The integrated comparison passed 51,018 profiles.

The registered evidence passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Encoding/Hex/Dump.lean) · [Comparison](../../../../difftest/encoding/hex/dump/check.go) · [Reviewer control](../../../../difftest/encoding/hex/dump/review-writeclose/main.go)

Previous evidence digest `9ac259102270c9cee4bccf1fc04b93aaa4061b3cbe85c06a82a8e9e17459b499`.

## Previous HOLLOW verdict

The pinned Close marks the receiver closed before padding I/O, advances the padding cursor only after success, and emits the prior right-column payload after the padding. The model proves the idempotent and first-padding-error branches. The native control checks four-space padding when seven bytes are buffered, no additional writer calls on a second Close after error, rejection of a subsequent empty Write, and exact padding and ASCII bytes on a partial line. Omitting the early closed flag makes the first-padding-failure theorem false.

Ran `make diff TARGET=encoding/hex PACKAGE=encoding/hex SYMBOL=dumper.Close` on Go 1.27.0 darwin/arm64. The shared differential matched 51,018 profiles per declaration, with 18 boundaries and 17,000 cases per PCG seed (17,0), (103,0), and (2027,0). The independent four-case overlay passed via `go run ./difftest/encoding/hex/dump/review-writeclose`.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The registered theorems establish silence on an already closed state and one failure on the first padding write from occupancy seven. They leave silence on a live empty receiver, complete padding and right-column order, and failure after partial padding open. The Go controls check additional outcomes without general theorems for the full claim.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `318ef68de145b075d2b10527d0e4649a9a6b780019e82feb55a6055f90b80c5a`.
