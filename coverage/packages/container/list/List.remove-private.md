# Independent review of `container/list.List.remove`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,010 profiles per declaration. The native control rejected a temporary copy of pinned Go that retained the removed node’s owner. The review also checked retained payloads and the public ownership guard.

Evidence SHA-256: `88e61e49de454346eb9fa8a8570f8fdf1acf0dcb39faeeedbe9f83fc33cda695`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `1223bc051fbe42c51375c09325e4535fe4869c62234585581cc1972e721e1079`.


Go reconnects the old neighbors in source order, clears both links and owner of the detached element, and decrements length. The pointwise equation fixes the final record for every token, retaining the removed payload and preserving unrelated nodes. It allows a shared predecessor and successor at the sentinel. The claim covers a nonnil receiver with a valid initialized ring. Native signed integers supply the payloads. Malformed graphs, concurrent mutation and panic payloads are outside scope. [Model](../../../../lean/GoLean/Container/List/Movement.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed 357,070 profiles, with 51,010 for this declaration. The domain combines ten fixed profiles with 17,000 per PCG pair `(17, 5)`, `(103, 5)`, and `(2027, 5)`. The control passed its independent link, ownership, length and payload assertions. Omitting the neighbor-bypass writes fails the pointwise removal theorem. [Comparison](../../../../difftest/container/list/list-movement/check.go) · [Reviewer control](../../../../difftest/container/list/list-movement/review/main.go)

```sh
make diff TARGET=container/list PACKAGE=container/list SYMBOL=List.remove
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/container/list/list-movement/review/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `a91afaf5b86ac022dba60d17723b7ab9bb826c978ff01b2fa2f374ef7604a0ff`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
