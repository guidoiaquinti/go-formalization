# Independent review of `container/ring.Ring.Prev`

**Verdict: FAITHFUL**

## Current revalidation

Reviewed the nil receiver and the use of the forward link as the initialization guard even when returning the backward link. The 33 exhaustive local pointer and payload profiles passed. The independent asymmetric-link control checks a present forward link and an absent backward link. Replayed on Go 1.27.0 darwin/arm64.

Evidence SHA-256: `36c9ec9e1bf2fe17b1ee103a4c94dd2ef954f257399746e32a8eec1bec739ece`

Replayed 33 local pointer and payload profiles on Go 1.27.0 darwin/arm64. The independent control confirms a populated forward link prevents initialization even when the backward link is absent.


The pinned method checks the forward link. A nil receiver panics, and an absent forward link causes both receiver links to be set to self. Otherwise the method returns the stored directional pointer and leaves the receiver unchanged. The Lean branch theorems establish these outcomes for abstract pointer identities and payload presence. The Go fixture compares the returned pointer, both resulting links and the original Value directly.

The differential compares all 33 profiles per method, including nil receivers and every pair of four link identities for nil and nonnil payloads. The independent overlay control checks Next with a missing forward link and an existing backward link. It also checks Prev with an existing forward link and a missing backward link. The kernel rejected a Next mutant that kept the previous backward link and a Prev mutant that chose the initialization branch using the backward link. Run `go run ./difftest/container/ring/ring-neighbors/review/main.go`.

The model covers receiver-local behavior. Whole-ring traversal, concrete addresses, concurrency and panic text remain outside scope.

An independent reviewer replayed all four registered comparisons (307,536 total profiles) and all eight reviewer controls on Go 1.27.0, darwin/arm64. All passed.

I rechecked the pinned source, theorem and native evidence after the Link and Unlink proof change. The four registered comparisons passed 307,536 total profiles and all eight reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `c849351aca8ca913fc9153ebcfbefb7dd15a87de3129451b60add1b2667d6757`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
