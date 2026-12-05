# Independent review of `container/ring.Ring.Link`

**Verdict: FAITHFUL**

## Current revalidation

Reviewed the old-successor return and forward and backward writes in source order, including shared endpoints. All 51,008 profiles passed, and the control checked adjacent, same-cycle, and lazy-argument cases. The native oracle independently checks cycle membership and every link. Replayed on Go 1.27.0 darwin/arm64. The sampled cases used PCG seeds (17,0), (103,0), and (2027,0).

Evidence SHA-256: `344c30e8d1bc86d075387f6859b443518801c9d32f96de0b301f0a745035b436`

Independent revalidation passed 51,008 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The samples used PCG seeds 17, 103 and 2027 on stream 0. The Lean kernel rejected a model mutation that changed the result by writing the argument in place of the old successor.


The pinned implementation saves the receiver's old successor, initializes a lazy argument before reading its predecessor, then reconnects the four directed links in source order. The Lean equations establish the returned identity and every final link, with no distinctness requirement on the endpoints. Nil-argument theorems establish preservation for a linked receiver and an exact self-link update for a lazy receiver. Nil receivers panic. [Model](../../../../lean/GoLean/Container/Ring/Operations.lean)

For valid initialized cycles, the exact equations replace edges r→n and p→s with r→s and p→n, together with the corresponding reverse edges. Cutting those edges leaves paths that the new edges either join across disjoint cycles or close separately in a single cycle. If s is already n, the original edge is preserved. The equations cover shared endpoints such as singletons. This cycle argument interprets the pointwise Lean result. The comparison independently checks the cycle partition using node lists, the return identity, every link in both directions, and native payload preservation. [Comparison](../../../../difftest/container/ring/ring-operations/check.go)

Go 1.27.0 on darwin/arm64 passed 51,008 Link profiles in the 153,024-profile shared driver, with eight boundaries and 17,000 random trials per PCG seed pair (17,0), (103,0), and (2027,0). The reviewer control distinguishes aliasing, splitting at the receiver, and lazy insertion. Changing the final forward write to point at the argument rather than the old successor failed the strengthened Lean equations. Malformed graphs, concrete addresses, concurrency, and panic payload remain outside the scope. [Control](../../../../difftest/container/ring/ring-operations/review/link/main.go)

Run `make diff TARGET=container/ring PACKAGE=container/ring SYMBOL=Ring.Link` or `go run ./difftest/container/ring/ring-operations/review/link/main.go`.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `ca7da8937dcfd18f09fa6030fa770519020386ae2e75077da6f3c2e64ad87834`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
