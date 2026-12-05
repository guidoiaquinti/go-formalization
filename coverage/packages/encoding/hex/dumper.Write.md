# Independent review of `encoding/hex.dumper.Write`

**Verdict: FAITHFUL**

## Current revalidation

The checkpoint theorem distinguishes failure before accepting a byte from failure after accepting a full row. The native control exercises both exact paths. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `94a824b7ba1eb2b721ee9a82da464334bb8ab45d05815a3b3b5fb628b89531f3`

The independent review checked the planned offset, digit and right-column events against the pinned source. The theorem relates writing any byte list to the exact event checkpoints through the first failing callback. A rejected digit emission leaves that byte uncredited. A rejected right-column emission after byte sixteen retains the committed byte and full occupancy.

The comparison and reviewer control passed on Go 1.27.0 darwin/arm64. The comparison covered 51,018 profiles, including 18 boundaries and 17,000 per PCG seed pair (17, 0), (103, 0), and (2027, 0). [Model](../../../../lean/GoLean/Encoding/Hex/Dump.lean) · [Comparison](../../../../difftest/encoding/hex/dump/check.go) · [Reviewer control](../../../../difftest/encoding/hex/dump/review-writeclose/main.go)

Previous evidence digest `6368ce1683ed111f6fe1b51cb9394016a711aedca7fed96505c3d595a1624c6b`.

## Previous HOLLOW verdict

The pinned method emits the offset before the first digit field, includes the position-specific separators, and credits a source byte only after its digit field succeeds. The model records the right-column failure after committing the sixteenth source byte. The independent checkpoint oracle tracks the cursor and emitted bytes immediately before each attempted writer call. The native control independently verifies that a digit error leaves the byte uncredited and a right-column error returns all sixteen accepted bytes with occupancy still sixteen. Resetting that occupancy on failure makes the right-column-failure theorem false. A subsequent call after that failure is outside the registered claim.

Ran `make diff TARGET=encoding/hex PACKAGE=encoding/hex SYMBOL=dumper.Write` on Go 1.27.0 darwin/arm64. The shared differential matched 51,018 profiles per declaration, with 18 boundaries and 17,000 cases per PCG seed (17,0), (103,0), and (2027,0). The independent four-case overlay passed via `go run ./difftest/encoding/hex/dump/review-writeclose`.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The registered theorems establish closed-state rejection and one failure in the right-column write after crediting the last input byte. They leave ordinary multi-byte progression, offset and digit ordering, and failures at offset and digit calls open. The independent Go cases exercise these behaviors but the current theorems do not establish the full transition claim.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `856993401562edae6707be9f73dc89eaefca661108536b3045c88a9478d49758`.
