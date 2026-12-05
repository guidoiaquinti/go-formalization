# Independent review of `container/list.List.MoveBefore`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,010 profiles per declaration using identity and ordered-state observations. The control rejected a temporary copy of pinned Go that retained the removed node’s owner. The model preserves source short-circuit order for foreign elements and nil marks.

Evidence SHA-256: `fac04656b745c3417edea583ba4b040cb233f015e1d16f928049122c1b8a4286`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `f009179c3e9c7d3acb77cc11233678006d7d48ab0469ca42e6f027526fa868dc`.


Go inspects the element first, then skips the mark read if the element is foreign, detached or equal to the mark. An inspected nil mark panics. A foreign mark leaves the list unchanged. An owned, distinct pair moves the same element after the mark’s old predecessor. The guard equation and the pointwise move theorem cover these cases, including an adjacent element already before the mark. The claim covers a nonnil receiver with a valid initialized ring. Native signed integers supply the payloads. Malformed graphs, concurrent mutation and panic payloads are outside scope. [Model](../../../../lean/GoLean/Container/List/Movement.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed 357,070 profiles, with 51,010 for this declaration. The domain combines ten fixed profiles with 17,000 per PCG pair `(17, 3)`, `(103, 3)`, and `(2027, 3)`. The control passed its independent link, ownership, length and payload assertions. Omitting the final previous-link assignment fails the pointwise move theorem. [Comparison](../../../../difftest/container/list/list-movement/check.go) · [Reviewer control](../../../../difftest/container/list/list-movement/review/main.go)

```sh
make diff TARGET=container/list PACKAGE=container/list SYMBOL=List.MoveBefore
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/container/list/list-movement/review/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `2321e073fc5ddd328dafb0a48b30e35eded87209d8db227bbbd9e6285fe32eb7`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
