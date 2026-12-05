# Independent review of `container/list.List.Len`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The operation fixtures passed 51,007 stored-length, 13 forward-link, and 51,005 back-insertion profiles. They check stored signed values, owner-relative sentinel identity, return identity, order, and reciprocal linkage within the relevant declaration scope.

Evidence SHA-256: `07db69671973ca93579592acd8b53d8e16922313e6480c8062c6d772a85d5acc`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `05ed32c4917d16db4a7b1d200a9490a10a31ff6ad870244a6b2e461301e45af1`.


The pinned source returns the signed stored length directly. The Lean projection preserves the value and represents a nil receiver as a panic. The native oracle covers the nil case, signed extrema, and 51,000 sampled field values. The control installs a length of −7 and checks that it is not normalized. Changing the model to clamp negatives failed the stored-length theorem.

The exact declaration check and the independent shared replay (`make diff TARGET=container/list`) passed on Go 1.27.0 darwin/arm64. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0). Run the independent overlay with `go run ./difftest/container/list/list-operations/review/main.go`.

An independent reviewer confirmed that the registered theorems establish the scoped claim and replayed all six comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `eeaf5e3baecb5a81f8b2af139248d42a41d623e531bd02291b26d0ccb8ee8906`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
