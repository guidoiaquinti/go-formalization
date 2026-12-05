# Independent review of `go/doc/comment.isScheme`

**Verdict: FAITHFUL**

The independent reviewer checked that the pinned switch uses exactly seven whole, case-sensitive raw strings. Lean proves exact set membership for every byte list. The native oracle uses a sorted table and binary search. The 126,037-case replay passed, including every string of length at most two and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0). The control rejects treating HTTP or Ftp as valid and rejects accepting arbitrary letters-only strings.

The registered comparison and control passed on Go 1.27.0 darwin/arm64. [Model](../../../../../lean/GoLean/Go/Doc/Comment/IsScheme.lean) · [Comparison](../../../../../difftest/go/doc/comment/is-scheme/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/is-scheme/review/main.go)

Evidence SHA-256: `ae2a94f8a4d01dcbbbf7a02ae4af6d3e57bf1bd5a6c44f8113835e83c2dbe675`

Independent revalidation checked the pinned source and registered theorem, and passed 126,037 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
