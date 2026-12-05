# Independent review of `container/list.List.MoveToFront`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,010 profiles per declaration using identity and ordered-state observations. The control rejected a temporary copy of pinned Go that retained the removed node’s owner. The model preserves source short-circuit order for foreign elements and nil marks.

Evidence SHA-256: `a17c75170255dccb63bd9450c327519244954016df8ccc1ee28614cac74235ac`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `ff814e44226e6f1bf224431e5558ae0b2c186b4105a4c99b6355d410baf2fa28`.


Go panics on a nil element and returns early for a foreign, detached or already-first element. For an owned non-first element, it moves after the sentinel. The guard equation covers every branch. The pointwise move theorem fixes both link directions, owner, payload and receiver length for the delegated splice. The claim covers a nonnil receiver with a valid initialized ring. Native signed integers supply the payloads. Malformed graphs, concurrent mutation and panic payloads are outside scope. [Model](../../../../lean/GoLean/Container/List/Movement.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed 357,070 profiles, with 51,010 for this declaration. The domain combines ten fixed profiles with 17,000 per PCG pair `(17, 1)`, `(103, 1)`, and `(2027, 1)`. The control passed its independent link, ownership, length and payload assertions. Omitting the final previous-link assignment fails the pointwise move theorem. [Comparison](../../../../difftest/container/list/list-movement/check.go) · [Reviewer control](../../../../difftest/container/list/list-movement/review/main.go)

```sh
make diff TARGET=container/list PACKAGE=container/list SYMBOL=List.MoveToFront
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/container/list/list-movement/review/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `cad4f1acee72df6c3800b0a4a4a525a91e7d719403a3a5df8a3fb5a890fd41c3`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
