# Independent review of `go/types.unalias`

**Verdict: FAITHFUL**

Evidence SHA-256: `866941df6cad13adec5621990961bd95a78684cc4b54216f7a31665c82f144ce`

The private function returns an existing root cache. On a cache miss the RHS chain ignores an intermediate cache. Separate controls distinguish those two branches.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 1,000 exhaustive fixture rows. Seven fixed reviewer fixtures rejected seven altered observations. The chain and cache identity model is scoped to the finite acyclic fixture domain.
