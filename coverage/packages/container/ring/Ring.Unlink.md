# Independent review of `container/ring.Ring.Unlink`

**Verdict: FAITHFUL**

## Current revalidation

Reviewed the old-successor return and both final cycles, including preservation on zero remainder. All 51,008 profiles passed, and the zero, positive multiple, and nonzero remainder controls passed. The initialized-ring MaxInt exclusion remains. Replayed on Go 1.27.0 darwin/arm64. The sampled cases used PCG seeds (17,0), (103,0), and (2027,0).

Evidence SHA-256: `c8132d797e750630924f55637035c4b7a87e2db6e32fe20ba8d520aa422e373e`

Independent revalidation passed 51,008 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The samples used PCG seeds 17, 103 and 2027 on stream 0. The Lean kernel rejected a model mutation that changed the result by omitting the additional step to the remainder.


The pinned source returns nil without a write for nonpositive counts. Otherwise Move advances by count plus one, then Link returns the old successor. Lean proves the positive-count nil panic, the lazy singleton self-links and return identity, and every final link on an initialized cycle. The cyclic indexing theorem places the cut after the node at the count's remainder and the other cut after the receiver. The whole-cycle theorem proves state preservation and the old successor result when the cut returns to the original successor. [Model](../../../../lean/GoLean/Container/Ring/Operations.lean)

For a nonzero remainder, the forward interval from the old successor through the last removed node becomes one cycle, since the equations connect its final node back to that successor and restore the reverse boundary edge. The receiver and the remaining suffix become the other cycle. This graph argument interprets the pointwise Lean equations. The comparison independently computes the partition as two node lists and checks all forward and backward links, return identity, and native payload preservation. [Comparison](../../../../difftest/container/ring/ring-operations/check.go)

Go 1.27.0 on darwin/arm64 passed 51,008 Unlink profiles in the 153,024-profile shared driver, with eight boundaries and 17,000 random trials per PCG seed pair (17,0), (103,0), and (2027,0). The reviewer control distinguishes zero, a positive multiple of length, and a nonzero remainder. Removing the extra move step failed kernel checking. Initialized-ring counts require the addition to be representable. Lazy singleton MaxInt is checked directly because Move initializes before stepping. Malformed graphs, concurrency, and panic payload remain outside the scope. [Control](../../../../difftest/container/ring/ring-operations/review/unlink/main.go)

Run `make diff TARGET=container/ring PACKAGE=container/ring SYMBOL=Ring.Unlink` or `go run ./difftest/container/ring/ring-operations/review/unlink/main.go`.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `fedee0246362c5decaec764d30d4d813b5b1c15d6c0b2e9a9b54ca2a2cf9800b`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
