# Independent review of `container/list.List.Init`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 321 header profiles each for Init and lazyInit, 13 backward-link profiles, and a paired constructor check. The control checks the exact forward-link guard, header field preservation, and distinct constructor identities.

Evidence SHA-256: `0c1304cab1f9a9996e9f430a219ddb681ffbe5d07fd708241cdd5efe5ce9c71b`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `2ef95d1819d37e8412720020a0dcc0da8a0f65abc7bc60ebb50e46827183f114`.


The pinned method sets both sentinel links to itself and clears the length while preserving its owner and payload. The Lean reset theorem keeps those fields, and the nil theorem models the receiver panic. The native control uses a synthetic nonzero owner and payload. A model that clears the owner failed the reset theorem.

The shared Go 1.27.0 darwin/arm64 comparison passed 335 profiles across four declarations. The independent overlay passed via `go run ./difftest/container/list/list-initialization/review`.

An independent reviewer confirmed that the registered theorems establish the scoped claim and replayed all six comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `aa02d18e8ed7af6a98ba9a76a397e6d2989038b5c3d15ca3b5bbe6d7e94437cd`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
