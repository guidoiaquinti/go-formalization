# Independent review of `container/list.Element.Prev`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 321 header profiles each for Init and lazyInit, 13 backward-link profiles, and a paired constructor check. The control checks the exact forward-link guard, header field preservation, and distinct constructor identities.

Evidence SHA-256: `44cd21418895c1b88d3e670ae98854434d4ff6e664494b4861c2a628126d4736`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `c13647442a6e95ad300517f836ad79655f6cd1aad5ad6e13dad920fba9b032ef`.


The pinned method returns the stored backward pointer except when the element is unowned or its backward pointer is the owner’s sentinel. The model shares the pointer test with Next and preserves nil-receiver panic. An independent fixture uses its own sentinel as the forward pointer and a different sentinel as the backward pointer. Returning nil unconditionally failed the stored-link theorem.

The shared Go 1.27.0 darwin/arm64 comparison passed 335 profiles across four declarations. The independent overlay passed via `go run ./difftest/container/list/list-initialization/review`.

An independent reviewer confirmed that the registered theorems establish the scoped claim and replayed all six comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `415518d09ddfd5dd2b7a456d315fe4191a86882157d8b67e60e8f8fb3f2e1c78`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
