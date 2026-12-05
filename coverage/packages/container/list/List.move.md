# Independent review of `container/list.List.move`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,010 profiles per declaration using identity and ordered-state observations. The control rejected a temporary copy of pinned Go that retained the removed node’s owner. The model preserves source short-circuit order for foreign elements and nil marks.

Evidence SHA-256: `fff5e4ad0587e86f1f8b213b028f51550d19bb2ccbb70398e8980b1b38fece77`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `c91f0647fed6682fe50b755dc5b7c9fe742e8d31377cbdfcb4b6b5c4f3774b90`.


Go returns before writes when the element is the anchor. Otherwise it bypasses the element and reads the anchor’s updated next link before reinserting the same element. The pointwise equation fixes each next and previous pointer, including overlapping old and new neighbors. The same-element and length equations cover the no-op and invariant count. Ownership and payload are preserved. The claim covers a nonnil receiver with a valid initialized ring. Native signed integers supply the payloads. Malformed graphs, concurrent mutation and panic payloads are outside scope. [Model](../../../../lean/GoLean/Container/List/Movement.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed 357,070 profiles, with 51,010 for this declaration. The domain combines ten fixed profiles with 17,000 per PCG pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The control passed its independent link, ownership, length and payload assertions. Omitting the final previous-link assignment fails the pointwise move theorem. [Comparison](../../../../difftest/container/list/list-movement/check.go) · [Reviewer control](../../../../difftest/container/list/list-movement/review/main.go)

```sh
make diff TARGET=container/list PACKAGE=container/list SYMBOL=List.move
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/container/list/list-movement/review/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `1799999fbc85932c56ee44fd7d5e96ae791b1bb07ce8522410ac78ec40e78e0f`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
