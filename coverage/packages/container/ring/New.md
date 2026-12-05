# Independent review of `container/ring.New`

**Verdict: FAITHFUL**

## Current revalidation

The independent reviewer checked the nonpositive-size branch, fresh nodes and closure of both links. The shared replay passed 102,905 profiles on Go 1.27.0 darwin/arm64, including 51,014 New profiles. Direct controls verified negative and zero sizes, singleton, and a three-node cycle. The PCG samples used (17,0), (103,0), and (2027,0).

Evidence SHA-256: `b96409ca6aba9857b251c6f94db182e226685bb765f56fa735c0ebe9bc70c183`

Replayed 51,014 construction profiles on Go 1.27.0 darwin/arm64 with PCG seeds 17, 103 and 2027 on stream 0. The independent control inspects the raw forward and backward cycle before a method can initialize a missing link.


The pinned source returns nil before allocating on a nonpositive size. Positive sizes allocate a root and link exactly one fresh node per loop step, then close the last forward link and the root's backward link. The Lean model represents the distinct nodes by ordinals and proves the clockwise and counterclockwise neighbor indices for each valid node. The Go fixture independently checks native pointer identities, nil values, both links at every node and closure at the root.

The exact differential `make diff TARGET=container/ring PACKAGE=container/ring SYMBOL=New` includes 51,014 sizes, with 14 boundary sizes and PCG seeds (17,0), (103,0), and (2027,0). The additional control checks nonpositive sizes, both links of a singleton, and the forward and backward cycle of a three-node ring. Run `go run ./difftest/container/ring/ring-construction/review/new/main.go`. The singleton would reject omitting either closure write, and the three-node case distinguishes backward closure to the last node from closure to the first successor. The kernel rejected changing the modeled root predecessor to the root. Allocation failure and concrete addresses are outside scope.

An independent reviewer replayed all four registered comparisons (307,536 total profiles) and all eight reviewer controls on Go 1.27.0, darwin/arm64. All passed.

I rechecked the pinned source, theorem and native evidence after the Link and Unlink proof change. The four registered comparisons passed 307,536 total profiles and all eight reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `f09cc688cdbf47d92989866de115840bddf9032fe8f7cf7d6a7c8fb37adf9794`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
