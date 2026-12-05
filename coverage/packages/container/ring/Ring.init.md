# Independent review of `container/ring.Ring.init`

**Verdict: FAITHFUL**

## Current revalidation

Reviewed the nil receiver and the unconditional write of both self-links while preserving Value and receiver identity. The 33 exhaustive local profiles and a control with two distinct prior neighbors passed. Replayed on Go 1.27.0 darwin/arm64.

Evidence SHA-256: `33057636888497621311053417f456ffd93d8afd7b687b224a32681a882a6e8b`

Replayed 33 local pointer and payload profiles on Go 1.27.0 darwin/arm64. The independent control confirms both prior links are replaced and receiver and payload identity are preserved.


The pinned source sets both links to the receiver and returns the same receiver. An absent receiver panics on dereference. The Lean model distinguishes those two outcomes, and the branch equations require both self-links and preserve payload presence. The in-package fixture inspects both pointer identities, receiver identity, and the original Go Value. It exhausts the 33 local profiles defined by two payload modes, four possible identities per link, and an absent receiver.

The independent overlay starts with two distinct nonnil neighbors and a pointer-valued payload. It checks both links are overwritten without replacing the receiver or changing the payload identity. The kernel rejected a model that preserved the old backward link. Concrete addresses, panic text, concurrency, and effects elsewhere in the ring are outside scope.

Run `make diff TARGET=container/ring PACKAGE=container/ring SYMBOL=Ring.init` or run the standalone control with `go run ./difftest/container/ring/ring-construction/review-init/main.go`.

An independent reviewer replayed all four registered comparisons (307,536 total profiles) and all eight reviewer controls on Go 1.27.0, darwin/arm64. All passed.

I rechecked the pinned source, theorem and native evidence after the Link and Unlink proof change. The four registered comparisons passed 307,536 total profiles and all eight reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `d4919d148913efc59b943cafaa25ca52db5e4ddeb71273720bd1be6f65ee9ee9`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
