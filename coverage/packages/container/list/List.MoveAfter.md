# Independent review of `container/list.List.MoveAfter`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,010 profiles per declaration using identity and ordered-state observations. The control rejected a temporary copy of pinned Go that retained the removed node’s owner. The model preserves source short-circuit order for foreign elements and nil marks.

Evidence SHA-256: `cd45bb04330c9f2528707d3f48c2d693c778d7cc8c9c486b305609e60d5a0688`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `bae387680bed90f7830898cd5cce8a56294d76a53ed88e65d394e662df7edd11`.


Go inspects the element first, then skips the mark read if the element is foreign, detached or equal to the mark. An inspected nil mark panics. A foreign mark leaves the list unchanged. An owned, distinct pair moves the same element after the mark. The guard equation covers these branches and the pointwise move theorem fixes every affected pointer, including adjacency. The claim covers a nonnil receiver with a valid initialized ring. Native signed integers supply the payloads. Malformed graphs, concurrent mutation and panic payloads are outside scope. [Model](../../../../lean/GoLean/Container/List/Movement.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed 357,070 profiles, with 51,010 for this declaration. The domain combines ten fixed profiles with 17,000 per PCG pair `(17, 4)`, `(103, 4)`, and `(2027, 4)`. The control passed its independent link, ownership, length and payload assertions. Omitting the final previous-link assignment fails the pointwise move theorem. [Comparison](../../../../difftest/container/list/list-movement/check.go) · [Reviewer control](../../../../difftest/container/list/list-movement/review/main.go)

```sh
make diff TARGET=container/list PACKAGE=container/list SYMBOL=List.MoveAfter
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/container/list/list-movement/review/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `210f1ac2b80db144986f5f59968f05a7a37ad6420bbe9aacfe76461a499e9148`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
