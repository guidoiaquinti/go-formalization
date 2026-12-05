# Independent review of `container/list.List.InsertAfter`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,010 profiles per declaration. The splice theorems identify both reciprocal writes, ownership and returned element. The native control also verifies foreign and nil mark behavior.

Evidence SHA-256: `281618be4ed84f593c8f502a20b73acd2fbcff1e3d5e8ffa9bff137ff0d3ebd9`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `ed8c1f32dbad7e4ed54b108d4dce6b130f147217280a3c5ae683e3a61747cebd`.


The pinned method reads mark ownership first and uses the mark itself as anchor only if locally owned. The independent overlay checks a tail splice, foreign-mark rejection, and nil-mark panic without writes. Using the previous element instead failed the theorem for owned marks.

The exact scoped comparison exercises 51,010 profiles per declaration on Go 1.27.0 darwin/arm64, with ten boundaries and 17,000 trials each for PCG seeds (17,0), (103,0), and (2027,0). The scope assumes a valid initialized ring and representable length for the low-level splice. The Lean model abstracts fresh identity and native allocation. Independently ran the overlay control with `go run ./difftest/container/list/list-insertion/review`.

An independent reviewer confirmed that the registered theorems establish the scoped claim and replayed all six comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `230153886182a0162ae0a86db38b79ef510a06ea9ee6549fdedd64e9d20fdc68`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
