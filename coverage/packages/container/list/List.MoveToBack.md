# Independent review of `container/list.List.MoveToBack`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,010 profiles per declaration using identity and ordered-state observations. The control rejected a temporary copy of pinned Go that retained the removed node’s owner. The model preserves source short-circuit order for foreign elements and nil marks.

Evidence SHA-256: `32c75514254528e150fd5dd2674e9ae4762d059bb682013e1566e9adb2cd3bcf`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `fd5aa5219f06cd5e44049b8ee97d430b22cbc6a8c2a23f05afbefe3e6b15d902`.


Go panics on a nil element and returns early for a foreign, detached or already-last element. For an owned non-last element it moves after the old tail. The guard equation covers every branch. The pointwise move theorem fixes both link directions, owner, payload and receiver length for the delegated splice. The claim covers a nonnil receiver with a valid initialized ring. Native signed integers supply the payloads. Malformed graphs, concurrent mutation and panic payloads are outside scope. [Model](../../../../lean/GoLean/Container/List/Movement.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed 357,070 profiles, with 51,010 for this declaration. The domain combines ten fixed profiles with 17,000 per PCG pair `(17, 2)`, `(103, 2)`, and `(2027, 2)`. The control passed its independent link, ownership, length and payload assertions. Omitting the final previous-link assignment fails the pointwise move theorem. [Comparison](../../../../difftest/container/list/list-movement/check.go) · [Reviewer control](../../../../difftest/container/list/list-movement/review/main.go)

```sh
make diff TARGET=container/list PACKAGE=container/list SYMBOL=List.MoveToBack
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/container/list/list-movement/review/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `54001984a9c16a6aea451d59fb9d9b4a6e277afb11815c0c36a1479f28610f53`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
