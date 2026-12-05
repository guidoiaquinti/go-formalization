# Independent review of `container/ring.Ring.Move`

**Verdict: FAITHFUL**

## Current revalidation

Reviewed the modular position and lazy initialization equations. All 51,858 profiles passed, and the control distinguished both negative movement and zero-step lazy initialization. Linked-ring shifts at machine integer extremes are outside the replay domain. Replayed on Go 1.27.0 darwin/arm64. The sampled cases used PCG seeds (17,0), (103,0), and (2027,0).

Evidence SHA-256: `fd24b3545c5b9728580ceb6cba524beb5493dfd6dfa795495becf0b1c5d58cd2`

Independent revalidation passed 51,858 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The samples used PCG seeds 17, 103 and 2027 on stream 0. The Lean kernel rejected a model mutation that changed the result by stepping forward for a negative offset.


The pinned implementation checks the forward link before selecting a direction. A nil receiver panics, an absent forward link initializes both self-links, and otherwise each iteration follows the chosen neighbor. In a valid cyclic indexing, the modeled stride is one for forward moves and size minus one for backward moves. The kernel proves the resulting modular position. The Go comparison checks the returned pointer, both links throughout the valid ring and the receiver's Value.

The exact differential `make diff TARGET=container/ring PACKAGE=container/ring SYMBOL=Ring.Move` includes 51,858 profiles, including machine integer endpoints on unlinked receivers, all shifts from minus twice the size through twice the size in rings of sizes 1 through 8, and PCG seeds (17,0), (103,0), and (2027,0). In the additional control, moving minus four from the middle node of a three-node ring lands on its predecessor, so reversing the negative direction fails the case. Calling Move(0) on a fresh node must still write both links, which would reject moving the zero-shift return before initialization. The kernel rejected choosing the forward stride for negative shifts. Run `go run ./difftest/container/ring/ring-construction/review/move/main.go`. Malformed linked graphs, concurrency and concrete panic values are outside scope.

An independent reviewer replayed all four registered comparisons (307,536 total profiles) and all eight reviewer controls on Go 1.27.0, darwin/arm64. All passed.

I rechecked the pinned source, theorem and native evidence after the Link and Unlink proof change. The four registered comparisons passed 307,536 total profiles and all eight reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `987954cad52f43018957fbb9a8cd19eae4aa54cfdd78caa2ce61ce58b0471c80`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
