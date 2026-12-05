# Independent review of `container/list.List.Front`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 81 profiles per direction. A temporary copy of pinned Go using a nonpositive guard for Front failed the directional reviewer control on negative stored length.

Evidence SHA-256: `0896b9809e142dc81d62e7561e8b34cb447f581e7524ad51c6da3d743c1d980c`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `ee7275d9c3fafeaaaaf6ffeafef820adbab43065fcd7f3e7c3c2e610a568d373`.


The pinned Go method reads the signed length, returns nil when it equals zero, and otherwise returns the stored forward pointer. A nil receiver panics at the length read. The Lean model and theorem cover all those local outcomes, with zero as the nil pointer token. The native oracle compares identity for 81 profiles per method, including nil, five signed lengths and the cross product of four forward and backward identities.

On Go 1.27.0 darwin/arm64, the exact scope replayed all 81 profiles per method. The independent overlay gives the sentinel distinct forward and backward pointers and checks both methods at negative and zero length. This distinguishes treating all nonpositive lengths as empty, returning the opposite direction and leaking the stored pointer when the length is zero. Changing the negative branch to return nil failed the associated kernel theorem. Whole-list invariants, races and panic strings remain outside scope.

Run `make diff TARGET=container/list PACKAGE=container/list SYMBOL=List.Front` or `go run ./difftest/container/list/list-ends/review`.

An independent reviewer confirmed that the registered theorems establish the scoped claim and replayed all six comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `22614bc585ff0c4a9d04dab70ac9f9f3f80289a34955b24c3713de965b4da5df`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
