# Independent review of `go/types.Alias.cleanup`

**Verdict: FAITHFUL**

Evidence SHA-256: `eb995b752466960367794685bfb011c5abb64d9f3a03b690eb7ab671646f1563`

Cleanup populates the root cache for a resolved terminal and leaves nil for an incomplete chain. A fixed named terminal rejects skipping the cache fill.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 1,000 exhaustive fixture rows. Seven fixed reviewer fixtures rejected seven altered observations. The chain and cache identity model is scoped to the finite acyclic fixture domain.
