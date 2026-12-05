# Independent review of `container/list.List.insertValue`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,010 profiles per declaration. The splice theorems identify both reciprocal writes, ownership and returned element. The native control also verifies foreign and nil mark behavior.

Evidence SHA-256: `cdafafc01901501696f83835794b375f964a70f5c0790dbd3d19cde05c0577db`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `798afe93c719993bdb4fa49cb10f0f3d9923a69f11fddba20fd4f24d00746edb`.


The pinned method creates an element with the supplied value and delegates to insert. The model accepts a fresh token and the proof checks retained value and both link updates. The independent fixture adds equal-valued elements and requires distinct identities. Substituting zero for the new element’s value failed the splice theorem.

The exact scoped comparison exercises 51,010 profiles per declaration on Go 1.27.0 darwin/arm64, with ten boundaries and 17,000 trials each for PCG seeds (17,0), (103,0), and (2027,0). The scope assumes a valid initialized ring and representable length for the low-level splice. The Lean model abstracts fresh identity and native allocation. Independently ran the overlay control with `go run ./difftest/container/list/list-insertion/review`.

An independent reviewer confirmed that the registered theorems establish the scoped claim and replayed all six comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `ffb3edccebabcbd3464ed6c38a71651fbcfd4d67a7057ae4a23bf10d25fa9737`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
