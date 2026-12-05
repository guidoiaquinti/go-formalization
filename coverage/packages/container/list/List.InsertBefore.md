# Independent review of `container/list.List.InsertBefore`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,010 profiles per declaration. The splice theorems identify both reciprocal writes, ownership and returned element. The native control also verifies foreign and nil mark behavior.

Evidence SHA-256: `f3bc66b6cf130e2673faf1c5e38a06d29520f8ce7e4d23081d1b5e04a2ef5bc4`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `24fba460312c03d86797390158be07c6e6467aca70616be054d9e67ad3203b01`.


The pinned method reads mark ownership first, rejects foreign and detached marks, and inserts after the previous element of an owned mark. The independent overlay checks the intermediate splice as well as a foreign-mark no-op and panic before mutation on nil mark. Using the mark itself as the anchor failed the theorem for owned marks.

The exact scoped comparison exercises 51,010 profiles per declaration on Go 1.27.0 darwin/arm64, with ten boundaries and 17,000 trials each for PCG seeds (17,0), (103,0), and (2027,0). The scope assumes a valid initialized ring and representable length for the low-level splice. The Lean model abstracts fresh identity and native allocation. Independently ran the overlay control with `go run ./difftest/container/list/list-insertion/review`.

An independent reviewer confirmed that the registered theorems establish the scoped claim and replayed all six comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `54bda14724d4c54f3bfc9aed7c177fab27ad338138a420c90273629c2d777ec3`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
