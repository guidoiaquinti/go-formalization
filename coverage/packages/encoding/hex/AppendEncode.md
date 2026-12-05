# Independent review of `encoding/hex.AppendEncode`

**Verdict: FAITHFUL**

## Current revalidation

The state theorem preserves the destination prefix and distinguishes backing reuse from growth. The native control exercises exact-fit reuse and growth with disjoint slices. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `9d198e72342a1d1ef40386e992bf53d081f95dde36743556cefd2f8be6eb5a3c`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `16fff6c1734dd50eed70ed04d7d174271668bb0ee42d4179b4319bbefa961519`.


## Earlier revalidation

Independent review confirmed the existing proof and claim scope. The integrated Go 1.27.0 darwin/arm64 replay passed. The 52,026-profile comparison and control checked backing and visible output on exact-capacity reuse and growth.

Previous evidence digest `cf7434d23b4c77a513ecd9fe27b512d9ab0f7a01d5991667bf3e565c19844581`.


## Current independent review

The pinned implementation grows the destination before exposing the append span and calling Encode. The theorem fixes the exact old backing region on both branches, as well as result prefix, digits, and reuse decision. The independent Go oracle uses patterned spare bytes and checks the old region through capacity. The exact-fit fixture appends DA F0 to x in x???? and reuses capacity. Growing x!! yields xdaf0 while leaving x!! intact. Go and Lean passed 52,026 profiles and the registered control.

The comparison and control passed on Go 1.27.0 darwin/arm64. Sampled checks used PCG seed pairs (17, 0), (103, 0), and (2027, 0). The replay ran `go run ./difftest/encoding/hex/encoding/check.go` and `go run ./coverage/packages/encoding/hex/controls/Encoding/main.go`. [Model](../../../../lean/GoLean/Encoding/Hex/Encoding.lean) · [Comparison](../../../../difftest/encoding/hex/encoding/check.go) · [Reviewer control](controls/Encoding/main.go)

The independent reviewer checked that the source grows only when spare capacity is insufficient and encodes into the appended span. The theorem fixes the result bytes and reuse decision, the complete old backing region on growth, and the unmodified suffix on reuse. The native oracle compares every original backing byte. The control checks that appending DA F0 to x in x???? reuses capacity and that growth from x!! leaves x!! unchanged. The comparison passed 52,026 profiles including 17,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0).

The comparison and control passed on Go 1.27.0 darwin/arm64 via `make diff TARGET=encoding/hex PACKAGE=encoding/hex SYMBOL=AppendEncode`. [Model](../../../../lean/GoLean/Encoding/Hex/Encoding.lean) · [Comparison](../../../../difftest/encoding/hex/encoding/check.go) · [Reviewer control](controls/Encoding/main.go)

Previous evidence digest `232f909f19792f941778cea0e505caf87175177b7354accb25862dffbc80aee1`.

## Previous HOLLOW verdict

The model keeps the prefix, appends the source encoding, and uses sufficient capacity as the reuse predicate. The native oracle observes the actual backing array, source disjointness and guards. The independent control exercises exact capacity and insufficient capacity. It confirms reuse at equality and that growth preserves the old backing array. Changing the model to require strictly more capacity failed appendEncode_state.

Pinned Go 1.27.0 darwin/arm64 agreed with Lean on 52,026 profiles per encoding declaration, including all one-byte values at four destination lengths and 17,000 arbitrary profiles per PCG seed (17,0), (103,0), and (2027,0). The independent controls passed via `go run ./coverage/packages/encoding/hex/controls/Encoding`. The Encode and AppendEncode claims assume disjoint source and destination storage.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The theorem identifies the output bytes and whether the existing backing capacity suffices. The model has no field for the old backing array or an exact transition on that array. Returning the same result and reuse flag while modifying an alias of the old array on growth would still satisfy this theorem. The Go comparison observes the allocator branch and backing contents, but the stated preservation property has no kernel assertion.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `45cc2ac72ac739936fe65a61bdfefcfa11bf852b32c1bb4563dd7e90dc56c7d8`.

Previous evidence digest `f31f4b70973b9a103fd35cfaf7a3fc8281e43ca1413209bf671381ba1a353218`.
