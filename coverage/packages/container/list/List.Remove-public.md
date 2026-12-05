# Independent review of `container/list.List.Remove`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,010 profiles per declaration. The native control rejected a temporary copy of pinned Go that retained the removed node’s owner. The review also checked retained payloads and the public ownership guard.

Evidence SHA-256: `85ff76cf9851128c43d4605eacb9156e100e20d96cfb08f5c1870c691ccf384e`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `d71a1a9063dcb1c88094412f124d1f48c93fb750284c988688bc0bab53a7097a`.


Go panics for a nil element and returns the payload for a present element. The ownership guard selects the private removal only for an owned element. Together the wrapper equations and pointwise removal theorem establish both reciprocal links, length, cleared links and owner, and unchanged state for a foreign or detached element. The claim covers a nonnil receiver with a valid initialized ring. Native signed integers supply the payloads. Malformed graphs, concurrent mutation and panic payloads are outside scope. [Model](../../../../lean/GoLean/Container/List/Movement.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed 357,070 profiles, with 51,010 for this declaration. The domain combines ten fixed profiles with 17,000 per PCG pair `(17, 6)`, `(103, 6)`, and `(2027, 6)`. The control passed its independent link, ownership, length and payload assertions. Omitting the neighbor-bypass writes fails the pointwise removal theorem. [Comparison](../../../../difftest/container/list/list-movement/check.go) · [Reviewer control](../../../../difftest/container/list/list-movement/review/main.go)

```sh
make diff TARGET=container/list PACKAGE=container/list SYMBOL=List.Remove
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/container/list/list-movement/review/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `3228ea4fc280fbff99a21d0dc3a629f302ca62df4629555bd2423ec5efa142ae`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
