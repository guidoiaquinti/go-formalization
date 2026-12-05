# Independent review of `container/list.New`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 321 header profiles each for Init and lazyInit, 13 backward-link profiles, and a paired constructor check. The control checks the exact forward-link guard, header field preservation, and distinct constructor identities.

Evidence SHA-256: `288638df06105af1009cbf4d634f2fc1fa100bbfd85acd5b0352f07ca5358bb9`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `5124133ae5b1ad19401d1d7256568414a1ba3cd04ad5f8229692d6b207962258`.


The model initializes an empty header with self-links, zero length and zero-valued sentinel owner and payload. The native paired control checks distinct allocation identities and verifies that adding to one list leaves the other empty. Returning a zero-valued unlinked header failed the initialization theorem. The Lean theorem takes an abstract fresh root token as input.

The shared Go 1.27.0 darwin/arm64 comparison passed 335 profiles across four declarations. The independent overlay passed via `go run ./difftest/container/list/list-initialization/review`.

An independent reviewer confirmed that the registered theorems establish the scoped claim and replayed all six comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `1c521c671b37cff8aa29304ed6dc2cd3525663a9bdc904c8607bbb3d6d3affdb`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
