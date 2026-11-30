# Independent review of `go/types.asNamed`

**Verdict: FAITHFUL**

Evidence SHA-256: `82e41284efee38d8a444631bd942a5aa1fe335c991f640879559c2c6bd31f78c`

The type assertion follows alias resolution. The fixed fixture calls asNamed on a cold root whose RHS has two intermediate aliases and rejects asserting before traversal.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 1,000 exhaustive fixture rows. Seven fixed reviewer fixtures rejected seven altered observations. The chain and cache identity model is scoped to the finite acyclic fixture domain.
